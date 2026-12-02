package main

import (
	"fmt"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var interfaceFontPresets = [...]int{100, 115, 130}

func interfaceFontLabel(percent int) string {
	return fmt.Sprintf("%s · %d%%", uiPick("字體大小", "字体大小", "Text size", "文字サイズ"), state.NormalizeUIFontPercent(percent))
}
