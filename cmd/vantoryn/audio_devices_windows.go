//go:build windows

package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type audioDevice struct {
	ID, Name string
	Default  bool
}
type audioPropertyKey struct {
	GUID audioGUID
	PID  uint32
}
type audioVariant struct {
	Type  uint16
	_     [6]byte
	Value uintptr
	_     [8]byte
}

var (
	audioCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
	audioPropVariantClear = ole32.NewProc("PropVariantClear")
	deviceFriendlyName    = audioPropertyKey{GUID: audioGUID{0xA45C254E, 0xDF1C, 0x4EFD, [8]byte{0x80, 0x20, 0x67, 0xD1, 0x46, 0xA8, 0x50, 0xE0}}, PID: 14}
	// IPolicyConfig is a Windows internal interface. Failure falls back to the
	// supported Sound control panel; never claim that a switch succeeded then.
	clsidPolicyConfig = audioGUID{0x870AF99C, 0x171D, 0x4F9E, [8]byte{0xAF, 0x0D, 0xE6, 0x3D, 0xF4, 0x0C, 0x2B, 0xC9}}
	iidPolicyConfig   = audioGUID{0xF8679F50, 0x850A, 0x41CF, [8]byte{0x9C, 0x72, 0x43, 0x0F, 0x29, 0x02, 0x90, 0xC8}}
)

func audioDeviceID(device uintptr) string {
	var pointer uintptr
	if device == 0 || webFailed(comWebCall(device, 5, uintptr(unsafe.Pointer(&pointer)))) || pointer == 0 {
		return ""
	}
	defer audioCoTaskMemFree.Call(pointer)
	return audioUTF16(pointer)
}

func audioDeviceName(device uintptr) string {
	var props uintptr
	if webFailed(comWebCall(device, 4, 0, uintptr(unsafe.Pointer(&props)))) || props == 0 {
		return ""
	}
	defer comWebCall(props, 2)
	var value audioVariant
	if webFailed(comWebCall(props, 5, uintptr(unsafe.Pointer(&deviceFriendlyName)), uintptr(unsafe.Pointer(&value)))) {
		return ""
	}
	defer audioPropVariantClear.Call(uintptr(unsafe.Pointer(&value)))
	if value.Type != 31 || value.Value == 0 {
		return ""
	} // VT_LPWSTR
	return audioUTF16(value.Value)
}

func audioUTF16(pointer uintptr) string {
	if pointer == 0 {
		return ""
	}
	buf := unsafe.Slice((*uint16)(unsafe.Pointer(pointer)), 32768)
	for i, v := range buf {
		if v == 0 {
			return syscall.UTF16ToString(buf[:i])
		}
	}
	return ""
}

func enumerateAudioDevices(input bool) []audioDevice {
	var enumerator uintptr
	if webFailed(audioCreateMMEnumerator(&enumerator)) || enumerator == 0 {
		return nil
	}
	defer comWebCall(enumerator, 2)
	flow := uintptr(0) // eRender
	if input {
		flow = 1
	} // eCapture
	var defaultDevice uintptr
	defaultID := ""
	if !webFailed(comWebCall(enumerator, 4, flow, 1, uintptr(unsafe.Pointer(&defaultDevice)))) && defaultDevice != 0 {
		defaultID = audioDeviceID(defaultDevice)
		comWebCall(defaultDevice, 2)
	}
	var collection uintptr
	if webFailed(comWebCall(enumerator, 3, flow, 1, uintptr(unsafe.Pointer(&collection)))) || collection == 0 {
		return nil
	} // DEVICE_STATE_ACTIVE
	defer comWebCall(collection, 2)
	var count uint32
	if webFailed(comWebCall(collection, 3, uintptr(unsafe.Pointer(&count)))) {
		return nil
	}
	result := make([]audioDevice, 0, min(int(count), 32))
	for i := uint32(0); i < count && i < 32; i++ {
		var device uintptr
		if webFailed(comWebCall(collection, 4, uintptr(i), uintptr(unsafe.Pointer(&device)))) || device == 0 {
			continue
		}
		id, name := audioDeviceID(device), audioDeviceName(device)
		comWebCall(device, 2)
		if id == "" {
			continue
		}
		if name == "" {
			name = fmt.Sprintf("音訊裝置 %d", i+1)
		}
		result = append(result, audioDevice{ID: id, Name: name, Default: strings.EqualFold(id, defaultID)})
	}
	return result
}

func audioCreateMMEnumerator(out *uintptr) uintptr {
	hr, _, _ := audioCoCreate.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 23, uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(out)))
	return hr
}

func switchAudioDefault(id string) bool {
	var policy uintptr
	hr, _, _ := audioCoCreate.Call(uintptr(unsafe.Pointer(&clsidPolicyConfig)), 0, 23, uintptr(unsafe.Pointer(&iidPolicyConfig)), uintptr(unsafe.Pointer(&policy)))
	if webFailed(hr) || policy == 0 {
		return false
	}
	defer comWebCall(policy, 2)
	wide := str(id)
	for role := uintptr(0); role < 3; role++ {
		if webFailed(comWebCall(policy, 13, uintptr(unsafe.Pointer(wide)), role)) {
			return false
		}
	}
	return true
}

func (a *Application) showAudioDeviceMenu(hwnd uintptr, input bool) {
	devices := enumerateAudioDevices(input)
	if len(devices) == 0 {
		message(hwnd, "音訊裝置", "Windows 沒有回報可用的音訊裝置。")
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	for i, d := range devices {
		name := d.Name
		if d.Default {
			name = "✓ " + name
		}
		pAppendMenu.Call(menu, MF_STRING, uintptr(4100+i), uintptr(unsafe.Pointer(str(uiText(name)))))
	}
	pAppendMenu.Call(menu, MF_STRING, uintptr(4199), uintptr(unsafe.Pointer(str(uiText("Windows 聲音設定…")))))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	sel, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if sel == 4199 {
		openWindowsAudioSettings(input)
		return
	}
	if sel < 4100 || sel >= uintptr(4100+len(devices)) {
		return
	}
	choice := devices[sel-4100]
	if choice.Default {
		return
	}
	if !switchAudioDefault(choice.ID) {
		message(hwnd, "音訊裝置", "此 Windows 版本未允許程式切換預設裝置，已開啟系統聲音設定。")
		openWindowsAudioSettings(input)
		return
	}
	a.closeAudioVolume()
	a.refreshAudioVolume()
	a.refreshGamingAudioNames(true)
	invalidate(hwnd)
}

func currentAudioEndpointName(input bool) string {
	var en, dev uintptr
	if webFailed(audioCreateMMEnumerator(&en)) || en == 0 {
		return ""
	}
	defer comWebCall(en, 2)
	flow := uintptr(0)
	if input {
		flow = 1
	}
	if webFailed(comWebCall(en, 4, flow, 1, uintptr(unsafe.Pointer(&dev)))) || dev == 0 {
		return ""
	}
	defer comWebCall(dev, 2)
	return audioDeviceName(dev)
}
func (a *Application) refreshGamingAudioNames(force bool) {
	if !force && time.Since(a.gameAudioNamesAt) < 4*time.Second {
		return
	}
	a.gameAudioNamesAt = time.Now()
	a.gameAudioOutputName = currentAudioEndpointName(false)
	a.gameAudioInputName = currentAudioEndpointName(true)
}
