package main

// Reopening a widget keeps its saved desktop coordinates; a monitor change
// clamps it to the visible bounds. Never scatter windows randomly based on
// how many others happen to be open.
func clampFloatingPosition(x, y, w, h, left, top, screenW, screenH int) (int, int) {
	return clamp(x, left, left+screenW-w), clamp(y, top, top+screenH-h)
}
