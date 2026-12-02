//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestInterfaceFontPresetFitsAndPersists(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old := int(interfaceFontPercent.Load())
	defer setInterfaceFontPercent(old)
	a := &Application{store: &state.Store{Path: filepath.Join(t.TempDir(), "config.json"), Config: state.Defaults()}}
	if !a.applyInterfaceFontPercent(0, 130) {
		t.Fatal("unable to save text size")
	}
	got, err := state.ReadJSON(a.store.Path)
	if err != nil || got.UIFontPercent != 130 || preferredInterfaceFont(14) != 18 {
		t.Fatalf("saved=%d preferred=%d error=%v", got.UIFontPercent, preferredInterfaceFont(14), err)
	}
	f, pix := openFrameAtlas(0, 320, 140)
	if pix == nil {
		t.Fatal("GDI unavailable")
	}
	defer f.clear()
	for _, lang := range languageCodes {
		t.Run(lang, func(t *testing.T) {
			prior := uiLanguage()
			defer uiSetLanguage(prior)
			uiSetLanguage(lang)
			label := interfaceFontLabel(130)
			target := preferredInterfaceFont(14)
			grow := fitInterfaceFont(f.dc, label, 280, 38, 14, target, true, DT_SINGLELINE)
			if grow != target || !nativeLabelFits(f.dc, label, pickerRect{W: 280, H: 38}, grow, true) {
				t.Fatalf("wide label did not reach its requested size: %q %d", label, grow)
			}
			baseWidth := int(nativeLabelExtent(f.dc, label, 14, true).X)
			baseHeight := int(nativeLabelExtent(f.dc, label, 14, true).Y)
			if got := fitInterfaceFont(f.dc, label, baseWidth, baseHeight, 14, target, true, DT_SINGLELINE); got != 14 {
				t.Fatalf("tight label grew to %d", got)
			}
		})
	}
}

func TestInterfaceFontPickerPaintAllLocales(t *testing.T) {
	prior := int(interfaceFontPercent.Load())
	defer setInterfaceFontPercent(prior)
	for _, percent := range []int{115, 130} {
		t.Run(fmt.Sprint(percent), func(t *testing.T) {
			setInterfaceFontPercent(percent)
			TestPickerCompleteLocalePaintAcrossPresets(t)
			TestC126AuditEveryBuiltinPaintAndNativeIcon(t)
		})
	}
}
