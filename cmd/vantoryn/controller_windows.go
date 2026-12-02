//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

type xinputGamepad struct {
	Buttons                   uint16
	LeftTrigger, RightTrigger byte
	LX, LY, RX, RY            int16
}
type xinputState struct {
	Packet uint32
	Pad    xinputGamepad
}
type controllerInfo struct {
	Connected                 bool
	Index                     int
	Source, Name              string
	Packet                    uint32
	Buttons                   uint16
	LeftTrigger, RightTrigger byte
	LX, LY, RX, RY            int16
	RawButtons                uint32
	RawAxes                   [6]uint32
	POV                       uint32
	BatteryType, BatteryLevel byte
	RightAxisSource           string
}

type joyInfoEx struct {
	Size, Flags, X, Y, Z, R, U, V, Buttons, ButtonNumber, POV, Reserved1, Reserved2 uint32
}

type joyCapsW struct {
	Manufacturer, Product                                                  uint16
	Name                                                                   [32]uint16
	XMin, XMax, YMin, YMax, ZMin, ZMax, NumButtons, PeriodMin, PeriodMax   uint32
	RMin, RMax, UMin, UMax, VMin, VMax, Caps, MaxAxes, NumAxes, MaxButtons uint32
	RegistryKey                                                            [32]uint16
	OEM                                                                    [260]uint16
}

var xinputProcs = []*syscall.LazyProc{syscall.NewLazyDLL("xinput1_4.dll").NewProc("XInputGetState"), syscall.NewLazyDLL("xinput9_1_0.dll").NewProc("XInputGetState")}
var winMM = syscall.NewLazyDLL("winmm.dll")
var joyGetPosEx = winMM.NewProc("joyGetPosEx")
var joyGetDevCapsW = winMM.NewProc("joyGetDevCapsW")
var xinputBattery = syscall.NewLazyDLL("xinput1_4.dll").NewProc("XInputGetBatteryInformation")
var joyNameCache = map[int]string{}
var joyCapsCache = map[int]joyCapsW{}

type xinputBatteryInfo struct{ Type, Level byte }

func readController(axisMode string) controllerInfo {
	for _, proc := range xinputProcs {
		if err := proc.Find(); err != nil {
			continue
		}
		for i := 0; i < 4; i++ {
			var s xinputState
			ret, _, _ := proc.Call(uintptr(i), uintptr(unsafe.Pointer(&s)))
			if ret == 0 {
				info := controllerInfo{Connected: true, Index: i, Source: "XInput", Name: "Xbox / XInput 手把", Packet: s.Packet, Buttons: s.Pad.Buttons, RawButtons: uint32(s.Pad.Buttons), LeftTrigger: s.Pad.LeftTrigger, RightTrigger: s.Pad.RightTrigger, LX: s.Pad.LX, LY: s.Pad.LY, RX: s.Pad.RX, RY: s.Pad.RY, RightAxisSource: "XInput RX/RY"}
				if xinputBattery.Find() == nil {
					var battery xinputBatteryInfo
					if ok, _, _ := xinputBattery.Call(uintptr(i), 0, uintptr(unsafe.Pointer(&battery))); ok == 0 {
						info.BatteryType, info.BatteryLevel = battery.Type, battery.Level
					}
				}
				return info
			}
		}
	}
	// Legacy USB/Bluetooth controllers can expose the Windows joystick API
	// without an XInput slot. Poll it only after XInput so one Xbox pad is not
	// shown twice through its compatibility interface.
	if joyGetPosEx.Find() == nil {
		for i := 0; i < 16; i++ {
			data := joyInfoEx{Size: uint32(unsafe.Sizeof(joyInfoEx{})), Flags: 0xFF} // JOY_RETURNALL
			ret, _, _ := joyGetPosEx.Call(uintptr(i), uintptr(unsafe.Pointer(&data)))
			if ret != 0 {
				continue
			}
			name := joyNameCache[i]
			caps, cached := joyCapsCache[i]
			if !cached && joyGetDevCapsW.Find() == nil {
				if ok, _, _ := joyGetDevCapsW.Call(uintptr(i), uintptr(unsafe.Pointer(&caps)), unsafe.Sizeof(caps)); ok == 0 {
					joyCapsCache[i] = caps
					if read := syscall.UTF16ToString(caps.Name[:]); read != "" {
						name = read
					}
				}
			}
			if name == "" {
				name = "Windows 搖桿"
			}
			joyNameCache[i] = name
			rx, ry := int16(0), int16(0)
			axis := windowsRightStickAxesMode(caps.Caps, axisMode)
			switch axis {
			case "U/V":
				rx = normalizeJoyAxisRange(data.U, caps.UMin, caps.UMax, false)
				ry = normalizeJoyAxisRange(data.V, caps.VMin, caps.VMax, true)
			case "Z/R":
				rx = normalizeJoyAxisRange(data.Z, caps.ZMin, caps.ZMax, false)
				ry = normalizeJoyAxisRange(data.R, caps.RMin, caps.RMax, true)
			}
			return controllerInfo{Connected: true, Index: i, Source: "Windows 搖桿", Name: name,
				LX: normalizeJoyAxisRange(data.X, caps.XMin, caps.XMax, false), LY: normalizeJoyAxisRange(data.Y, caps.YMin, caps.YMax, true), RX: rx, RY: ry, RightAxisSource: axis,
				RawAxes: [6]uint32{data.X, data.Y, data.Z, data.R, data.U, data.V}, RawButtons: data.Buttons, POV: data.POV}
		}
	}
	return controllerInfo{}
}
