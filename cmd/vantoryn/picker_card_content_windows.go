//go:build windows

package main

import (
	"net/url"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const pickerCardWrap = uint32(DT_LEFT | 0x10) // DT_WORDBREAK

type pickerCardLabelKey struct {
	text                            string
	width, height, preferred, floor int
	bold                            bool
}

type pickerCardLabelLayout struct {
	size, height int
	flags        uint32
}

// Measure each label only on the first paint after a geometry/text change.
// Hover effects and unfocused animation ticks reuse this layout.
var pickerCardLabels = make(map[pickerCardLabelKey]pickerCardLabelLayout)

func pickerCardLabel(dc uintptr, label string, box pickerRect, preferred, floor int, bold bool) pickerCardLabelLayout {
	if label == "" || box.W < 1 || box.H < 1 {
		return pickerCardLabelLayout{}
	}
	key := pickerCardLabelKey{label, box.W, box.H, preferred, floor, bold}
	if layout, ok := pickerCardLabels[key]; ok {
		return layout
	}
	var result pickerCardLabelLayout
	for size := preferred; size >= min(floor, preferred); size-- {
		if single := nativeLabelExtent(dc, label, size, bold); int(single.X) <= box.W && int(single.Y) <= box.H {
			result = pickerCardLabelLayout{size, int(single.Y), DT_LEFT | DT_SINGLELINE}
			break
		}
		old, _, _ := pSelectObject.Call(dc, getFont(size, bold))
		r := RECT{Right: int32(box.W)}
		pDrawText.Call(dc, uintptr(unsafe.Pointer(str(label))), signed(-1), uintptr(unsafe.Pointer(&r)), uintptr(pickerCardWrap|DT_NOPREFIX|0x400)) // DT_CALCRECT
		pSelectObject.Call(dc, old)
		// CALCRECT may grow the requested width for an unbreakable word.
		if int(r.Right) <= box.W && r.Bottom > 0 && int(r.Bottom) <= box.H {
			result = pickerCardLabelLayout{size, int(r.Bottom), pickerCardWrap}
			break
		}
	}
	if len(pickerCardLabels) >= 4096 {
		clear(pickerCardLabels)
	}
	pickerCardLabels[key] = result
	return result
}

func drawPickerCardLabel(p *Canvas, label string, box pickerRect, preferred, floor int, color uintptr, bold bool, centerY bool) bool {
	return drawPickerCompleteLabel(p, label, box, preferred, floor, color, bold, centerY, DT_LEFT)
}

func drawPickerCompleteLabel(p *Canvas, label string, box pickerRect, preferred, floor int, color uintptr, bold, centerY bool, align uint32) bool {
	l := pickerCardLabel(p.HDC, label, box, preferredInterfaceFont(preferred), floor, bold)
	if l.size <= 0 {
		return false
	}
	if centerY {
		box.Y += (box.H - l.height) / 2
	}
	p.drawTextAtSize(label, box.X, box.Y, box.W, l.height, l.size, color, bold, align|l.flags)
	return true
}

type pickerCardContentGeometry struct {
	icon, badge, title, detail pickerRect
}

func pickerCardContent(g pickerGeometry, r pickerRect) pickerCardContentGeometry {
	s := func(v int) int { return pickerS(g, v) }
	pad := max(4, s(7))
	top := r.Y + max(3, s(5))
	// Reserve the entire lower portion for text; the theme insignia and
	// tool glyph must not steal width from either line.
	titleH := max(12, s(18))
	// Make room for two description lines before choosing decorative sizes.
	textH := max(21, s(31))
	maxHeaderH := r.H - (top - r.Y) - max(1, s(2)) - titleH - max(1, s(1)) - max(3, s(4)) - textH
	headerH := min(r.H/3, max(s(14), min(s(26), maxHeaderH)))
	chip := min(s(26), headerH)
	badge := min(s(30), min(r.W/3, headerH))
	tx := r.X + pad
	tw := max(1, r.W-2*pad)
	titleY := top + headerH + max(1, s(2))
	detailY := titleY + titleH + max(1, s(1))
	return pickerCardContentGeometry{
		icon:   pickerRect{r.X + pad, top + (headerH-chip)/2, chip, chip},
		badge:  pickerRect{r.X + r.W - pad - badge, top, badge, badge},
		title:  pickerRect{tx, titleY, tw, titleH},
		detail: pickerRect{tx, detailY, tw, max(0, r.Y+r.H-max(3, s(4))-detailY)},
	}
}

func pickerCardTitle(c state.Config, id string) string {
	if id == "workbench" && uiLanguage() == "en" {
		return "Workbench"
	}
	return uiCompactWidget(c, id)
}

func pickerCardDescription(c state.Config, id string) string {
	if id == "workbench" {
		return workbenchDescription()
	}
	if c.IsYouTubeWidget(id) {
		return uiPick("影音 · 自訂網站", "影音 · 自定义网站", "Video · Website", "動画・サイト")
	}
	if site, ok := c.WebTools[id]; ok {
		if addr, err := url.Parse(site.URL); err == nil && addr.Hostname() != "" {
			return addr.Hostname()
		}
		return pickerWebsiteType()
	}
	return uiText(descriptions[id])
}

func pickerWebsiteType() string {
	return uiPick("自訂網站", "自定义网站", "Custom website", "カスタムサイト")
}
