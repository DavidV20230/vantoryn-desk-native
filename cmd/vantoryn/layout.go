package main

import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

// The titlebar is always fixed. Smaller information widgets render into a
// scrollable document below it instead of clipping their content.
func virtualWidgetHeight(id string, actual int) int {
	// These widgets paginate their own content; virtual scrolling must not
	// create an invisible extra page or break row hit testing.
	if id == "todo" || id == "news" || id == "clock" || id == "system" || id == "calendar" {
		return actual
	}
	minimum := map[string]int{
		"clock": 390, "calendar": 340, "focus": 330,
		"stocks": 490, "weather": 720,
		"system": 445, "gaming": 420,
		"market": 350, "crypto": 558, "cleaner": 290,
		"dnd": 270, "dock": 174, "report": 365,
		"news": 440, "workbench": 326,
	}
	if len(id) > 3 && id[:3] == "web" {
		return actual
	}
	if min := minimum[id]; actual < min {
		return min
	}
	return actual
}

func scrollLimit(documentH, clientH int) int {
	if documentH <= clientH {
		return 0
	}
	return documentH - clientH
}

func clampScroll(offset, documentH, clientH int) int {
	if offset < 0 {
		return 0
	}
	if offset > scrollLimit(documentH, clientH) {
		return scrollLimit(documentH, clientH)
	}
	return offset
}

func systemPanelIsSmall(w, h int) bool { return w < 430 || h < 350 }

func smallPanelButton(id string, w, h int) pickerRect {
	if id == "gaming" || (id == "crypto" && !cryptoUsesOriginalDetail(w, h)) {
		return pickerRect{}
	}
	if id == "system" {
		if systemPanelIsSmall(w, h) {
			return pickerRect{w - 154, 14, 28, 27}
		}
		return pickerRect{w - 181, 14, 55, 27}
	}
	if _, ok := state.WidgetDetailSize[id]; !ok || smallPanel(id, w, h) {
		return pickerRect{}
	}
	return pickerRect{w - 181, 14, 55, 27}
}
func smallPanel(id string, w, h int) bool {
	// Stock panels use one responsive document at every manual size.
	// Explicit collapse still uses the title-bar button and 38px icon.
	if id == "gaming" || id == "stocks" || id == "crypto" {
		return false
	}
	size, ok := state.WidgetDetailSize[id]
	return ok && (w < size[0] || h < size[1])
}
func widgetMinSize(id string, compact bool) (int32, int32) {
	if id == "crypto" && !compact {
		return 252, 316
	}
	if id == "stocks" && !compact {
		return 300, 218
	}
	if id == "gaming" && !compact {
		return 360, 420
	}
	if _, ok := state.WidgetDetailSize[id]; ok && !compact {
		if id == "calendar" {
			return 252, 226
		}
		return 252, 186
	}
	return detailMinSize(id, compact)
}
func detailMinSize(id string, compact bool) (int32, int32) {
	if compact {
		if id == "gaming" {
			return 320, state.GamingStripHeight
		}
		return 188, 106
	}
	switch id {
	case "dock":
		return 238, 156
	case "clock":
		return 295, 322
	case "stocks":
		return 620, 490
	case "weather":
		return 372, 616
	case "system":
		return 259, 198
	case "gaming":
		return 348, 400
	case "crypto":
		return 396, 558
	case "focus":
		return 316, 408
	case "calendar":
		return 312, 340
	case "market":
		return 400, 350
	case "report":
		return 400, 410
	case "cleaner":
		return 336, 290
	case "workbench":
		return 340, 210 // The full 326px document scrolls beneath its title.
	case "todo":
		return 316, 310
	case "note":
		return 296, 190
	case "news":
		return 336, 386
	default:
		return 300, 270
	}
}

// Inputs at the top of the stock and weather tools remain fixed while
// the forecast/quote content below them scrolls.
func widgetScrollStart(id string) int {
	switch id {
	case "crypto":
		return cryptoScrollTop
	case "weather", "stocks":
		return 119
	}
	return 57
}

// At narrow selector sizes, use two wider card columns instead of four
// unreadable ones. Paint and click-handling must use the same result.
func pickerColumns(clientWidth int) (columns, perPage int) {
	if clientWidth < 1000 {
		return 2, 8
	}
	return 4, 16
}

// Win32 non-client hit codes for the eight resize handles. The function is
// independent of Win32 so its full corner/edge matrix is unit-testable on Linux.
func resizeHitCode(x, y, width, height, margin int) int {
	if x < 0 || y < 0 || x >= width || y >= height {
		return 0
	}
	left, right := x < margin, x >= width-margin
	top, bottom := y < margin, y >= height-margin
	switch {
	case left && top:
		return 13
	case right && top:
		return 14
	case left && bottom:
		return 16
	case right && bottom:
		return 17
	case left:
		return 10
	case right:
		return 11
	case top:
		return 12
	case bottom:
		return 15
	}
	return 0
}

// The footer stays fixed while only rows above it scroll.
func visibleListRows(height, start, footer, rowHeight int) int {
	if rowHeight <= 0 {
		return 1
	}
	n := (height - start - footer) / rowHeight
	if n < 1 {
		return 1
	}
	return n
}
func todoVisibleRows(height int) int { return visibleListRows(height, 157, 108, 44) }
func todoFilteredIndices(done []bool, filter int) []int {
	out := make([]int, 0, len(done))
	// The "all" page groups unfinished work first and checked items last.
	if filter == 0 {
		for i, value := range done {
			if !value {
				out = append(out, i)
			}
		}
		for i, value := range done {
			if value {
				out = append(out, i)
			}
		}
		return out
	}
	for i, value := range done {
		if filter == 0 || (filter == 1 && !value) || (filter == 2 && value) {
			out = append(out, i)
		}
	}
	return out
}

// Compact charts use one range-cycle button instead of hiding 3-4 of 5 controls.
func nextRange(current string, order []string) string {
	if len(order) == 0 {
		return current
	}
	for i, v := range order {
		if v == current {
			return order[(i+1)%len(order)]
		}
	}
	return order[0]
}
func nextDuration(current int, options []int) int {
	if len(options) == 0 {
		return current
	}
	for i, value := range options {
		if value == current {
			return options[(i+1)%len(options)]
		}
	}
	return options[0]
}

// Preserve the existing weather chart and daily forecast positioning. News
// has its own native window and never contributes to this document's height.
type forecastLayout struct {
	HourlyTop     int
	DailyTitle    int
	DailyTop      int
	WeatherHeight int
}

func standaloneWeatherLayout(height int) forecastLayout {
	if height < 735 {
		return forecastLayout{HourlyTop: 302, DailyTitle: 438, DailyTop: 466, WeatherHeight: 602}
	}
	return forecastLayout{HourlyTop: 354, DailyTitle: 540, DailyTop: 568, WeatherHeight: 721}
}

func weatherDocumentHeight(width, clientHeight int) int {
	minimum := standaloneWeatherLayout(clientHeight).WeatherHeight + 14
	if clientHeight > minimum {
		return clientHeight
	}
	return minimum
}

// If a user drags an intentionally compact widget tall again, show the full
// content rather than leaving a single compact line in a large black window.
func shouldExitCompactOnResize(compact bool, clientHeight int) bool {
	return compact && clientHeight >= 175
}

// WebView2 is sized entirely from its containing native widget's client rect.
// The top titlebar stays outside the web surface. This pure helper is tested
// on Linux as a contract, even when Windows COM hosting cannot be executed.
type webViewport struct{ Left, Top, Right, Bottom int }

const (
	webViewTop           = 59
	webViewMargin        = 6
	webViewMinimumHeight = 45
)

func webViewportBounds(width, height int) (webViewport, bool) {
	b := webViewport{Left: webViewMargin, Top: webViewTop, Right: width - webViewMargin, Bottom: height - webViewMargin}
	return b, b.Right-b.Left >= 45 && b.Bottom-b.Top >= webViewMinimumHeight
}

// A stale compact flag cannot blank a large manually resized window.
func compactVisualMode(compact bool, height int) bool { return compact && height < 175 }

func widgetAllowsEdgeDrop(id, side string, w, h int) bool {
	if id == "crypto" && (w < 422 || h < 562) {
		// Preserve the old small window behavior: no unintended edge icon
		// while positioning or resizing a compact dashboard near the sides.
		return side == "top" && w >= 390 && h >= 530
	}
	if id == "stocks" {
		// Keep the former top-only narrow edge behavior without treating
		// narrow layout as a different (chart-only) panel.
		detail := state.WidgetDetailSize[id]
		if w < detail[0] || h < detail[1] {
			return side == "top" && w >= detail[0]-32 && h >= detail[1]-32
		}
	}
	if id == "system" {
		if !systemPanelIsSmall(w, h) {
			return true
		}
		return side == "top" && w >= 405 && h >= 325
	}
	if !smallPanel(id, w, h) {
		return true
	}
	detail := state.WidgetDetailSize[id]
	return side == "top" && w >= detail[0]-32 && h >= detail[1]-32
}
