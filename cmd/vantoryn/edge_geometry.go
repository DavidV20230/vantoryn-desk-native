package main

// Pure layout logic shared by Win32 edge docking and unit tests.
// Side tabs are compact icon chips, not tall empty panels.
type dockBounds struct{ Left, Top, Right, Bottom int }

func dockTabPosition(side string, area dockBounds, normalX, normalY, tabW, tabH int) (x, y int) {
	x = clamp(normalX, area.Left+8, area.Right-tabW-8)
	y = clamp(normalY, area.Top+8, area.Bottom-tabH-8)
	switch side {
	case "left":
		x = area.Left
	case "right":
		x = area.Right - tabW
	case "top":
		y = area.Top
	case "bottom":
		y = area.Bottom - tabH
	}
	return
}
func dockTabOpenSlot(side string, area dockBounds, normalX, normalY, w, h int, occupied []dockBounds) (int, int) {
	x, y := dockTabPosition(side, area, normalX, normalY, w, h)
	horizontal := side == "top" || side == "bottom"
	origin, minPos, maxPos, step := y, area.Top+8, area.Bottom-h-8, h+6
	if horizontal {
		origin, minPos, maxPos, step = x, area.Left+8, area.Right-w-8, w+6
	}
	free := func(tx, ty int) bool {
		for _, r := range occupied {
			if tx < r.Right+4 && tx+w+4 > r.Left && ty < r.Bottom+4 && ty+h+4 > r.Top {
				return false
			}
		}
		return true
	}
	for offset := 0; offset <= maxPos-minPos+step; offset += step {
		for _, direction := range []int{1, -1} {
			pos := clamp(origin+offset*direction, minPos, maxPos)
			tx, ty := x, y
			if horizontal {
				tx = pos
			} else {
				ty = pos
			}
			if free(tx, ty) {
				return tx, ty
			}
		}
	}
	return x, y
}

func dockExpandedPosition(side string, area dockBounds, normalX, normalY, normalW, normalH int) (x, y int) {
	x = clamp(normalX, area.Left, area.Right-normalW)
	y = clamp(normalY, area.Top, area.Bottom-normalH)
	switch side {
	case "left":
		x = area.Left
	case "right":
		x = area.Right - normalW
	case "top":
		y = area.Top
	case "bottom":
		y = area.Bottom - normalH
	}
	return
}
func nearestDockSide(area dockBounds, x, y, w, h, threshold int) string {
	// Choose the nearest touched work-area edge, not the first rule in a fixed order.
	type option struct {
		side     string
		distance int
	}
	choices := []option{{"left", x - area.Left}, {"right", area.Right - x - w}, {"top", y - area.Top}, {"bottom", area.Bottom - y - h}}
	best := ""
	minDistance := threshold + 1
	for _, c := range choices {
		if c.distance <= threshold && c.distance < minDistance {
			minDistance = c.distance
			best = c.side
		}
	}
	return best
}

func approachedDockSide(area dockBounds, startX, startY, x, y, w, h int) string {
	type edge struct {
		side       string
		distance   int
		approached bool
	}
	edges := [...]edge{
		{"left", x - area.Left, x < startX},
		{"right", area.Right - x - w, x > startX},
		{"top", y - area.Top, y < startY},
		{"bottom", area.Bottom - y - h, y > startY},
	}
	best, distance := "", 13
	for _, e := range edges {
		if e.approached && e.distance < distance {
			best, distance = e.side, e.distance
		}
	}
	return best
}

// A small readout is still useful without changing to a 38 px badge. Align
// its top edge only after the same intentional upward drop as other docks.
func widgetTitleDrop(id string, compact, auto bool, area dockBounds, startX, startY int, end dockBounds, clientW, clientH int) (side string, align bool) {
	if !auto || id == "" || id == "_picker" || id == "web_add" {
		return "", false
	}
	side = approachedDockSide(area, startX, startY, end.Left, end.Top, end.Right-end.Left, end.Bottom-end.Top)
	if side == "" {
		return "", false
	}
	// The workbench uses the normal badge and restores its prior view on click,
	// including when someone has shortened it enough to show a scrollbar.
	if id == "workbench" && side == "top" {
		return side, false
	}
	if compact || !widgetAllowsEdgeDrop(id, side, clientW, clientH) {
		if side == "top" {
			return side, true
		}
		return "", false
	}
	return side, false
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// nearestEdgeForCompact chooses the closest monitor edge for a freshly
// collapsed widget. Unlike nearestDockSide it does not require a 12px threshold.
func nearestEdgeForCompact(area dockBounds, x, y, w, h int) string {
	distances := []int{x - area.Left, area.Right - (x + w), y - area.Top, area.Bottom - (y + h)}
	sides := []string{"left", "right", "top", "bottom"}
	choice := 0
	for i := 1; i < 4; i++ {
		if distances[i] < distances[choice] {
			choice = i
		}
	}
	return sides[choice]
}
