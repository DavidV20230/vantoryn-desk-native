//go:build windows && amd64

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTourSyncFPSAssetsStageInsideInstalledProgram(t *testing.T) {
	root := t.TempDir()
	program := filepath.Join(root, "Program")
	if err := os.Mkdir(program, 0700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(program, "VantorynDesk.exe")
	if fpsOwnedRoot(exe) != "" {
		t.Fatal("claimed unmarked install")
	}
	if err := os.WriteFile(filepath.Join(root, ".vantoryn-install"), []byte("VantorynDesk-C202-Setup"), 0600); err != nil {
		t.Fatal(err)
	}
	dir, err := fpsRuntimeStagingDir(exe)
	if err != nil || dir != filepath.Join(program, "FPS-Runtime") {
		t.Fatal(dir, err)
	}
	path, cleanup, err := stageFPSInstaller(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	mst := filepath.Join(filepath.Dir(path), fpsMSTName)
	if f, err := os.OpenFile(mst, os.O_WRONLY, 0600); err == nil {
		f.Close()
		t.Fatal("staged MST not locked")
	}
	args, err := fpsInstallerArgs(path)
	if err != nil || !strings.Contains(args, mst) || !strings.Contains(args, "TRANSFORMSSECURE=1") {
		t.Fatal(args, err)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatal("staging not cleaned", err)
	}
	rememberFPSOwner(exe)
	got, e := os.ReadFile(filepath.Join(root, fpsOwnerMarker))
	if e != nil || string(got) != fpsOwnerValue {
		t.Fatal(string(got), e)
	}
}

func TestTourSyncFPSProgressFourLocales(t *testing.T) {
	old := uiLanguage()
	defer uiSetLanguage(old)
	for _, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		titles := map[string]bool{}
		for phase := int32(1); phase <= 3; phase++ {
			title, body := fpsProgressCopy(phase, fpsInstallNotStarted)
			if title == "" || body == "" || titles[title] {
				t.Fatal(lang, phase, title, body)
			}
			titles[title] = true
		}
		for i := fpsInstallFailed; i <= fpsInstallRestart; i++ {
			title, body := fpsProgressCopy(3, i)
			if title == "" || body == "" || titles[title] {
				t.Fatal(lang, i, title, body)
			}
			titles[title] = true
		}
	}
}
