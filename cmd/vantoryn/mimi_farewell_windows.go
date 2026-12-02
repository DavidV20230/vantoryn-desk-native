package main

import "unsafe"

type mimiFarewellRects struct{ label, title, body, hint, portrait, done pickerRect }

func farewellLayout(w, h int) mimiFarewellRects {
	x := max(17, w/17)
	split := w * 56 / 100
	txt := split - x - 10
	y := func(v int) int { return v * h / 294 }
	size := min(254, min(h-18, (w-split)*107/100))
	return mimiFarewellRects{
		label:    pickerRect{x + 24, y(30), txt - 24, max(16, y(22))},
		title:    pickerRect{x, y(65), txt, y(58)},
		body:     pickerRect{x, y(132), txt, y(33)},
		hint:     pickerRect{x, y(170), txt, y(35)},
		portrait: pickerRect{split + (w-split-size)/2, (h - size) / 2, size, size},
		done:     pickerRect{x, y(229), min(152, txt), max(31, y(44))},
	}
}

func paintMimiFarewell(c *Canvas, title string) {
	w, h := c.W, c.H
	r := farewellLayout(w, h)
	edge, paper, ink, plum, muted, honey := dRGB(205, 172, 214), dRGB(253, 246, 250), dRGB(53, 35, 67), dRGB(108, 65, 153), dRGB(101, 78, 119), dRGB(240, 188, 111)
	c.fill(0, 0, w, h, edge)
	c.rounded(1, 1, w-2, h-2, 13, paper)
	space := pickerRect{w * 56 / 100, 12, w - w*56/100 - 12, h - 24}
	c.rounded(space.X, space.Y, space.W, space.H, 21, dRGB(237, 222, 246))
	c.rounded(space.X+space.W/10, space.Y+space.H/6, space.W*8/10, space.H*3/4, space.W/3, dRGB(247, 236, 250))
	for _, o := range [][3]int{{16, 24, 8}, {76, 19, 11}, {84, 68, 6}, {20, 71, 5}} {
		xx, yy := space.X+o[0]*space.W/100, space.Y+o[1]*space.H/100
		c.line(xx-o[2]/2, yy, xx+o[2]/2, yy, honey, 2)
		c.line(xx, yy-o[2]/2, xx, yy+o[2]/2, honey, 2)
	}
	paintGuidePaw(c, r.label.X-24, r.label.Y+4, plum)
	c.fitLabel(uiPick("導覽完成 · 22 / 22", "导览完成 · 22 / 22", "TOUR COMPLETE   22 / 22", "案内終了 · 22 / 22"), r.label, 13, 10, plum, true, DT_LEFT)
	c.fitLabel(title, r.title, 45, 23, ink, true, DT_LEFT)
	c.rounded(r.title.X, r.title.Y+r.title.H+3, 35, 3, 1, honey)
	c.fitLabel(uiPick("你選的小工具會留在桌面。", "你选的小工具会留在桌面。", "Your widgets stay on the desktop.", "選んだツールはそのまま使えます。"), r.body, 18, 11, ink, false, DT_LEFT)
	c.fitLabel(uiPick("想重看導覽？回到選單按 F1。", "想重看导览？回到菜单按 F1。", "To revisit, press F1 in the picker.", "選択画面で F1 を押すと再表示。"), r.hint, 14, 10, muted, false, DT_LEFT)
	c.rounded(r.done.X, r.done.Y, r.done.W, r.done.H, 13, plum)
	c.fitLabel(uiPick("完成", "完成", "Done", "完了"), r.done, 18, 11, dRGB(255, 250, 255), true, DT_CENTER)

	buf, pixels := openFrameAtlas(c.HDC, petSize, petSize)
	defer buf.clear()
	if len(pixels) != petSize*petSize {
		return
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&pixels[0])), len(pixels)*4)
	drawn := false
	if b := mimiApprovedData.Load(); b != nil {
		if clip := b.clips["catWalkRight"]; clip != nil {
			var cursor mimiMotionCursor
			drawn = cursor.draw(clip, 0, data)
		}
	}
	if !drawn {
		drawn = paintTourFourPawMimi(data, 0, false, 1)
	}
	if drawn {
		v := r.portrait
		// Tighten only the framing: the neutral pose is not stretched.
		pPanelAlphaBlend.Call(c.HDC, signed(v.X+10), signed(v.Y+3), uintptr(v.W-20), uintptr(v.H-6), buf.dc, 33, 55, 160, 170, 0x01ff0000)
	}
}
