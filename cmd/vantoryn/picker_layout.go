package main

import (
	"fmt"
	"math"
)

// The owner chose a single scrollable selector and preset-only zoom. The
// geometry is shared by drawing and hit testing; do not bring page navigation
// back into either path.
var pickerZoomPresets = [...]int{100, 125, 150, 200}

var pickerModes = [...]struct {
	Title, Detail string
	Widgets       []string
}{
	{"市場模式", "股票 · 加密幣 · 新聞", []string{"stocks", "crypto", "news"}},
	{"工作模式", "待辦 · 筆記 · 專注", []string{"todo", "note", "focus", "calendar", "clock"}},
	{"遊戲模式", "效能專家 · 效能工作台", []string{"gaming", "workbench"}},
	{"極簡模式", "時間 · 天氣 · 月曆", []string{"clock", "weather", "calendar"}},
}

func pickerS(g pickerGeometry, n int) int {
	return max(1, int(math.Round(float64(n)*g.Zoom)))
}

func nearestPickerZoom(value int) int {
	best, distance := pickerZoomPresets[0], math.MaxInt
	for _, candidate := range pickerZoomPresets {
		d := candidate - value
		if d < 0 {
			d = -d
		}
		if d < distance {
			best, distance = candidate, d
		}
	}
	return best
}

func easeOutCubic(fraction float64) float64 {
	if fraction < 0 {
		return 0
	}
	if fraction > 1 {
		return 1
	}
	x := 1 - fraction
	return 1 - x*x*x
}

// One coordinate model drives painting, mouse clicks, and small-screen reflow.
type pickerRect struct{ X, Y, W, H int }

// Focus targets use the same rectangles as painting and mouse hit testing.
// Area identifies the document that must scroll when Tab reaches a hidden row.
type pickerFocusTarget struct {
	Kind  string
	Index int
	Area  string
	Rect  pickerRect
}

func (r pickerRect) contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

type pickerGeometry struct {
	StartupEnabled                                                      bool
	Zoom                                                                float64
	GridHidden                                                          bool
	Theme                                                               string
	LeftX, LeftW                                                        int
	RightX, RightW                                                      int
	CenterX, CenterW                                                    int
	PanelTop, PanelBottom                                               int
	GridTop, GridBottom                                                 int
	Cols, CardW, CardH, Gap, Step                                       int
	ContentHeight, MaxScroll                                            int
	FooterY                                                             int
	LeftContentTop, LeftContentBottom, LeftContentHeight, LeftMaxScroll int
	PresetCols                                                          int
	ModeExpanded                                                        bool
	OpacityX, OpacityY, OpacityW                                        int
}

func (g pickerGeometry) footerActionRects() (selectAll, clearAll, shutdown, gridToggle pickerRect) {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	right := g.OpacityX - s(7)
	if g.OpacityY < g.FooterY {
		// The slider above the row should not reserve empty space beside it.
		right = g.CenterX + g.CenterW - s(7)
	}
	gap := max(3, s(7))
	available := max(0, right-g.CenterX-3*gap)
	short := min(s(70), available/5)
	remaining := available - 2*short
	toggle := min(s(112), remaining*4/9)
	exit := min(s(160), remaining-toggle)
	x, h := g.CenterX, s(35)
	selectAll = pickerRect{x, g.FooterY, short, h}
	x += short + gap
	clearAll = pickerRect{x, g.FooterY, short, h}
	x += short + gap
	shutdown = pickerRect{x, g.FooterY, exit, h}
	x += exit + gap
	gridToggle = pickerRect{x, g.FooterY, toggle, h}
	return
}

func (g pickerGeometry) footerRects() (shutdown, toggle pickerRect) {
	_, _, shutdown, toggle = g.footerActionRects()
	return
}

func (g pickerGeometry) selectRect() pickerRect {
	selectAll, _, _, _ := g.footerActionRects()
	return selectAll
}

func (g pickerGeometry) clearRect() pickerRect {
	_, clearAll, _, _ := g.footerActionRects()
	return clearAll
}

func pickerModeContent(g pickerGeometry, r pickerRect) (glyph, title, detail pickerRect) {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	if !g.ModeExpanded {
		glyph = pickerRect{r.X + s(5), r.Y + s(5), s(8), s(8)}
		left := glyph.X + glyph.W + s(4)
		if r.W < 68 {
			glyph = pickerRect{}
			left = r.X + s(6)
		}
		title = pickerRect{left, r.Y + s(2), max(1, r.X+r.W-s(7)-left), max(10, s(13))}
		detailY := title.Y + title.H
		pad := max(2, s(3))
		detail = pickerRect{r.X + pad, detailY, r.W - 2*pad, min(max(12, s(14)), r.Y+r.H-detailY)}
		return
	}
	glyph = pickerRect{r.X + s(8), r.Y + (r.H-s(12))/2, s(12), s(12)}
	left := glyph.X + glyph.W + s(6)
	right := r.X + r.W - s(9)
	height := s(13)
	title = pickerRect{left, r.Y + s(3), max(1, right-left), height}
	detail = pickerRect{left, r.Y + s(18), max(1, right-left), s(10)}
	return
}
func pickerModeTitle(index int, tileWidth int) string {
	if uiLanguage() == "ja" && tileWidth < 68 {
		return [...]string{"市場", "作業", "ゲーム", "最小構成"}[index]
	}
	return uiText(pickerModes[index].Title)
}

func pickerModeDetail(index int, tileWidth int) string {
	if index == 0 && tileWidth < 84 {
		return uiPick("看盤・新聞", "看盘・新闻", "Market news", "市況・報道")
	}
	return uiText(pickerModes[index].Detail)
}
func (g pickerGeometry) shutdownRect() pickerRect {
	_, _, shutdown, _ := g.footerActionRects()
	return shutdown
}

func (g pickerGeometry) gridToggleRect() pickerRect {
	_, _, _, toggle := g.footerActionRects()
	return toggle
}

func (g pickerGeometry) launchRect() pickerRect {
	inset := int(math.Round(10 * g.Zoom))
	return pickerRect{g.RightX + inset, g.FooterY, g.RightW - 2*inset, g.shutdownRect().H}
}

func pickerLayout(width, height int, wantedPercent float64, count int) pickerGeometry {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	// Presets describe the *target* scale. A manually resized picker or a
	// small Windows work area cannot physically contain a 1350x765 panel at
	// 150%. Use the scale which actually fits the client rectangle instead of
	// rendering 150%-size controls inside a 75%-size window (the overlapping
	// count/mode buttons and unreadable grid in the owner's screenshots).
	zoom := pickerFittedZoom(width, height, wantedPercent)
	s := func(n float64) int { return int(math.Round(n * zoom)) }
	g := pickerGeometry{Zoom: zoom}
	g.PanelTop = s(57)
	g.PanelBottom = height - s(10)
	g.LeftX = s(10)
	// At large zoom on a 1024x576 monitor, use compact side rails to preserve
	// four real content columns rather than overflow into a multi-page grid.
	g.LeftW = min(s(178), max(s(150), width/4))
	g.ModeExpanded = g.LeftW >= 210
	g.RightW = min(s(136), max(s(104), width/5))
	g.RightX = width - g.RightW - s(10)
	g.CenterX = g.LeftX + g.LeftW + s(12)
	g.CenterW = max(1, g.RightX-g.CenterX-s(12))
	g.GridTop = s(91)
	g.FooterY = g.PanelBottom - s(10) - s(35)
	g.GridBottom = g.FooterY - s(7)
	g.OpacityW = min(s(132), max(s(90), g.CenterW/3))
	g.OpacityX = g.CenterX + g.CenterW - g.OpacityW - s(12)
	g.OpacityY = g.FooterY + s(22)
	if g.CenterW < s(520) {
		// Move slider above footer buttons instead of letting it collide.
		g.OpacityY = g.FooterY - s(20)
		// Reserve the slider LABEL too: a 10px gap left it on top of the
		// last card row in the old layout.
		g.GridBottom = min(g.GridBottom, g.OpacityY-s(28))
	}
	g.Gap = max(4, s(6))
	// Always reserve a separate 11px scroll-gutter so no text is covered.
	gridW := max(1, g.CenterW-s(11))
	g.Cols = 4
	for g.Cols > 1 && (gridW-g.Gap*(g.Cols-1))/g.Cols < s(93) {
		g.Cols--
	}
	g.CardW = max(1, (gridW-g.Gap*(g.Cols-1))/g.Cols)
	// Fill the available height instead of leaving the empty half-panel seen
	// in Preview 16. For long catalogs the card keeps a readable minimum and
	// the one continuous list scrolls. Never clip a card's title or description.
	rows := (count + g.Cols - 1) / g.Cols
	if rows < 1 {
		rows = 1
	}
	usable := max(1, g.GridBottom-g.GridTop)
	fitH := (usable - (rows-1)*g.Gap) / rows
	g.CardH = max(s(76), min(s(104), fitH))
	g.Step = g.CardH + g.Gap
	g.PresetCols = 2
	g.LeftContentTop = g.PanelTop + s(8)
	g.LeftContentBottom = g.PanelBottom - s(8)
	g.LeftContentHeight = s(float64(375 + g.modeSectionOffset()))
	g.LeftMaxScroll = max(0, g.LeftContentHeight-(g.LeftContentBottom-g.LeftContentTop))
	g.ContentHeight = rows*g.CardH + (rows-1)*g.Gap
	g.MaxScroll = max(0, g.ContentHeight-max(1, g.GridBottom-g.GridTop))
	return g
}

func (g pickerGeometry) modeSectionOffset() int {
	if g.ModeExpanded {
		return 80
	}
	return 0
}

// The maximum usable scale is bounded by the actual client size. When the
// user enlarges the window the content grows with it; when the OS or the user
// constrains the window, controls reflow rather than overlap or disappear.
func pickerFittedZoom(width, height int, target float64) float64 {
	requested := math.Max(.75, math.Min(2.00, target/100))
	available := math.Min(float64(width)/900, float64(height)/510)
	return math.Max(.67, math.Min(requested, available))
}

// The selected preset remains visible in the left rail. When the available
// window forces a smaller render scale, show the actual scale as well.
func pickerScaleStatus(actual, target float64) string {
	if actual >= target/100-0.005 {
		return "小工具"
	}
	return fmt.Sprintf("小工具 · 顯示 %.0f%%", actual*100)
}

// Controls in the left rail use shared hit rectangles.
func (g pickerGeometry) modeRect(i, scroll int) pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	if g.ModeExpanded {
		return pickerRect{g.LeftX + s(10), g.leftY(72+i*39, scroll), g.LeftW - s(28), s(33)}
	}
	return g.railPair(i, g.leftY(72+(i/2)*39, scroll), s(33))
}
func (g pickerGeometry) presetRect(i, scroll int) pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	return g.railPair(i, g.leftY(172+g.modeSectionOffset()+(i/2)*34, scroll), s(29))
}
func (g pickerGeometry) startupRect(scroll int) pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	return pickerRect{g.LeftX + s(10), g.leftY(244+g.modeSectionOffset(), scroll), g.LeftW - s(28), s(28)}
}

func (g pickerGeometry) resetRect(scroll int) pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	return pickerRect{g.LeftX + s(10), g.leftY(330+g.modeSectionOffset(), scroll), g.LeftW - s(28), s(29)}
}
func (g pickerGeometry) focusTargets(cardCount, leftScroll, gridScroll int) []pickerFocusTarget {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	targets := make([]pickerFocusTarget, 0, cardCount+35)
	add := func(kind string, index int, area string, r pickerRect) {
		targets = append(targets, pickerFocusTarget{kind, index, area, r})
	}
	for i := range pickerModes {
		add("mode", i, "left", g.modeRect(i, leftScroll))
	}
	for i := range pickerZoomPresets {
		add("preset", i, "left", g.presetRect(i, leftScroll))
	}
	add("startup", 0, "left", g.startupRect(leftScroll))
	for i := range pickerColors {
		add("palette", i, "left", g.studioSwatchRect(i, leftScroll))
	}
	add("reset", 0, "left", g.resetRect(leftScroll))
	if !g.GridHidden {
		for i := 0; i < cardCount; i++ {
			x, y, w, h := g.at(i, gridScroll)
			add("card", i, "grid", pickerRect{x, y, w, h})
		}
	}
	width := g.RightX + g.RightW + s(10)
	add("language", 0, "", pickerRect{width - s(198), s(17), s(128), s(34)})
	add("close", 0, "", pickerRect{width - s(57), s(17), s(39), s(34)})
	add("mimi", 0, "", g.mimiCardRect())
	add("locale", 0, "", g.languageButtonRect())
	add("guide", 0, "", g.guideButtonRect())
	add("font-size", 0, "", g.fontSizeButtonRect())
	if photo := studioPhotoButton(g.studioPhotoRect()); photo.W > 0 {
		add("background-preview", 0, "", photo)
	}
	add("select", 0, "", g.selectRect())
	add("clear", 0, "", g.clearRect())
	add("shutdown", 0, "", g.shutdownRect())
	add("grid-toggle", 0, "", g.gridToggleRect())
	add("percent", 0, "", g.opacityValueRect())
	add("opacity", 0, "", pickerRect{g.OpacityX, g.OpacityY - s(8), g.OpacityW, s(18)})
	add("launch", 0, "", g.launchRect())
	return targets
}
func (g pickerGeometry) at(index, offset int) (int, int, int, int) {
	return g.CenterX + (index%g.Cols)*(g.CardW+g.Gap), g.GridTop + (index/g.Cols)*g.Step - offset, g.CardW, g.CardH
}

func (g pickerGeometry) indexAt(x, y, offset, count int) int {
	if g.GridHidden || x < g.CenterX || x >= g.CenterX+g.CenterW || y < g.GridTop || y >= g.GridBottom || g.Cols < 1 {
		return -1
	}
	col := (x - g.CenterX) / (g.CardW + g.Gap)
	if col < 0 || col >= g.Cols || (x-g.CenterX)%(g.CardW+g.Gap) >= g.CardW {
		return -1
	}
	docY := y - g.GridTop + offset
	if docY < 0 {
		return -1
	}
	row := docY / g.Step
	if docY%g.Step >= g.CardH {
		return -1
	}
	idx := row*g.Cols + col
	if idx < 0 || idx >= count {
		return -1
	}
	return idx
}

func (g pickerGeometry) scroll(current, delta int) int {
	return min(max(current+delta, 0), g.MaxScroll)
}

// In-panel settings are always one continuous vertical document, not pages.
func (g pickerGeometry) leftY(relative, offset int) int {
	return g.LeftContentTop + int(math.Round(float64(relative)*g.Zoom)) - offset
}
func (g pickerGeometry) clampLeftScroll(value int) int {
	return min(max(value, 0), g.LeftMaxScroll)
}

// Right-hand background thumbnail: one geometry for paint and click.
func (g pickerGeometry) opacityCaptionRect() pickerRect {
	scaled := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	return pickerRect{g.OpacityX, g.OpacityY - scaled(21), g.OpacityW, scaled(18)}
}

func (g pickerGeometry) opacityValueRect() pickerRect {
	r := g.opacityCaptionRect()
	gap := int(math.Round(13 * g.Zoom))
	width := int(math.Round(34 * g.Zoom))
	return pickerRect{r.X + r.W - gap - width, r.Y, width, r.H}
}

func (g pickerGeometry) previewRect() pickerRect {
	s := func(n int) int { return int(math.Round(float64(n) * g.Zoom)) }
	y := g.PanelTop + s(115)
	h := min(s(247), max(s(75), g.PanelBottom-y-s(65)))
	return pickerRect{X: g.RightX + s(11), Y: y, W: g.RightW - s(22), H: h}
}

func (g pickerGeometry) backgroundModeRect(index int) pickerRect {
	s := func(n int) int { return int(math.Round(float64(n) * g.Zoom)) }
	return pickerRect{g.RightX + s(11), g.PanelTop + s(39+index*35), g.RightW - s(22), s(29)}
}

func (g pickerGeometry) studioSwatchRect(i, scroll int) pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	row := pickerRect{g.LeftX + s(16), g.leftY(312+g.modeSectionOffset(), scroll) - s(8), g.LeftW - s(40), s(16)}
	step := max(3, row.W/(len(pickerColors)-1))
	w := min(step, s(15))
	return pickerRect{row.X + i*step - w/2, row.Y, w, row.H}
}
func (g pickerGeometry) studioPhotoRect() pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	end := g.languageButtonRect().Y - s(7)
	available := end - (g.PanelTop + s(40))
	if available < s(248) {
		return pickerRect{}
	}
	h := min(s(105), available-s(171))
	return pickerRect{g.RightX + s(10), end - h, g.RightW - s(20), h}
}
func (g pickerGeometry) mimiCardRect() pickerRect {
	s := func(v int) int { return int(math.Round(float64(v) * g.Zoom)) }
	y := g.PanelTop + s(40)
	end := g.languageButtonRect().Y - s(6)
	if r := g.studioPhotoRect(); r.W > 0 {
		end = r.Y - s(7)
	}
	return pickerRect{g.RightX + s(10), y, g.RightW - s(20), max(30, end-y)}
}

// The label and mascot belong to one hit target, not two different buttons.
func mimiCardTogglePill(r pickerRect) pickerRect {
	bubbleH := min(42, max(22, r.H/4))
	return pickerRect{r.X + 5, r.Y + r.H - bubbleH - 8, r.W - 10, bubbleH}
}

func (g pickerGeometry) languageButtonRect() pickerRect {
	s := func(v int) int { return pickerS(g, v) }
	font := g.fontSizeButtonRect()
	return pickerRect{font.X, font.Y - font.H - s(5), (g.RightW - s(25)) * 3 / 5, font.H}
}

func (g pickerGeometry) fontSizeButtonRect() pickerRect {
	s := func(v int) int { return pickerS(g, v) }
	return pickerRect{g.RightX + s(10), g.FooterY - s(63), g.RightW - 2*s(10), max(21, s(25))}
}

func (g pickerGeometry) guideButtonRect() pickerRect {
	r := g.languageButtonRect()
	gap := pickerS(g, 5)
	x := r.X + r.W + gap
	return pickerRect{x, r.Y, g.RightX + g.RightW - pickerS(g, 10) - x, r.H}
}

func pickerLocaleLabel() string { return uiPick("語言", "语言", "Language", "言語") }
func guideButtonLabel() string  { return uiPick("導覽", "导览", "Tour", "案内") }
