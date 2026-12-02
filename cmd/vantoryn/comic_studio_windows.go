//go:build windows

package main

import (
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

var studioStyle = "ink"

func installStudioPalette(key string) {
	studioStyle = key
	ink, muted, subtle = dRGB(231, 229, 248), dRGB(157, 157, 191), dRGB(111, 118, 154)
	comicInk, purpleLow = dRGB(9, 11, 21), dRGB(58, 42, 98)
	if palette, ok := extraStudioPalettes[key]; ok {
		backdrop, sidebar, panel, card, cardAlt, border = palette[0], palette[1], palette[2], palette[3], palette[4], palette[5]
		comicBase, comicBlue, comicBlueHi, comicTrim = palette[6], palette[7], palette[8], palette[9]
		comicPaper, comicGold, comicPink, comicMint = palette[10], palette[11], palette[12], palette[13]
		ink, muted, purpleLow = palette[10], palette[14], palette[7]
		subtle = mixComic(muted, backdrop, 55)
		return
	}
	switch key {
	case "sakura":
		backdrop = dRGB(31, 16, 33)
		sidebar = dRGB(49, 26, 50)
		panel = dRGB(61, 36, 63)
		card = dRGB(71, 38, 65)
		cardAlt = dRGB(65, 40, 68)
		border = dRGB(137, 83, 116)
		comicBase = dRGB(49, 23, 47)
		comicBlue = dRGB(101, 49, 84)
		comicBlueHi = dRGB(128, 66, 103)
		comicTrim = dRGB(218, 139, 181)
		comicPaper = dRGB(255, 239, 249)
		comicGold = dRGB(254, 178, 203)
		comicPink = dRGB(250, 121, 176)
		comicMint = dRGB(236, 195, 255)
	case "mecha":
		backdrop = dRGB(8, 22, 29)
		sidebar = dRGB(15, 39, 50)
		panel = dRGB(17, 42, 53)
		card = dRGB(21, 52, 64)
		cardAlt = dRGB(26, 60, 71)
		border = dRGB(67, 127, 142)
		comicBase = dRGB(12, 34, 45)
		comicBlue = dRGB(24, 66, 80)
		comicBlueHi = dRGB(38, 86, 96)
		comicTrim = dRGB(91, 178, 190)
		comicPaper = dRGB(226, 253, 250)
		comicGold = dRGB(136, 243, 210)
		comicPink = dRGB(255, 174, 98)
		comicMint = dRGB(130, 236, 254)
	case "print":
		backdrop = dRGB(28, 24, 25)
		sidebar = dRGB(48, 42, 36)
		panel = dRGB(56, 47, 40)
		card = dRGB(60, 51, 46)
		cardAlt = dRGB(68, 56, 47)
		border = dRGB(127, 102, 80)
		comicBase = dRGB(49, 38, 34)
		comicBlue = dRGB(83, 65, 51)
		comicBlueHi = dRGB(101, 79, 61)
		comicTrim = dRGB(182, 145, 106)
		comicPaper = dRGB(255, 241, 214)
		comicGold = dRGB(255, 205, 133)
		comicPink = dRGB(249, 129, 98)
		comicMint = dRGB(174, 224, 179)
	default:
		backdrop = dRGB(11, 14, 28)
		sidebar = dRGB(21, 29, 53)
		panel = dRGB(23, 27, 48)
		card = dRGB(27, 37, 65)
		cardAlt = dRGB(32, 45, 77)
		border = dRGB(71, 91, 141)
		comicBase = dRGB(19, 24, 46)
		comicBlue = dRGB(35, 48, 85)
		comicBlueHi = dRGB(51, 66, 109)
		comicTrim = dRGB(112, 139, 198)
		comicPaper = dRGB(250, 241, 222)
		comicGold = dRGB(255, 201, 93)
		comicPink = dRGB(243, 108, 158)
		comicMint = dRGB(116, 231, 213)
	}
}
func mixComic(a, b uintptr, amount int) uintptr {
	amount = max(0, min(255, amount))
	var n uintptr
	for i := 0; i < 3; i++ {
		shift := uint(i * 8)
		l := int(a >> shift & 255)
		r := int(b >> shift & 255)
		n |= uintptr((l*(255-amount)+r*amount)/255) << shift
	}
	return n
}
func (a *Application) refreshStudioPalette(key string) {
	for hwnd, m := range a.comic {
		if m.timer {
			pKillTimer.Call(hwnd, comicFXTimer)
			m.timer = false
		}
		m.cancel()
		m.studio.stop(hwnd)
	}
	installStudioPalette(key)
	refreshMimiChatSkin()
	// Existing docked icons change their actual desktop hit shape immediately.
	for id, hwnd := range a.handles {
		if _, collapsed := a.dockStatus(id); collapsed {
			w, h := getClient(hwnd)
			a.applyWidgetWindowShape(hwnd, id, w, h)
		}
	}
	old := editBackgroundBrush
	editBackgroundBrush, _, _ = pCreateSolidBrush.Call(cardAlt)
	if old != 0 {
		pDeleteObject.Call(old)
	}
}

func (a *Application) showStudioMenu(hwnd uintptr, anchor pickerRect) {
	a.showStudioGallery(hwnd, anchor, false)
}

func (a *Application) showStudioGallery(hwnd uintptr, anchor pickerRect, background bool) {
	pt := POINT{int32(anchor.X), int32(anchor.Y + anchor.H)}
	pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	a.openAppearanceGallery(hwnd, pt, background)
}

func (a *Application) showStudioMenuAt(hwnd uintptr, pt POINT) {
	a.openAppearanceGallery(hwnd, pt, false)
}

func (a *Application) saveStudioAppearance(owner uintptr, change func(*state.Config)) bool {
	next := a.store.Snapshot()
	change(&next)
	if err := a.store.ReplaceConfig(next); err != nil {
		message(owner, "外觀未能儲存", err.Error())
		return false
	}
	if key := a.store.Snapshot().ComicTheme; key != studioStyle {
		a.refreshStudioPalette(key)
	}
	invalidate(a.hwnd)
	for hwnd := range a.windows {
		invalidate(hwnd)
	}
	return true
}

var pStudioClientToScreen = user32.NewProc("ClientToScreen")

func paintStudioBackdrop(p *Canvas, key string, alpha uint8) {
	style := sceneFor(key)
	if style.label == "" || alpha == 0 {
		return
	}
	w, h := p.W, p.H
	if w <= 240 && h <= 115 {
		drawStudioScene(p, pickerRect{0, 0, w, h}, key, int(alpha))
		return
	}
	// Center-crop the full-size photo under the app chrome; the thumbnails
	// still show complete artwork. Keep text on the control surfaces.
	drawStudioScene(p, pickerRect{0, 0, w, h}, key, int(alpha)*5/9)
}

func (a *Application) mimiPoint(x, y int) {
	w, h := getClient(a.hwnd)
	r := a.pickerUI(w, h).mimiCardRect()
	if a.mimiOpen {
		r = mimiOverlay(w, h).avatar
	}
	a.mimiLook = 0
	if r.contains(x, y) && r.W > 0 {
		a.mimiLook = max(-2, min(2, (x-r.X-r.W/2)*6/r.W))
	}
}
func (a *Application) mimiMood(mood int) {
	a.mimiState, a.mimiAt = mood, time.Now()
	if comicMotionAllowed() {
		a.mimiClock.set(mimiAnimationFrame)
	}
}
func (a *Application) tickMimi(hwnd uintptr) {
	now := time.Now()
	if !a.mimiDue.IsZero() && !now.Before(a.mimiDue) {
		pending := a.mimiPending
		a.mimiPending = ""
		a.mimiDue = time.Time{}
		a.runMimiAction(pending)
	}
	visible, _, _ := isWindowVisible.Call(hwnd)
	enabled := visible != 0 && !a.webAddOpen && a.sizingWindow != hwnd && !a.pickerZoomMoving && comicMotionAllowed()
	age := now.Sub(a.mimiAt)
	if a.mimiOpen && a.mimiState != mimiThinking && age > 800*time.Millisecond && a.mimiEdit != 0 && windowText(a.mimiEdit) != "" {
		if a.mimiState != mimiListening {
			a.mimiState = mimiListening
			a.mimiAt = now
		}
	} else if a.mimiState != mimiThinking && age > 3900*time.Millisecond {
		if a.mimiState != mimiIdle {
			a.mimiState = mimiIdle
			invalidate(hwnd)
		}
	}
	interval := mimiSuspendedFrame
	if enabled {
		interval = mimiAnimationFrame
	}
	a.mimiClock.set(interval)
	if visible == 0 || a.webAddOpen || a.sizingWindow == hwnd || a.pickerZoomMoving {
		return
	}
	pose := mimiLivePose(now, a.mimiAt, a.mimiState, a.mimiLook, enabled)
	idx := mimiPanelSprite(now)
	clip, tick := mimiCardPreviewFrame(now, idx)
	if pose != a.mimiRig || (mimiPanelRig.valid && (idx != mimiPanelRig.sprite || clip != mimiPanelRig.idleClip || tick != mimiPanelRig.idleTick)) {
		a.mimiRig = pose
		w, h := getClient(hwnd)
		r := a.pickerUI(w, h).mimiCardRect()
		if a.mimiOpen {
			r = mimiOverlay(w, h).avatar
		}
		invalidateMimiRect(hwnd, r)
	}
}
func drawStudioMimi(p *Canvas, r pickerRect, frame mimiMotion, onDesktop bool) {
	if r.W < 28 || r.H < 31 {
		return
	}
	hot, _, beat := p.comicZone(r)
	key := sceneFor(themeSceneKey(studioStyle))
	edge := mixComic(comicTrim, key.shades[3], 103)
	if hot {
		edge = comicMint
	}
	if beat > 0 {
		edge = comicPink
	}
	radius := min(22, r.W/5)
	p.rounded(r.X, r.Y, r.W, r.H, radius, edge)
	p.rounded(r.X+2, r.Y+2, r.W-4, r.H-4, radius-2, comicBase)
	if r.H >= 81 {
		label := uiPick("桌面貓  /  MIMI", "桌面猫  /  MIMI", "DESKTOP CAT  /  MIMI", "デスク猫  /  MIMI")
		box := pickerRect{r.X + 6, r.Y + 5, r.W - 12, 20}
		if !drawPickerCompleteLabel(p, label, box, 11, 8, comicMint, true, true, DT_CENTER) {
			drawPickerCompleteLabel(p, "MIMI", box, 11, 8, comicMint, true, true, DT_CENTER)
		}
	}
	pill := mimiCardTogglePill(r)
	art := mimiCardArtwork(r, pill.Y)
	if art.W >= 20 {
		paintMimiPortrait(p, art.X, art.Y, art.W, frame, true, true)
	}
	p.rounded(pill.X, pill.Y, pill.W, pill.H, min(19, pill.H/2), edge)
	face := comicBlue
	if onDesktop {
		face = mixComic(comicBlue, comicMint, 58)
	}
	p.rounded(pill.X+1, pill.Y+1, pill.W-2, pill.H-2, min(18, pill.H/2-1), face)
	label := mimiDesktopToggleLabel(onDesktop)
	box := pickerRect{pill.X + 4, pill.Y + 2, pill.W - 8, pill.H - 4}
	if !drawPickerCompleteLabel(p, label, box, 16, 8, comicPaper, true, true, DT_CENTER) {
		copy := uiPick("到桌面", "到桌面", "Show Mimi", "ミミを呼ぶ")
		if onDesktop {
			copy = uiPick("收起咪咪", "收起咪咪", "Hide Mimi", "ミミをしまう")
		}
		drawPickerCompleteLabel(p, copy, box, 16, 8, comicPaper, true, true, DT_CENTER)
	}
}
