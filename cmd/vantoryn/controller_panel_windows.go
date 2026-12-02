//go:build windows

package main

import (
	"fmt"
	"math"
	"math/bits"
)

func controllerDiagnostic(s controllerInfo) string {
	if !s.Connected {
		return "未連接：請先確認 USB / 藍牙配對與 Windows 遊戲控制器設定"
	}
	if s.RightAxisSource == "" {
		return "右搖桿缺少雙軸：開啟裝置詳情，切換 Z/R 或 U/V，再執行 Windows 校正"
	}
	return fmt.Sprintf("已連接 · %d 鍵按下 · R %s · %s", bits.OnesCount32(s.RawButtons), s.RightAxisSource, batteryLabel(s))
}

func batteryLabel(s controllerInfo) string {
	if s.Source != "XInput" {
		return "無電量資料"
	}
	if s.BatteryType == 1 {
		return "有線供電"
	}
	if s.BatteryType == 0 {
		return "電量：未提供"
	}
	levels := []string{"空", "低", "中", "滿"}
	if int(s.BatteryLevel) < len(levels) {
		return "電量：" + levels[s.BatteryLevel]
	}
	return "電量：未知"
}

func (a *Application) drawController(p *Canvas) {
	w, h := p.W, p.H
	a.sysMu.Lock()
	s := a.sys.Controller
	a.sysMu.Unlock()
	if !s.Connected {
		p.rounded(17, 71, w-34, h-88, 11, card)
		p.text("尚未偵測到手把", 26, 100, w-52, 37, 18, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		p.text("支援 XInput 與 Windows 搖桿", 26, 145, w-52, 25, 12, muted, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		p.text("連接 USB 或藍牙後自動掃描 · 間隔 250 ms", 28, 178, w-56, 42, 11, subtle, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
		button(p, 28, h-59, w-56, 36, "立即重新掃描", false)
		return
	}
	p.rounded(17, 67, w-34, 47, 9, card)
	p.text(s.Name, 27, 69, w-145, 22, 14, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.text(fmt.Sprintf("%s · 插槽 %d", s.Source, s.Index+1), 27, 89, w-145, 18, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
	button(p, w-117, 75, 90, 29, ternary(a.controllerDetails, "即時畫面", "裝置詳情"), false)
	if a.controllerDetails {
		a.drawControllerDetails(p, s)
		return
	}
	contentTop, contentBottom := 119, h-100
	if contentBottom < contentTop+85 {
		contentBottom = contentTop + 85
	}
	p.rounded(17, contentTop, w-34, contentBottom-contentTop, 10, cardAlt)
	radius := min(26, max(17, (contentBottom-contentTop-47)/2))
	cy := contentTop + radius + 10
	centers := [2]int{w / 4, w * 51 / 100}
	for i := 0; i < 2; i++ {
		cx := centers[i]
		p.circle(cx, cy, radius+2, border)
		p.circle(cx, cy, radius, card)
		p.line(cx-radius+5, cy, cx+radius-5, cy, subtle, 1)
		p.line(cx, cy-radius+5, cx, cy+radius-5, subtle, 1)
		x := a.controllerStickDisplay[i*2] / 32768
		y := a.controllerStickDisplay[i*2+1] / 32768
		p.circle(cx+int(x*float64(radius-7)), cy-int(y*float64(radius-7)), 6, teal)
		label := "L"
		if i == 1 {
			label = "R"
		}
		value := fmt.Sprintf("%s  %+d%% / %+d%%", label, int(math.Round(x*100)), int(math.Round(y*100)))
		if i == 1 && s.RightAxisSource == "" {
			value = "R · 裝置未提供雙軸"
		}
		p.text(value, cx-67, cy+radius+4, 134, 17, 10, ink, false, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	// D-pad feedback is drawn independently from the analogue stick values.
	dpadX := w * 64 / 100
	dirs := []struct {
		dx, dy int
		bit    uint32
		label  string
	}{{0, -12, 0x0001, "↑"}, {0, 12, 0x0002, "↓"}, {-12, 0, 0x0004, "←"}, {12, 0, 0x0008, "→"}}
	for _, d := range dirs {
		active := s.Source == "XInput" && s.RawButtons&d.bit != 0
		if s.Source != "XInput" && s.POV != 0xffff && s.POV < 36000 {
			angle := int(s.POV)
			if d.bit == 0x0001 {
				active = angle >= 31500 || angle <= 4500
			}
			if d.bit == 0x0002 {
				active = angle >= 13500 && angle <= 22500
			}
			if d.bit == 0x0004 {
				active = angle >= 22500 && angle <= 31500
			}
			if d.bit == 0x0008 {
				active = angle >= 4500 && angle <= 13500
			}
		}
		px, py := dpadX+d.dx, cy+d.dy
		p.rounded(px-6, py-6, 12, 12, 3, ternaryColor(active, good, purpleLow))
		p.text(d.label, px-6, py-7, 12, 14, 9, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	padX, padY := w*79/100, cy
	buttons := []struct {
		label  string
		bit    uint32
		dx, dy int
	}{{"Y", 0x8000, 0, -17}, {"X", 0x4000, -17, 0}, {"B", 0x2000, 17, 0}, {"A", 0x1000, 0, 17}}
	if s.Source != "XInput" {
		for i := range buttons {
			buttons[i].label = fmt.Sprint(i + 1)
			buttons[i].bit = 1 << i
		}
	}
	for _, v := range buttons {
		cx, cy := padX+v.dx, padY+v.dy
		pressed := s.RawButtons&v.bit != 0
		p.circle(cx, cy, 10, ternaryColor(pressed, good, purpleLow))
		p.text(v.label, cx-8, cy-9, 16, 18, 10, ink, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
	}
	if h > 350 {
		p.text("按鍵："+activeControllerButtons(s.Source, s.RawButtons), 27, contentBottom-25, w-54, 19, 10, muted, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	p.rounded(17, h-98, w-34, 83, 9, card)
	triggerY := h - 91
	if s.Source == "XInput" {
		p.text("LT", 25, triggerY, 21, 18, 10, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		bar(p, 49, triggerY+7, (w-112)/2, 6, float64(s.LeftTrigger)/255, teal)
		p.text("RT", w/2+5, triggerY, 23, 18, 10, ink, true, DT_LEFT|DT_VCENTER|DT_SINGLELINE)
		bar(p, w/2+33, triggerY+7, (w-112)/2, 6, float64(s.RightTrigger)/255, purple)
	} else {
		p.text(fmt.Sprintf("原始軸  Z %d · R %d · U %d · V %d", s.RawAxes[2], s.RawAxes[3], s.RawAxes[4], s.RawAxes[5]), 26, triggerY, w-52, 20, 10, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	status := "按鍵：" + activeControllerButtons(s.Source, s.RawButtons)
	if s.Source != "XInput" {
		pov := "未按"
		if s.POV != 0xffff {
			pov = fmt.Sprint(s.POV)
		}
		status = fmt.Sprintf("POV %s · 按鍵 %s", pov, activeControllerButtons(s.Source, s.RawButtons))
	}
	diagnosis := controllerDiagnostic(s)
	if check := a.controllerCheck; check.active {
		label := func(done bool) string {
			if done {
				return "已收到"
			}
			return "待操作"
		}
		right := label(check.right)
		if s.RightAxisSource == "" {
			right = "無雙軸"
		}
		diagnosis = fmt.Sprintf("L %s   R %s   按鍵 %s", label(check.left), right, label(check.button))
		status = "依序推動左右搖桿並按鍵。R 無反應可至裝置詳情切換軸。"

	}
	p.text(status, 20, h-70, w-40, 22, 11, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	p.text(diagnosis, 20, h-47, w-125, 20, 10, ink, false, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	button(p, w-102, h-52, 85, 29, ternary(a.controllerCheck.active, "重新檢測", "檢測輸入"), false)
}

func (a *Application) drawControllerDetails(p *Canvas, s controllerInfo) {
	w, h := p.W, p.H
	p.rounded(17, 121, w-34, h-178, 9, cardAlt)
	rows := []string{
		fmt.Sprintf("來源：%s    裝置編號：%d", s.Source, s.Index+1),
		batteryLabel(s),
		fmt.Sprintf("左搖桿：X %+d  Y %+d", s.LX, s.LY),
		fmt.Sprintf("右搖桿：X %+d  Y %+d · %s", s.RX, s.RY, ternary(s.RightAxisSource == "", "未偵測到雙軸", s.RightAxisSource)),
		fmt.Sprintf("LT %d%%  ·  RT %d%%", int(math.Round(float64(s.LeftTrigger)*100/255)), int(math.Round(float64(s.RightTrigger)*100/255))),
		"按鍵：" + activeControllerButtons(s.Source, s.RawButtons),
	}
	if s.Source != "XInput" {
		rows = append(rows[:4], rows[5:]...)
		pov := "未按"
		if s.POV != 0xffff {
			pov = fmt.Sprint(s.POV)
		}
		rows = append(rows, fmt.Sprintf("原始軸 Z %d  R %d  U %d  V %d", s.RawAxes[2], s.RawAxes[3], s.RawAxes[4], s.RawAxes[5]), "POV 方向："+pov)
	}
	rowH := max(20, min(29, (h-192)/max(1, len(rows))))
	for i, line := range rows {
		y := 130 + i*rowH
		if y+rowH > h-52 {
			break
		}
		p.text(line, 27, y, w-54, rowH-2, 11, ternaryColor(i == 0, ink, muted), i == 0, DT_LEFT|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS)
	}
	if s.Source == "XInput" {
		button(p, 28, h-52, w-56, 31, "重新掃描裝置", false)
	} else {
		mode := a.store.Snapshot().ControllerAxisMode
		label := map[string]string{"auto": "自動", "zr": "Z/R", "uv": "U/V"}[mode]
		button(p, 28, h-52, (w-62)/2, 31, "R 軸："+label+" ▾", false)
		button(p, 31+(w-62)/2, h-52, (w-62)/2, 31, "重新掃描", false)
	}
}
