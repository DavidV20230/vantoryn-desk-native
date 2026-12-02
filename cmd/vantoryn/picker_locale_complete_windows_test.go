//go:build windows

package main

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestPickerCompleteLocalePaintAcrossPresets(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	old, oldLang, oldTheme := app, uiLanguage(), studioStyle
	defer func() { app = old; uiSetLanguage(oldLang); installStudioPalette(oldTheme) }()
	for _, lang := range []string{"zh-TW", "zh-CN", "en", "ja"} {
		uiSetLanguage(lang)
		for _, pct := range pickerZoomPresets {
			for _, sz := range [][2]int{{660, 400}, {900 * pct / 100, 510 * pct / 100}} {
				cfg := state.Defaults()
				cfg.QuickPresetScale = pct
				cfg.UIFontPercent = int(interfaceFontPercent.Load())
				cfg.StudioStill = true
				cfg.ComicTheme = "prism"
				installStudioPalette(cfg.ComicTheme)
				a := &Application{store: &state.Store{Config: cfg}, handles: map[string]uintptr{}}
				app = a
				t.Run(fmt.Sprintf("%s-%d-%dx%d", lang, pct, sz[0], sz[1]), func(t *testing.T) {
					f, pix := openFrameAtlas(0, sz[0], sz[1])
					if pix == nil {
						t.Fatal("native GDI bitmap unavailable")
					}
					defer f.clear()
					p := &Canvas{HDC: f.dc, W: sz[0], H: sz[1]}
					g := a.pickerUI(p.W, p.H)
					clear(pickerCardLabels)
					a.paintPicker(p)
					count := countSelected(cfg)
					required := []string{
						uiPick("主題與背景", "主题与背景", "Themes", "テーマと背景"),
						uiText("已選擇"), uiText("個小工具"), uiText("面板大小"), "□ " + loginStartupLabel(),
						uiPick("捲軸滑條顏色", "滚动条颜色", "Scrollbar color", "スクロールバーの色"),
						uiText("恢復原始外觀與佈局"),
						uiText("全選"), uiText("清除"), uiText("關閉全部並結束"), pickerGridToggleLabel(false),
						uiText("圖片透明度"), pickerLocaleLabel(), guideButtonLabel(), interfaceFontLabel(cfg.UIFontPercent),
						fmt.Sprintf(uiPick("開啟已選 %d 個", "打开已选 %d 个", "Open %d", "%d 件を開く"), count),
						uiPick("咪咪桌面貓", "咪咪桌面猫", "Mimi the Cat", "ミミ"), mimiDesktopToggleLabel(false),
						uiText(pickerScaleStatus(g.Zoom, float64(pct))),
						fmt.Sprintf(uiText("%d 個已選 · %d 個已開"), count, 0),
					}
					for i := range pickerModes {
						required = append(required, pickerModeTitle(i, g.modeRect(i, 0).W))
						if g.ModeExpanded || i == 0 {
							required = append(required, pickerModeDetail(i, g.modeRect(i, 0).W))
						}
					}
					for _, v := range pickerZoomPresets {
						required = append(required, fmt.Sprintf("%d%%", v))
					}
					for _, label := range required {
						ok := false
						var attempts []pickerCardLabelKey
						for k, v := range pickerCardLabels {
							if k.text == label {
								attempts = append(attempts, k)
								if v.size > 0 {
									ok = true
								}
							}
						}
						if !ok {
							t.Errorf("missing complete visual label %q; attempts %+v", label, attempts)
						}
					}
					footer := []pickerRect{g.selectRect(), g.clearRect(), g.shutdownRect(), g.gridToggleRect(), g.launchRect(), g.opacityCaptionRect(), {g.OpacityX, g.OpacityY, g.OpacityW, pickerS(g, 5)}}
					for i, r := range footer {
						if r.X < 0 || r.Y < 0 || r.X+r.W > p.W || r.Y+r.H > p.H || r.W < 1 || r.H < 1 {
							t.Errorf("footer bounds %+v", r)
						}
						for _, other := range footer[:i] {
							if rectsIntersect(r, other) {
								t.Errorf("footer overlap %+v / %+v", r, other)
							}
						}
					}
				})
			}
		}
	}
}
