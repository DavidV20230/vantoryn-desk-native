package main

import (
	"fmt"
	"strings"
)

func normalizeJoyAxis(raw uint32) int16 {
	if raw > 65535 {
		raw = 65535
	}
	return int16(int32(raw) - 32768)
}
func normalizeJoyAxisRange(raw, low, high uint32, invert bool) int16 {
	if high <= low {
		if invert {
			return invertJoyAxis(raw)
		}
		return normalizeJoyAxis(raw)
	}
	if raw < low {
		raw = low
	}
	if raw > high {
		raw = high
	}
	value := int32((uint64(raw-low)*65535)/uint64(high-low)) - 32768
	if invert {
		value = -value
	}
	if value > 32767 {
		value = 32767
	}
	if value < -32768 {
		value = -32768
	}
	return int16(value)
}

func windowsRightStickAxes(caps uint32) string {
	if caps&0x0c == 0x0c {
		return "U/V"
	} // JOYCAPS_HASU | JOYCAPS_HASV
	if caps&0x03 == 0x03 {
		return "Z/R"
	} // JOYCAPS_HASZ | JOYCAPS_HASR
	return ""
}
func windowsRightStickAxesMode(caps uint32, mode string) string {
	switch mode {
	case "zr":
		if caps&0x03 == 0x03 {
			return "Z/R"
		}
		return ""
	case "uv":
		if caps&0x0c == 0x0c {
			return "U/V"
		}
		return ""
	default:
		return windowsRightStickAxes(caps)
	}
}
func invertJoyAxis(raw uint32) int16 {
	if raw > 65535 {
		raw = 65535
	}
	return int16(32767 - int32(raw))
}

func activeControllerButtons(source string, mask uint32) string {
	if mask == 0 {
		return "目前沒有按下按鍵"
	}
	var names []string
	if source == "XInput" {
		for _, entry := range []struct {
			bit  uint32
			name string
		}{
			{0x0001, "↑"}, {0x0002, "↓"}, {0x0004, "←"}, {0x0008, "→"},
			{0x0010, "開始"}, {0x0020, "返回"}, {0x0040, "左搖桿"}, {0x0080, "右搖桿"},
			{0x0100, "LB"}, {0x0200, "RB"}, {0x1000, "A"}, {0x2000, "B"}, {0x4000, "X"}, {0x8000, "Y"},
		} {
			if mask&entry.bit != 0 {
				names = append(names, entry.name)
			}
		}
	} else {
		for i := 0; i < 32; i++ {
			if mask&(1<<i) != 0 {
				names = append(names, fmt.Sprintf("%d", i+1))
			}
		}
	}
	return strings.Join(names, " · ")
}
