//go:build windows && amd64

package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"sync"
)

// Package the upstream ETW collector inside the Windows application so the
// user does not have to find an exe, launch another UI, or install middleware.
// It is only launched through openTrustedPresentMon, with its pinned SHA-256.
// When Windows denies ETW access, this cannot manufacture frames or bypass it.
// The upstream MIT notice is shipped in Source/third_party.
//
//go:embed PresentMon-2.6.0-x64.capture
var embeddedFrameCollector []byte

var integratedCollector struct {
	sync.Mutex
	dir string
}

func openIntegratedCollector() (*os.File, string, error) {
	integratedCollector.Lock()
	defer integratedCollector.Unlock()
	if integratedCollector.dir == "" {
		exe, _ := os.Executable()
		root, err := fpsRuntimeStagingDir(exe)
		if err != nil {
			return nil, "", err
		}
		dir, err := os.MkdirTemp(root, "Vantoryn-frame-capture-")
		if err != nil {
			return nil, "", err
		}
		path := filepath.Join(dir, bundledPresentMonName)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			_, err = f.Write(embeddedFrameCollector)
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
		}
		if err != nil {
			_ = os.Remove(path)
			_ = os.Remove(dir)
			return nil, "", err
		}
		integratedCollector.dir = dir
	}
	return openTrustedPresentMon(filepath.Join(integratedCollector.dir, bundledPresentMonName))
}

func cleanupIntegratedCollector() {
	integratedCollector.Lock()
	defer integratedCollector.Unlock()
	if dir := integratedCollector.dir; dir != "" {
		// Only the exact temporary file this process created. No recursive delete.
		_ = os.Remove(filepath.Join(dir, bundledPresentMonName))
		_ = os.Remove(dir)
		integratedCollector.dir = ""
	}
}
