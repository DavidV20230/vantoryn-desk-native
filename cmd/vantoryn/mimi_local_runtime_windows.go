//go:build windows

package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func mimiLocalCompanion(ctx context.Context, question, lang string, history []mimiPair, memory string) mimiModelReply {
	answer, err := mimiModelConversation(ctx, mimiModelClient, mimiOllamaURL, question, lang, history, memory)
	if err == nil || !errors.Is(err, errMimiModelDown) || ctx.Err() != nil {
		return mimiModelReply{answer, err}
	}
	// Explicitly opted-in calls may temporarily run an already installed helper.
	// No downloads and no persistent service. Never stop a separately running instance.
	appdata := os.Getenv("LOCALAPPDATA")
	if appdata == "" || !filepath.IsAbs(appdata) {
		return mimiModelReply{err: errMimiModelDown}
	}
	exe := filepath.Join(appdata, "Programs", "Ollama", "ollama.exe")
	if info, e := os.Stat(exe); e != nil || info.IsDir() {
		return mimiModelReply{err: errMimiModelDown}
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return mimiModelReply{err: errMimiModelDown}
	}
	host := ln.Addr().String()
	ln.Close()
	job := mimiQuietJob()
	if job == 0 {
		return mimiModelReply{err: errMimiModelDown}
	}
	defer syscall.CloseHandle(job)
	runCtx, stop := context.WithCancel(ctx)
	cmd := exec.CommandContext(runCtx, exe, "serve")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Stderr, cmd.Stdout = io.Discard, io.Discard
	for _, v := range os.Environ() {
		upper := strings.ToUpper(v)
		if !strings.HasPrefix(upper, "OLLAMA_HOST=") && !strings.HasPrefix(upper, "OLLAMA_NO_CLOUD=") && !strings.HasPrefix(upper, "OLLAMA_KEEP_ALIVE=") && !strings.HasPrefix(upper, "OLLAMA_NUM_PARALLEL=") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "OLLAMA_HOST="+host, "OLLAMA_NO_CLOUD=1", "OLLAMA_KEEP_ALIVE=0", "OLLAMA_NUM_PARALLEL=1")
	if e = cmd.Start(); e != nil {
		stop()
		return mimiModelReply{err: errMimiModelDown}
	}
	if !mimiAttachJob(job, cmd.Process.Pid) {
		stop()
		_ = cmd.Wait()
		return mimiModelReply{err: errMimiModelDown}
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	defer func() { stop(); <-done }()
	endpoint := "http://" + host + "/api"
	for i := 0; i < 40; i++ {
		select {
		case <-done:
			return mimiModelReply{err: errMimiModelDown}
		case <-ctx.Done():
			return mimiModelReply{err: errMimiModelDown}
		default:
		}
		probe, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
		req, _ := http.NewRequestWithContext(probe, "GET", endpoint+"/version", nil)
		res, probeErr := mimiModelClient.Do(req)
		if res != nil {
			res.Body.Close()
		}
		cancel()
		if probeErr == nil && res.StatusCode == http.StatusOK {
			answer, err = mimiModelConversation(ctx, mimiModelClient, endpoint, question, lang, history, memory)
			return mimiModelReply{answer, err}
		}
		select {
		case <-done:
			return mimiModelReply{err: errMimiModelDown}
		case <-ctx.Done():
			return mimiModelReply{err: errMimiModelDown}
		case <-time.After(120 * time.Millisecond):
		}
	}
	return mimiModelReply{err: errMimiModelDown}
}

var (
	mimiCreateJob = kernel32.NewProc("CreateJobObjectW")
	mimiSetJob    = kernel32.NewProc("SetInformationJobObject")
	mimiAssignJob = kernel32.NewProc("AssignProcessToJobObject")
)

type mimiJobBasic struct {
	procTime, jobTime      int64
	flags                  uint32
	minWorking, maxWorking uintptr
	activeLimit            uint32
	affinity               uintptr
	priority, scheduling   uint32
}
type mimiJobLimits struct {
	basic    mimiJobBasic
	counters [6]uint64
	memory   [4]uintptr
}

func mimiQuietJob() syscall.Handle {
	h, _, _ := mimiCreateJob.Call(0, 0)
	if h == 0 {
		return 0
	}
	lim := mimiJobLimits{basic: mimiJobBasic{flags: 0x2000}}
	ok, _, _ := mimiSetJob.Call(h, 9, uintptr(unsafe.Pointer(&lim)), unsafe.Sizeof(lim))
	if ok == 0 {
		syscall.CloseHandle(syscall.Handle(h))
		return 0
	}
	return syscall.Handle(h)
}
func mimiAttachJob(job syscall.Handle, pid int) bool {
	proc, err := syscall.OpenProcess(0x101, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(proc)
	ok, _, _ := mimiAssignJob.Call(uintptr(job), uintptr(proc))
	return ok != 0
}
