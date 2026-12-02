package main

import (
	"testing"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestSelectorAccessibleCardsAndRequiredDock(t *testing.T) {
	c := state.Defaults()
	site, err := c.AddWebsiteWithIcon("測試網站", "https://example.org", "star")
	if err != nil {
		t.Fatal(err)
	}
	for id, v := range c.Widgets {
		v.Visible = false
		c.Widgets[id] = v
	}
	ids := state.PickerOrder(c)
	for _, width := range []int{660, 900, 1350} {
		g := pickerLayout(width, 510, 100, len(ids))
		controls := pickerControls(c, g, 0, 0, false)
		byKey := map[string]selectorControl{}
		for _, v := range controls {
			if v.name == "" || byKey[v.key].key != "" {
				t.Fatalf("invalid control %+v", v)
			}
			byKey[v.key] = v
		}
		for _, id := range ids {
			v := byKey["widget-"+id]
			if id == "web_add" {
				if v.role != selectorButton {
					t.Fatal(v)
				}
				continue
			}
			if v.role != selectorCheck || v.checked != (id == "dock") || v.disabled != (id == "dock") || v.name != state.WidgetTitle(c, id) {
				t.Fatalf("%s %+v", id, v)
			}
		}
		if byKey["widget-"+site].name != "測試網站" || byKey["launch-0"].disabled {
			t.Fatal("website or required dock not exposed")
		}
		r := byKey["percent-0"].rect
		if r.X < g.OpacityX || r.X+r.W > g.OpacityX+g.OpacityW || r.Y+r.H > g.OpacityY {
			t.Fatal(r)
		}
	}
}

func TestMimiToggleIsOneStatefulLocalizedControl(t *testing.T) {
	old := uiLanguage()
	defer uiSetLanguage(old)
	c := state.Defaults()
	g := pickerLayout(660, 400, 75, len(state.PickerOrder(c)))
	for _, examples := range [][3]string{{"zh-TW", "點我到桌面", "收起桌面咪咪"}, {"zh-CN", "点我到桌面", "收起桌面咪咪"}, {"en", "Show desktop Mimi", "Hide desktop Mimi"}, {"ja", "デスクにミミを呼ぶ", "デスクのミミをしまう"}} {
		uiSetLanguage(examples[0])
		for i, on := range []bool{false, true} {
			var count int
			for _, control := range pickerControls(c, g, 0, 0, on) {
				if len(control.key) < 5 || control.key[:5] != "mimi-" {
					continue
				}
				count++
				if control.key != "mimi-0" || control.role != selectorCheck || control.checked != on || control.name != examples[i+1] || control.rect != g.mimiCardRect() {
					t.Fatalf("%q visible=%v: %+v", examples[0], on, control)
				}
			}
			if count != 1 {
				t.Fatalf("%q visible=%v had %d competing Mimi controls", examples[0], on, count)
			}
		}
	}
}
