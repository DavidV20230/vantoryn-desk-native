//go:build windows && amd64

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceEditionDoesNotStageAbsentFPSInstaller(t *testing.T) {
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
	if _, cleanup, err := stageFPSInstaller(dir); err == nil {
		cleanup()
		t.Fatal("source edition unexpectedly staged an installer")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("missing installer must leave no staged files", err)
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
