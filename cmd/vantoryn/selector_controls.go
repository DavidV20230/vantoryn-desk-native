package main

import (
	"fmt"
	"strings"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type selectorRole uint8

const (
	selectorButton selectorRole = iota
	selectorCheck
	selectorSlider
	selectorText
	selectorPercent
)

type selectorControl struct {
	key, name         string
	role              selectorRole
	rect              pickerRect
	focus             int
	checked, disabled bool
	value             int
}

var pickerColors = [...]struct{ hex, name string }{
	{"#8B5CF6", "紫色"}, {"#36B2E5", "藍色"}, {"#2ACCDA", "青色"}, {"#5ADB94", "綠色"},
	{"#A3E14A", "黃綠色"}, {"#FFC438", "黃色"}, {"#FF8B41", "橙色"}, {"#EF6D95", "粉紅色"},
	{"#C17BF1", "淡紫色"}, {"#E7E5F8", "灰白色"},
}

func clipSelectorRow(r pickerRect, top, bottom int) pickerRect {
	end := min(r.Y+r.H, bottom)
	r.Y = max(r.Y, top)
	r.H = max(0, end-r.Y)
	return r
}

func mimiDesktopToggleLabel(onDesktop bool) string {
	if onDesktop {
		return uiPick("收起桌面咪咪", "收起桌面咪咪", "Hide desktop Mimi", "デスクのミミをしまう")
	}
	return uiPick("點我到桌面", "点我到桌面", "Show desktop Mimi", "デスクにミミを呼ぶ")
}

func loginStartupLabel() string {
	return uiPick("開機啟動", "开机启动", "Start at sign-in", "ログイン時に起動")
}

func pickerGridToggleLabel(hidden bool) string {
	if hidden {
		return uiPick("顯示小工具", "显示小工具", "Show tools", "ツールを表示")
	}
	return uiPick("隱藏小工具", "隐藏小工具", "Hide tools", "ツールを隠す")
}

func pickerControls(c state.Config, g pickerGeometry, leftScroll, gridScroll int, mimiOnDesktop bool) []selectorControl {
	ids := state.PickerOrder(c)
	targets := g.focusTargets(len(ids), leftScroll, gridScroll)
	controls := make([]selectorControl, 0, len(targets))
	count := 0
	for _, id := range ids {
		if state.PickerWidgetSelected(c, id) {
			count++
		}
	}
	for i, t := range targets {
		v := selectorControl{key: fmt.Sprintf("%s-%d", t.Kind, t.Index), rect: t.Rect, focus: i}
		switch t.Area {
		case "left":
			v.rect = clipSelectorRow(v.rect, g.LeftContentTop, g.LeftContentBottom)
		case "grid":
			v.rect = clipSelectorRow(v.rect, g.GridTop, g.GridBottom)
		}
		switch t.Kind {
		case "mode":
			v.name = pickerModes[t.Index].Title
		case "preset":
			size := pickerZoomPresets[t.Index]
			v.name = fmt.Sprintf("面板大小 %d%%", size)
			v.role, v.checked = selectorCheck, c.QuickPresetScale == size
		case "startup":
			v.name = loginStartupLabel()
			v.role, v.checked = selectorCheck, g.StartupEnabled
		case "palette":
			color := pickerColors[t.Index]
			v.name = uiPick("捲軸滑條顏色: ", "滚动条颜色: ", "Scrollbar color: ", "スクロールバーの色: ") + uiText(color.name)
			v.role, v.checked = selectorCheck, strings.EqualFold(scrollbarSelection(c), color.hex)
		case "reset":
			v.name = "恢復原始外觀與佈局"
		case "card":
			id := ids[t.Index]
			v.key = "widget-" + id
			v.name = state.WidgetTitle(c, id)
			if id != "web_add" {
				v.role, v.checked = selectorCheck, state.PickerWidgetSelected(c, id)
				v.disabled = id == "dock"
			} else {
				v.name = "新增網站"
			}
		case "mimi":
			v.name = mimiDesktopToggleLabel(mimiOnDesktop)
			v.role, v.checked = selectorCheck, mimiOnDesktop
		case "background-preview":
			v.name = "背景預覽，開啟背景圖片選擇"
		case "mimi-theme":
			v.name = "咪咪的主題與背景選單"
		case "select":
			v.name = "全選"
		case "clear":
			v.name = "清除"
		case "shutdown":
			v.name = "關閉全部並結束"
		case "grid-toggle":
			v.name = pickerGridToggleLabel(g.GridHidden)
		case "language":
			v.name = "主題與背景"
		case "guide":
			v.name = guideButtonLabel()
		case "locale":
			v.name = "更換語言"
		case "font-size":
			v.name = interfaceFontLabel(c.UIFontPercent)
		case "close":
			v.name = "關閉選單"
		case "percent":
			v.name, v.role, v.value = "圖片透明度百分比", selectorPercent, (c.GlobalOpacity*100+127)/255
		case "opacity":
			v.name, v.role, v.value = "圖片透明度", selectorSlider, (c.GlobalOpacity*100+127)/255
		case "launch":
			v.name, v.disabled = fmt.Sprintf("開啟已選 %d 個", count), count == 0
		}
		if v.role == selectorSlider {
			caption := selectorControl{key: "opacity-caption", name: fmt.Sprintf("圖片透明度 %d%%", v.value), role: selectorText, focus: -1, rect: g.opacityCaptionRect()}
			caption.rect.W = g.opacityValueRect().X - caption.rect.X
			controls = append(controls, caption)
		}
		controls = append(controls, v)
	}
	return controls
}

var websiteIconOptions = [...]struct{ id, name string }{
	{"web", "地球"}, {"play", "播放"}, {"music", "音樂"}, {"book", "書本"}, {"work", "公事包"}, {"star", "星形"},
}

type addWebsiteRect struct{ x, y, w, h int }

func (r addWebsiteRect) formControls(selected string) []selectorControl {
	controls := make([]selectorControl, 0, len(websiteIconOptions)+2)
	for i, icon := range websiteIconOptions {
		controls = append(controls, selectorControl{key: "icon-" + icon.id, name: "網站圖案 " + icon.name, role: selectorCheck, checked: icon.id == selected, rect: pickerRect{r.x + 24 + i*47, r.y + 215, 39, 39}, focus: i})
	}
	for i, label := range []string{"取消", "建立"} {
		w := (r.w - 58) / 2
		controls = append(controls, selectorControl{key: "form-" + label, name: label, rect: pickerRect{r.x + 24 + i*(w+10), r.y + 259, w, 39}, focus: len(controls)})
	}
	return controls
}
