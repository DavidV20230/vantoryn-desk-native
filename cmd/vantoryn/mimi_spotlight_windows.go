package main

import (
	"fmt"
	"math"
	"time"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

const guideTravel = 730 * time.Millisecond // retained for the sprite travel helper and catalog tests
var guideWindowVisible = user32.NewProc("IsWindowVisible")

type guideSpotState struct {
	w, h, scroll, left, step int
	zoom                     float64
	hidden, selected         bool
}
type guideSpotlight struct {
	oldHidden                  bool
	oldScroll, oldLeft         int
	key                        guideSpotState
	bubble, target, pet, badge pickerRect
	side                       int
	active                     bool
	shade, sprite              studioBuffer
	from, pos                  pickerRect
	depart                     time.Time
	duration                   time.Duration
	pixels                     []uint32
	cursor                     mimiMotionCursor
}

func (g *mimiGuide) spotlightTarget(k pickerGeometry, w int, c state.Config) pickerRect {
	switch g.step {
	case 1, 2:
		if k.GridHidden {
			return k.gridToggleRect()
		}
		if g.step == 1 && g.selected {
			return k.launchRect()
		}
		id := "note"
		if g.step == 2 {
			id = "dock"
		}
		clip := pickerRect{k.CenterX, k.GridTop, k.CenterW, k.GridBottom - k.GridTop}
		for i, key := range state.PickerOrder(c) {
			if key != id {
				continue
			}
			x, y, ww, hh := k.at(i, g.a.pickerScroll)
			r := intersectComicRect(pickerRect{x, y, ww, hh}, clip)
			if r.H >= hh/2 {
				return r
			}
			break
		}
		return pickerRect{k.CenterX, k.PanelTop, k.CenterW, pickerS(k, 27)}
	case 3:
		return pickerRect{w - pickerS(k, 198), pickerS(k, 17), pickerS(k, 128), pickerS(k, 34)}
	case 4:
		return k.mimiCardRect()
	default:
		return k.guideButtonRect()
	}
}

func guideArea(a, b pickerRect) int {
	i := intersectComicRect(a, b)
	return i.W * i.H
}

// Chooses nearby positions without covering the real control, even along edges.
func guidePlaceSpotlight(t, bounds, work pickerRect, bw, bh, z int) (pickerRect, pickerRect, int) {
	return guidePlaceSpotlightMode(t, bounds, work, bw, bh, z, false)
}
func guidePlaceSpotlightMode(t, bounds, work pickerRect, bw, bh, z int, below bool) (bubble, pet pickerRect, side int) {
	gap := 12
	add := func(r pickerRect, b pickerRect) pickerRect {
		r.X = clamp(r.X, b.X, max(b.X, b.X+b.W-r.W))
		r.Y = clamp(r.Y, b.Y, max(b.Y, b.Y+b.H-r.H))
		return r
	}
	cx, cy := t.X+t.W/2, t.Y+t.H/2
	boxes := []pickerRect{
		{t.X + t.W + gap, cy - bh/2, bw, bh},
		{t.X - bw - gap, cy - bh/2, bw, bh},
		{cx - bw/2, t.Y + t.H + gap, bw, bh},
		{cx - bw/2, t.Y - bh - gap, bw, bh},
	}
	mascots := []pickerRect{
		{t.X + t.W + 7, cy - z/2, z, z},
		{t.X - z - 7, cy - z/2, z, z},
		{cx - z/2, t.Y + t.H + 7, z, z},
		{cx - z/2, t.Y - z - 7, z, z},
	}
	mascots = append(mascots,
		pickerRect{t.X - z - 7, t.Y + t.H + 7, z, z},
		pickerRect{t.X - z - 7, t.Y - z - 7, z, z},
		pickerRect{t.X + t.W + 7, t.Y + t.H + 7, z, z},
		pickerRect{t.X + t.W + 7, t.Y - z - 7, z, z},
	)
	best := int(^uint(0) >> 1)
	for i, b := range boxes {
		if i == 0 {
			b.W = clamp(work.X+work.W-b.X, min(294, bw), bw)
		}
		if i == 1 {
			b.W = clamp(t.X-gap-work.X, min(294, bw), bw)
			b.X = t.X - gap - b.W
		}
		b = add(b, work)
		candidates := append(append([]pickerRect(nil), mascots...),
			pickerRect{b.X - z - 7, cy - z/2, z, z}, pickerRect{b.X + b.W + 7, cy - z/2, z, z},
			pickerRect{cx - z/2, b.Y - z - 7, z, z}, pickerRect{cx - z/2, b.Y + b.H + 7, z, z},
		)
		for j, m := range candidates {
			m = add(m, bounds)
			score := 160*guideArea(b, t) + 140*guideArea(m, t) + 90*guideArea(m, b)
			if below && (i != 2 || b.Y < t.Y+t.H+4) {
				score += 1600
			}
			score += 2*(absMimi(b.X-boxes[i].X)+absMimi(b.Y-boxes[i].Y)) + bw - b.W
			score += 3*(absMimi(m.X-candidates[j].X)+absMimi(m.Y-candidates[j].Y)) + j + absMimi(m.X+z/2-cx) + absMimi(m.Y+z/2-cy)
			if score < best {
				best, bubble, pet, side = score, b, m, i
			}
		}
	}
	return
}

func guideBubbleLayout(w, h, side int) guideRects {
	left, top, right, bottom := 0, 0, w, h
	switch side {
	case 0:
		left = 12
	case 1:
		right -= 12
	case 2:
		top = 12
	case 3:
		bottom -= 12
	}
	r := guideRects{main: pickerRect{left, top, right - left, bottom - top}}
	x, end := left+15, right-15
	width := end - x
	r.title = pickerRect{x, top + 35, width, 28}
	r.body = pickerRect{x, top + 66, width, 47}
	r.practice = pickerRect{x, top + 111, width, 24}
	r.tip = pickerRect{x, top + 136, width, 27}
	y := bottom - 47
	r.body.H = max(20, min(r.body.H, y-r.body.Y-4))
	next := min(146, width*47/100)
	back := min(80, width*24/100)
	r.b[guideSkip] = pickerRect{x, y, min(87, max(20, width-next-back-12)), 38}
	r.b[guideNext] = pickerRect{end - next, y, next, 38}
	r.b[guideBack] = pickerRect{end - next - back - 6, y, back, 38}
	r.b[guideTry] = pickerRect{x, r.practice.Y, (width - 8) / 2, r.practice.H}
	r.b[guideTry2] = pickerRect{x + r.b[guideTry].W + 8, r.practice.Y, width - r.b[guideTry].W - 8, r.practice.H}
	return r
}

func (g *mimiGuide) spotSize(available int) (int, int) {
	if g.label(guideTry) != "" {
		return min(344, available), 214
	}
	return min(386, available), 183
}
func (g *mimiGuide) guideRects(w, h int) guideRects {
	if g.spot != nil {
		r := guideBubbleLayout(w, h, g.spot.side)
		if g.a != nil && g.focusID() == "@practice" {
			r.title.Y, r.title.H = 30, 24
			r.body = pickerRect{15, 51, w - 30, 29}
			r.b[guideSkip] = pickerRect{15, h - 45, 102, 30}
			r.b[guideBack] = pickerRect{123, h - 45, 77, 30}
		}
		return r
	}
	return guideLayout(w, h)
}

// A guide inside the real picker owns no desktop overlay window. Its bubble
// is a clipped child; the shade and Mimi are painted into the picker canvas.
func (g *mimiGuide) initSpotlight() {
	if g.a.windows[g.a.hwnd] != "_picker" {
		return
	}
	g.spot = &guideSpotlight{oldHidden: g.a.pickerGridHidden, oldScroll: g.a.pickerScroll, oldLeft: g.a.pickerLeftScroll}
	g.a.pickerGridHidden = false
	invalidate(g.a.hwnd)
}

func (a *Application) guideBlocksPicker(hwnd uintptr) bool {
	return guide != nil && guide.a == a && guide.spot != nil && guide.spot.active && hwnd == a.hwnd && !a.guideAllowsSelection()
}

// Child HWND and client painting stay clipped to the selector. Losing
// foreground to another display must not hide or reset the current step.
func guideHostVisible(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	shown, _, _ := guideWindowVisible.Call(hwnd)
	minimized, _, _ := pPickerIsIconic.Call(hwnd)
	return shown != 0 && minimized == 0
}

// This is a child of the picker, not a desktop overlay. Switching to
// another program must not erase the tour while the picker is still visible.
func (g *mimiGuide) guideForeground() bool { return guideHostVisible(g.a.hwnd) }
func (a *Application) guideAllowsSelection() bool {
	return guide != nil && guide.a == a && guide.spot != nil && guide.focusID() == "@practice"
}

func (g *mimiGuide) hideSpotlight() {
	q := g.spot
	if q == nil || !q.active {
		return
	}
	q.active = false
	g.clock.set(mimiSuspendedFrame)
	if !q.depart.IsZero() {
		q.from, q.depart = q.pos, time.Time{}
	}
	pShowWindow.Call(g.h, SW_HIDE)
	invalidate(g.a.hwnd)
}

func (g *mimiGuide) syncSpotlight(now time.Time) { g.layoutSpotlight(now, true) }

func (g *mimiGuide) layoutSpotlight(now time.Time, present bool) {
	q := g.spot
	if q == nil {
		return
	}
	a := g.a
	// The bubble is already a child of the moving picker. Don't walk Mimi
	// or invalidate this window just because its screen position is changing.
	if a.titleDrag.hwnd == a.hwnd && a.hwnd != 0 {
		return
	}
	if !g.guideForeground() {
		g.hideSpotlight()
		return
	}
	w, h := getClient(a.hwnd)
	if w < 300 || h < 285 {
		g.hideSpotlight()
		return
	}
	key := guideSpotState{w, h, a.pickerScroll, a.pickerLeftScroll, g.step, a.pickerDisplayScale, a.pickerGridHidden, g.selected}
	if key != q.key || q.bubble.W == 0 {
		k := a.pickerUI(w, h)
		target := g.activeFocusTarget(k, w, a.store.Snapshot())
		key.scroll, key.left = a.pickerScroll, a.pickerLeftScroll
		target = intersectComicRect(target, pickerRect{3, 3, w - 6, h - 6})
		if g.focusID() != "@practice" && (target.W <= 0 || target.H <= 0) {
			g.hideSpotlight()
			return
		}
		// No screen work-area fallback: the entire presentation belongs inside
		// the selector at every DPI and size. Windows additionally clips the child.
		work := pickerRect{12, 12, w - 24, h - 24}
		bw, bh := g.spotSize(work.W)
		z := guideFixedCatSize(work)
		badge := target
		id := g.focusID()
		if id != "" && id[0] != '@' && id != "web_add" {
			badge = pickerCardContent(k, target).badge
		}
		pet := guideCheckPet(target, badge, work, z)
		bubble, side := guideBubbleBesideFocus(target, pet, work, bw, bh)
		if g.focusID() == "@practice" {
			bubble, pet = guideLivePickerLayout(k, work, z)
			side = 3
			target = k.launchRect()
			badge = pickerRect{}
		}
		q.advancePet(now)
		// A rapid click begins from the painted intermediate position instead
		// of jumping to either page's endpoint.
		if q.pos.W == 0 {
			q.pos = pet
		}
		// Reserve both rectangles and interpolate size only if a narrow layout requires it.
		if pet != q.pet {
			q.from, q.depart = q.pos, now
			d := math.Hypot(float64(pet.X-q.pos.X), float64(pet.Y-q.pos.Y))
			q.duration = time.Duration(clamp(int(170+d*1.07), 205, 550)) * time.Millisecond
			g.clock.set(mimiAnimationFrame)
		}
		moved := bubble != q.bubble
		reshape := moved || side != q.side || target != q.target
		reflow := bubble.W != q.bubble.W || bubble.H != q.bubble.H || side != q.side
		q.bubble, q.target, q.pet, q.badge, q.side, q.key = bubble, target, pet, badge, side, key
		if moved {
			pSetWindowPos.Call(g.h, 0, signed(bubble.X), signed(bubble.Y), uintptr(bubble.W), uintptr(bubble.H), SWP_NOACTIVATE|0x0100)
		}
		if reflow {
			g.refresh()
		}
		if reshape {
			g.shapeSpotlight()
		}
		invalidate(a.hwnd)
	}
	if present && !q.active && q.depart.IsZero() && q.pos.W > 0 && q.pos != q.pet {
		q.from, q.depart = q.pos, now
	}
	if q.advancePet(now) {
		invalidate(a.hwnd)
	}
	if q.depart.IsZero() {
		g.clock.set(mimiSuspendedFrame)
	} else {
		g.clock.set(mimiAnimationFrame)
	}
	if present && !q.active {
		q.active = true
		pShowWindow.Call(g.h, 4) // SW_SHOWNOACTIVATE: never take foreground when switching back.
		invalidate(a.hwnd)
	}
}

func guidePetPosition(from, to pickerRect, progress float64) pickerRect {
	v := min(1., max(0., progress))
	f := v * v * (3 - 2*v)
	return pickerRect{
		from.X + int(math.Round(float64(to.X-from.X)*f)),
		from.Y + int(math.Round(float64(to.Y-from.Y)*f)),
		from.W + int(math.Round(float64(to.W-from.W)*f)),
		from.H + int(math.Round(float64(to.H-from.H)*f)),
	}
}

func (q *guideSpotlight) advancePet(now time.Time) bool {
	next := q.pet
	if !q.depart.IsZero() && q.duration > 0 {
		progress := float64(now.Sub(q.depart)) / float64(q.duration)
		if progress < 1 && comicMotionAllowed() {
			next = guidePetPosition(q.from, q.pet, progress)
		} else {
			q.depart = time.Time{}
		}
	}
	moved := next != q.pos || !q.depart.IsZero()
	q.pos = next
	return moved
}

func (g *mimiGuide) shapeSpotlight() {
	w, h := getClient(g.h)
	r := guideBubbleLayout(w, h, g.spot.side).main
	pts := guideTailTo(r, g.spot.side, g.spot.target.X+g.spot.target.W/2-g.spot.bubble.X, g.spot.target.Y+g.spot.target.H/2-g.spot.bubble.Y)
	region, _, _ := pCreateRoundRectRgn.Call(signed(r.X), signed(r.Y), signed(r.X+r.W+1), signed(r.Y+r.H+1), 42, 42)
	var tri uintptr
	if g.spot.target.W > 0 {
		tri, _, _ = gdi32.NewProc("CreatePolygonRgn").Call(uintptr(unsafe.Pointer(&pts[0])), 3, 2)
	}
	if region == 0 {
		if tri != 0 {
			pDeleteObject.Call(tri)
		}
		return
	}
	if tri != 0 {
		gdi32.NewProc("CombineRgn").Call(region, region, tri, 2)
		pDeleteObject.Call(tri)
	}
	if ok, _, _ := guideSetWindowRegion.Call(g.h, region, 1); ok == 0 {
		pDeleteObject.Call(region)
	}
}

func guideTailTo(r pickerRect, side, tx, ty int) [3]POINT {
	x, y, a, b := int32(r.X), int32(r.Y), int32(r.X+r.W-1), int32(r.Y+r.H-1)
	m, n := int32(clamp(tx, r.X+26, r.X+r.W-26)), int32(clamp(ty, r.Y+25, r.Y+r.H-25))
	switch side {
	case 0:
		return [3]POINT{{x + 3, n - 10}, {x - 11, n + 6}, {x + 3, n + 9}}
	case 1:
		return [3]POINT{{a - 3, n - 10}, {a + 11, n + 6}, {a - 3, n + 9}}
	case 2:
		return [3]POINT{{m - 13, y + 3}, {m + 5, y - 11}, {m + 10, y + 3}}
	default:
		return [3]POINT{{m - 13, b - 3}, {m + 5, b + 11}, {m + 10, b - 3}}
	}
}
func guideCount(step int, pages ...int) string {
	total := guideSteps
	if len(pages) > 0 {
		total = pages[0]
	}
	return fmt.Sprintf("%02d / %02d", step+1, total)
}

func paintGuidePaw(p *Canvas, x, y int, ink uintptr) {
	for _, d := range [][2]int{{1, 4}, {5, 1}, {10, 1}, {14, 4}} {
		p.rounded(x+d[0], y+d[1], 3, 4, 1, ink)
	}
	p.rounded(x+4, y+7, 10, 7, 3, ink)
}
func (g *mimiGuide) paintSpotBubble(p *Canvas) {
	r := g.guideRects(p.W, p.H)
	panel, ink, sub, accent, edge := dRGB(251, 244, 255), dRGB(47, 27, 58), dRGB(88, 61, 105), dRGB(110, 62, 154), dRGB(174, 112, 218)
	// A fine lilac outline also covers the asymmetrical pointer.
	b := r.main
	p.fill(0, 0, p.W, p.H, edge)
	p.rounded(b.X+1, b.Y+1, b.W-2, b.H-2, 20, panel)
	if g.spot != nil && g.spot.target.W > 0 {
		q := g.spot
		tx, ty := q.target.X+q.target.W/2-q.bubble.X, q.target.Y+q.target.H/2-q.bubble.Y
		tail := guideTailTo(b, q.side, tx, ty)
		p.comicPoly(tail[:], panel)
	}
	x, y := r.title.X, b.Y
	p.rounded(x, y+8, 23, 21, 9, dRGB(238, 217, 250))
	paintGuidePaw(p, x+3, y+11, accent)
	p.fitLabel(guideName(), pickerRect{x + 29, y + 8, r.title.W - 105, 21}, 13, 10, accent, true, DT_LEFT)
	badge := pickerRect{x + r.title.W - 57, y + 8, 57, 21}
	p.rounded(badge.X, badge.Y, badge.W, badge.H, 10, dRGB(240, 224, 251))
	p.fitLabel(guideCount(g.step, g.totalPages()), badge, 12, 10, accent, true, DT_CENTER)
	page := g.guidePage()
	p.fitLabel(page.title.text(), r.title, 21, 13, ink, true, DT_LEFT)
	paintGuideParagraph(p, page.body.text(), r.body, 14, 11, sub)
	if g.label(guideTry) != "" {
		tip := page.tip.text()
		if g.focusID() == "@theme" && g.alternate {
			accent = dRGB(37, 116, 113)
		}
		paintGuideParagraph(p, tip, r.tip, 12, 9, sub)
		if g.focusID() == "@theme" {
			for i := 0; i < 3; i++ {
				p.rounded(x+r.tip.W-31+i*11, r.tip.Y+13, 7, 6, 3, mixComic(panel, accent, 75+i*76))
			}
		}
	}
	// One thin progress rail, removed from the text and the native controls.
	bar := pickerRect{x + r.title.W - 57, y + 31, 57, 2}
	if bar.W > 0 {
		p.rounded(bar.X, bar.Y, bar.W, bar.H, 1, dRGB(222, 197, 238))
		p.rounded(bar.X, bar.Y, bar.W*(g.step+1)/g.totalPages(), bar.H, 1, accent)
	}
}
func (a *Application) paintGuideHighlight(p *Canvas) {
	g := guide
	if g == nil || g.a != a || g.spot == nil || !g.spot.active || !g.guideForeground() {
		return
	}
	r := g.spot.target
	q := g.spot
	// Alpha-blend through four rectangles to leave exactly one live, undimmed
	// target. The clip DC is the picker's own client/back buffer.
	cut := intersectComicRect(pickerRect{r.X - 4, r.Y - 4, r.W + 8, r.H + 8}, pickerRect{0, 0, p.W, p.H})
	if q.shade.dc == 0 {
		buf, pixels := openFrameAtlas(p.HDC, 1, 1)
		if len(pixels) == 1 {
			pixels[0] = 0x00080610
			q.shade = buf
		} else {
			buf.clear()
		}
	}
	if a.guideAllowsSelection() && q.shade.dc != 0 {
		// Paint an in-client dark frame around the two live regions. Do not
		// intercept the real picker cards, launch controls or native scrolling.
		k := a.pickerUI(p.W, p.H)
		for _, b := range guidePracticeShade(k, p.W, p.H) {
			pPanelAlphaBlend.Call(p.HDC, signed(b.X), signed(b.Y), uintptr(b.W), uintptr(b.H), q.shade.dc, 0, 0, 1, 1, 0x00a40000)
		}
	} else if q.shade.dc != 0 && r.W == 0 {
		pPanelAlphaBlend.Call(p.HDC, 0, 0, uintptr(p.W), uintptr(p.H), q.shade.dc, 0, 0, 1, 1, 0x00b20000)
	} else if q.shade.dc != 0 {
		bottom, right := cut.Y+cut.H, cut.X+cut.W
		for _, block := range []pickerRect{{0, 0, p.W, cut.Y}, {0, bottom, p.W, p.H - bottom}, {0, cut.Y, cut.X, cut.H}, {right, cut.Y, p.W - right, cut.H}} {
			if block.W > 0 && block.H > 0 {
				pPanelAlphaBlend.Call(p.HDC, signed(block.X), signed(block.Y), uintptr(block.W), uintptr(block.H), q.shade.dc, 0, 0, 1, 1, 0x00b20000)
			}
		}
	}

	// Use only the approved left/right sprites. No synchronous asset load,
	// and no older gestures to fall back to when starting the tour.
	if q.pos.W > 0 {
		if q.sprite.dc == 0 {
			q.sprite, q.pixels = openFrameAtlas(p.HDC, petSize, petSize)
		}
		if len(q.pixels) == petSize*petSize {
			frame := unsafe.Slice((*byte)(unsafe.Pointer(&q.pixels[0])), len(q.pixels)*4)
			shown := false
			if !q.depart.IsZero() && q.duration > 0 && comicMotionAllowed() {
				b := mimiApprovedData.Load()
				if b != nil {
					dir := "catWalkRight"
					if q.from.X > q.pet.X {
						dir = "catWalkLeft"
					}
					if clip := b.clips[dir]; clip != nil {
						t := min(1., max(0., float64(time.Since(q.depart))/float64(q.duration)))
						tick := guideWalkTick(t, len(clip.frames))
						if t >= .94 {
							tick = len(clip.frames) - 1
						}
						shown = q.cursor.draw(clip, tick, frame)
					}
				}
			}
			if !shown {
				// Use the identical approved neutral cel from the walk loop.
				if b := mimiApprovedData.Load(); b != nil {
					if clip := b.clips["catWalkRight"]; clip != nil {
						shown = q.cursor.draw(clip, 0, frame)
					}
				}
				if !shown {
					q.cursor = mimiMotionCursor{}
					clear(frame)
					shown = paintTourFourPawMimi(frame, 0, false, 1)
				}
			}
			if shown {
				c := intersectComicRect(q.pos, pickerRect{0, 0, p.W, p.H})
				if c == q.pos {
					pPanelAlphaBlend.Call(p.HDC, signed(c.X), signed(c.Y), uintptr(c.W), uintptr(c.H), q.sprite.dc, 0, 0, petSize, petSize, 0x01ff0000)
				}
			}
		}
	}
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if q.badge != r && q.badge.W > 0 {
		b := q.badge
		p.line(b.X-2, b.Y+b.H+2, b.X+b.W+2, b.Y+b.H+2, dRGB(241, 191, 255), 2)
	}
	// Double-outline corner marks contrast with both pale and dark themes.
	x, y, x2, y2 := r.X, r.Y, r.X+r.W-1, r.Y+r.H-1
	x, y, x2, y2 = max(2, x-2), max(2, y-2), min(p.W-3, x2+2), min(p.H-3, y2+2)
	c := dRGB(226, 183, 255)
	for _, v := range [][4]int{{x, y, x2, y}, {x, y2, x2, y2}, {x, y, x, y2}, {x2, y, x2, y2}} {
		p.line(v[0], v[1], v[2], v[3], dRGB(31, 20, 48), 5)
		p.line(v[0], v[1], v[2], v[3], c, 2)
	}
	for _, v := range [][4]int{{x, y, 1, 1}, {x2, y, -1, 1}, {x, y2, 1, -1}, {x2, y2, -1, -1}} {
		d := min(12, min(r.W, r.H)/3)
		p.line(v[0], v[1], v[0]+v[2]*d, v[1], dRGB(255, 240, 202), 3)
		p.line(v[0], v[1], v[0], v[1]+v[3]*d, dRGB(255, 240, 202), 3)
	}
}

// Retain the approved anticipation and settle; skip the long idle holds.
func guideWalkTick(t float64, frames int) int {
	return clamp(int(math.Round(28+t*286)), 0, frames-1)
}

// Keep Mimi beside the explanation, on the same horizontal band. Test both
// sides before shrinking the sprite; a rightmost card must never send her
// to the top corner. The sign of the walk is resolved from its real endpoints.
func guideSideAnchor(target, bubble, work pickerRect, z int) pickerRect {
	cy := bubble.Y + bubble.H/2
	for size := min(z, 184); size >= 56; size -= 8 {
		y := clamp(cy-size/2, work.Y, work.Y+work.H-size)
		for _, x := range []int{bubble.X + bubble.W + 8, bubble.X - size - 8} {
			r := pickerRect{x, y, size, size}
			if intersectComicRect(r, work) == r && guideArea(r, target) == 0 {
				return r
			}
		}
	}
	size := min(56, min(work.W, work.H))
	left, right := work.X, work.X+work.W-size
	best, score := pickerRect{}, int(^uint(0)>>1)
	for _, x := range []int{right, left} {
		r := pickerRect{x, clamp(cy-size/2, work.Y, work.Y+work.H-size), size, size}
		c := guideArea(r, bubble)*2 + guideArea(r, target)*3
		if c < score {
			best, score = r, c
		}
	}
	return best
}

// The checkbox is the visual anchor; the cat is never laid out relative to
// the Next button. The fixed sprite size is chosen once per viewport.
func guideCheckPet(target, badge, work pickerRect, z int) pickerRect {
	x := target.X + target.W + 6
	y := badge.Y + badge.H/2 - z/2
	return pickerRect{clamp(x, work.X, work.X+work.W-z), clamp(y, work.Y, work.Y+work.H-z), z, z}
}

func guideBubbleBesideFocus(t, pet, bounds pickerRect, bw, bh int) (pickerRect, int) {
	cx, cy := t.X+t.W/2, t.Y+t.H/2
	right, down := bounds.X+bounds.W, bounds.Y+bounds.H
	boxes := []pickerRect{
		{t.X + t.W + 12, cy - bh/2, bw, bh}, {t.X - bw - 12, cy - bh/2, bw, bh},
		{cx - bw/2, t.Y + t.H + 12, bw, bh}, {cx - bw/2, t.Y - bh - 12, bw, bh},
	}
	best, bestSide, minScore := boxes[0], 0, int(^uint(0)>>1)
	consider := func(i int, r pickerRect, spaced bool) {
		if r.W < 270 || r.H < 158 {
			return
		}
		r.X = clamp(r.X, bounds.X, right-r.W)
		r.Y = clamp(r.Y, bounds.Y, down-r.H)
		score := 140*guideArea(r, pet) + 4*(absMimi(r.X-boxes[i].X)+absMimi(r.Y-boxes[i].Y)) + 14*(bw-r.W+bh-r.H)
		if n := guideArea(r, t); n != 0 {
			score += 1000000 + 700*n
		}
		if i != 2 {
			score += 28
		}
		if !spaced {
			score += 20
		}
		if score < minScore {
			best, bestSide, minScore = r, i, score
		}
	}
	for i, r := range boxes {
		consider(i, r, true)
	}
	for _, gap := range []int{12, 5} {
		rightW := min(bw, right-(t.X+t.W+gap))
		leftW := min(bw, t.X-gap-bounds.X)
		belowH := min(bh, down-(t.Y+t.H+gap))
		aboveH := min(bh, t.Y-gap-bounds.Y)
		for _, y := range []int{cy - bh/2, pet.Y + pet.H + 4, pet.Y - bh - 4} {
			consider(0, pickerRect{t.X + t.W + gap, y, rightW, bh}, gap == 12)
			consider(1, pickerRect{t.X - gap - leftW, y, leftW, bh}, gap == 12)
		}
		for _, x := range []int{cx - bw/2, pet.X - bw - 4, pet.X + pet.W + 4} {
			consider(2, pickerRect{x, t.Y + t.H + gap, bw, belowH}, gap == 12)
			consider(3, pickerRect{x, t.Y - gap - aboveH, bw, aboveH}, gap == 12)
		}
	}
	return best, bestSide
}

const guidePickerPracticeStrip = 146

func guideFixedCatSize(work pickerRect) int { return min(254, min(work.W/3, work.H*54/100)) }
func guideLivePickerLayout(k pickerGeometry, work pickerRect, z int) (pickerRect, pickerRect) {
	launch := k.launchRect()
	ww := min(370, work.W)
	x := clamp(launch.X+launch.W-ww, work.X, work.X+work.W-ww)
	bubble := pickerRect{x, max(work.Y, launch.Y-141), ww, 132}
	// Keep the cat on the badge side of the explanation and out of the real
	// Launch control even when the window is at its smallest supported size.
	right := work.X + work.W - z
	pet := pickerRect{right, clamp(bubble.Y-z-5, work.Y, work.Y+work.H-z), z, z}
	return bubble, pet
}

// Keep Mimi next to the focus, not wherever a free square happened to be.
// When a target touches the right edge, remain on that side above or below it.
func guideRightAnchor(target, bubble, work pickerRect, z int) pickerRect {
	right, bottom := work.X+work.W-z, work.Y+work.H-z
	x := clamp(target.X+target.W+9, work.X, right)
	cy := target.Y + target.H/2
	at := func(y int) pickerRect { return pickerRect{x, clamp(y, work.Y, bottom), z, z} }
	center := at(cy - z/2)
	best, score := center, 1<<30
	for _, v := range []pickerRect{center, at(target.Y - z - 9), at(target.Y + target.H + 9), at(bubble.Y - z - 8), at(bubble.Y + bubble.H + 8)} {
		cost := guideArea(v, target)*90 + guideArea(v, bubble)*30 + absMimi(v.Y-center.Y)
		if cost < score {
			best, score = v, cost
		}
	}
	return best
}

func guidePracticeShade(k pickerGeometry, w, h int) []pickerRect {
	launch := k.launchRect()
	left, right := k.CenterX-4, k.CenterX+k.CenterW+4
	top, bottom := k.PanelTop-3, k.FooterY+launch.H+4
	possible := []pickerRect{
		{0, 0, w, top}, {0, bottom, w, h - bottom}, {0, top, left, bottom - top},
		{right, top, w - right, launch.Y - top - 4},
		{right, launch.Y - 4, launch.X - right - 4, launch.H + 8},
		{launch.X + launch.W + 4, launch.Y - 4, w - launch.X - launch.W - 4, launch.H + 8},
	}
	var out []pickerRect
	for _, r := range possible {
		if r.W > 0 && r.H > 0 {
			out = append(out, r)
		}
	}
	return out
}
