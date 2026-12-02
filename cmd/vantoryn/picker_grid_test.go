package main

import (
	"strings"
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestPickerGridToggleFooterAndLocalization(t *testing.T) {
	old := uiLanguage()
	defer uiSetLanguage(old)
	c := state.Defaults()
	ids := state.PickerOrder(c)
	for _, size := range []struct{ w, h, zoom int }{{660, 400, 75}, {800, 590, 100}, {900, 510, 100}, {1024, 590, 125}, {1350, 765, 150}, {660, 560, 150}} {
		g := pickerLayout(size.w, size.h, float64(size.zoom), len(ids))
		stop, r := g.shutdownRect(), g.gridToggleRect()
		scroll := pickerRect{g.OpacityX, g.OpacityY - pickerS(g, 8), g.OpacityW, pickerS(g, 18)}
		if r.W < 56 || r.Y != g.FooterY || r.X <= stop.X+stop.W || r.X+r.W > g.CenterX+g.CenterW || rectsIntersect(r, scroll) || rectsIntersect(r, g.opacityCaptionRect()) || rectsIntersect(stop, scroll) {
			t.Fatalf("footer overlaps size=%+v toggle=%+v exit=%+v slider=%+v", size, r, stop, scroll)
		}
		for _, labels := range [][3]string{{"zh-TW", "隱藏小工具", "顯示小工具"}, {"zh-CN", "隐藏小工具", "显示小工具"}, {"en", "Hide tools", "Show tools"}, {"ja", "ツールを隠す", "ツールを表示"}} {
			uiSetLanguage(labels[0])
			for i, hidden := range []bool{false, true} {
				g.GridHidden = hidden
				found, cards := false, 0
				for _, v := range pickerControls(c, g, 0, 0, false) {
					if v.key == "grid-toggle-0" {
						found = v.name == labels[i+1] && v.rect == r && !v.disabled
					}
					if strings.HasPrefix(v.key, "widget-") {
						cards++
					}
				}
				if !found || hidden && cards != 0 || !hidden && cards != len(ids) {
					t.Fatalf("native controls hidden=%v lang=%s cards=%d", hidden, labels[0], cards)
				}
			}
		}
	}
}
