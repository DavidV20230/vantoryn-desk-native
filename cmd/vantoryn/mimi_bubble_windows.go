//go:build windows

package main

import "unsafe"

var (
	petCreatePolygonRegion = gdi32.NewProc("CreatePolygonRgn")
	petCombineRegion       = gdi32.NewProc("CombineRgn")
)

const (
	mimiTailRight = iota
	mimiTailLeft
	mimiTailBottom
	mimiTailTop
)

type mimiSpeechLoc struct{ x, y, side, tailAt int }

func mimiSpeechAnchor(pet POINT, size int) POINT {
	return POINT{pet.X + int32(mimiArtCoord(size, 112)), pet.Y + int32(mimiArtCoord(size, 145))}
}
func mimiArtCoord(size, n int) int { return (size*n + petSize/2) / petSize }

func mimiSpeechPlacement(area RECT, pet POINT, size, w, h int) mimiSpeechLoc {
	l, t, r, b := int(area.Left)+4, int(area.Top)+4, int(area.Right)-4, int(area.Bottom)-4
	anchor := mimiSpeechAnchor(pet, size)
	cx, head := int(anchor.X), int(anchor.Y)
	// Windows include transparent gutters around the sprite; attach to the
	// painted cheek, rather than leaving a floating gap at the HWND's edge.
	leftCheek := int(pet.X) + mimiArtCoord(size, 62)
	rightCheek := int(pet.X) + mimiArtCoord(size, 169)
	x, y, side := leftCheek-w-4, head-h/2, mimiTailRight
	if x < l {
		if rightCheek+4+w <= r {
			x, side = rightCheek+4, mimiTailLeft
		} else {
			x, side = cx-w/2, mimiTailBottom
			y = int(pet.Y) + mimiArtCoord(size, 94) - h - 4
			below := int(pet.Y) + mimiArtCoord(size, 218) + 4
			if y < t && below+h <= b {
				y, side = below, mimiTailTop
			}
		}
	}
	x, y = clamp(x, l, max(l, r-w)), clamp(y, t, max(t, b-h))
	at := head - y - 6
	if side == mimiTailBottom || side == mimiTailTop {
		at = cx - x - 6
	}
	return mimiSpeechLoc{x, y, side, at}
}

func petDialogueShape(w, h, side, at int) (pickerRect, [3]POINT, [3]POINT) {
	if side == mimiTailTop {
		b := pickerRect{0, 12, w, h - 12}
		x := int32(clamp(at, 30, w-30))
		return b, [3]POINT{{x - 9, 14}, {x + 6, 1}, {x + 12, 14}}, [3]POINT{{x - 6, 16}, {x + 5, 4}, {x + 8, 16}}
	}
	if side == mimiTailBottom {
		b := pickerRect{0, 0, w, h - 12}
		x := int32(clamp(at, 30, w-30))
		e, tip, in := int32(h-14), int32(h-1), int32(h-4)
		return b, [3]POINT{{x - 9, e}, {x + 6, tip}, {x + 12, e}}, [3]POINT{{x - 6, e - 2}, {x + 5, in}, {x + 8, e - 2}}
	}
	b := pickerRect{11, 0, w - 22, h}
	y := int32(clamp(at, 24, h-24))
	e, tip, in := int32(w-13), int32(w-1), int32(w-4)
	if side == mimiTailLeft {
		e, tip, in = 13, 1, 4
	}
	return b, [3]POINT{{e, y - 9}, {tip, y + 6}, {e, y + 11}}, [3]POINT{{e, y - 6}, {in, y + 5}, {e, y + 7}}
}

func shapePetDialogue(hwnd uintptr, w, h int) {
	b, tail, _ := petDialogueShape(w, h, petDlg.tailSide, petDlg.tailAt)
	reg, _, _ := pCreateRoundRectRgn.Call(signed(b.X), signed(b.Y), signed(b.X+b.W+1), signed(b.Y+b.H+1), uintptr(2*mimiBubbleRadius(studioStyle)), uintptr(2*mimiBubbleRadius(studioStyle)))
	if reg == 0 {
		return
	}
	if tri, _, _ := petCreatePolygonRegion.Call(uintptr(unsafe.Pointer(&tail[0])), 3, 1); tri != 0 {
		petCombineRegion.Call(reg, reg, tri, 2)
		pDeleteObject.Call(tri)
	}
	if ok, _, _ := pSetWindowRgn.Call(hwnd, reg, 1); ok == 0 {
		pDeleteObject.Call(reg)
	}
}

// The native window and its hit region follow the cat without stealing focus.
func followPetDialogue(p *mimiDesktopPet) {
	hwnd := petDlg.h
	if hwnd == 0 || !p.showing {
		return
	}
	area := mimiWorkAreaAt(p.h, p.petCenter())
	r := getRect(hwnd)
	w, h := int(r.Right-r.Left), int(r.Bottom-r.Top)
	loc := mimiSpeechPlacement(area, p.pos, p.extent(), w, h)
	petDlg.anchor = mimiSpeechAnchor(p.pos, p.extent())
	changedSide := petDlg.tailSide != loc.side
	changedShape := changedSide || petDlg.tailAt != loc.tailAt
	petDlg.tailSide, petDlg.tailAt = loc.side, loc.tailAt
	if loc.x != int(r.Left) || loc.y != int(r.Top) {
		pSetWindowPos.Call(hwnd, 0, signed(loc.x), signed(loc.y), 0, 0, SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE)
	}
	if changedSide && petDlg.edit != 0 {
		edit := petChatInput(w, h)
		moveChildEdit(petDlg.edit, edit.X, edit.Y, edit.W, edit.H)
	}
	if changedShape {
		shapePetDialogue(hwnd, w, h)
		invalidate(hwnd)
	}
}

func mimiWorkAreaAt(hwnd uintptr, pt POINT) RECT {
	area := workArea(hwnd)
	packed := uintptr(uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32)
	if mon, _, _ := monitorFromMimiPoint.Call(packed, 2); mon != 0 {
		info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if ok, _, _ := pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&info))); ok != 0 {
			area = info.Work
		}
	}
	return area
}
