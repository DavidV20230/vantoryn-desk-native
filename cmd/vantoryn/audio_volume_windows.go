//go:build windows

package main

import (
	"math"
	"time"
	"unsafe"
)

type audioGUID struct {
	Data1        uint32
	Data2, Data3 uint16
	Data4        [8]byte
}

var (
	audioCoCreate           = ole32.NewProc("CoCreateInstance")
	clsidMMDeviceEnumerator = audioGUID{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidMMDeviceEnumerator   = audioGUID{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidAudioEndpointVolume  = audioGUID{0x5CDF2C82, 0x841E, 0x4546, [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}
)

// The process runs on an initialized COM STA. All calls happen on its UI
// thread; the endpoint is re-opened periodically so a new default device is
// picked up after a Windows audio-device change.
func openDefaultAudioVolume() uintptr {
	var enumerator uintptr
	hr, _, _ := audioCoCreate.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 23, uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
	if webFailed(hr) || enumerator == 0 {
		return 0
	}
	defer comWebCall(enumerator, 2)
	var device uintptr
	// eRender=0, eMultimedia=1.
	if webFailed(comWebCall(enumerator, 4, 0, 1, uintptr(unsafe.Pointer(&device)))) || device == 0 {
		return 0
	}
	defer comWebCall(device, 2)
	var endpoint uintptr
	if webFailed(comWebCall(device, 3, uintptr(unsafe.Pointer(&iidAudioEndpointVolume)), 23, 0, uintptr(unsafe.Pointer(&endpoint)))) {
		return 0
	}
	return endpoint
}

func (a *Application) closeAudioVolume() {
	if a.audioVolumeEndpoint != 0 {
		comWebCall(a.audioVolumeEndpoint, 2)
		a.audioVolumeEndpoint = 0
	}
}

func (a *Application) refreshAudioVolume() {
	if a.handles["gaming"] == 0 {
		return
	}
	if a.audioVolumeEndpoint == 0 || time.Since(a.audioVolumeOpened) > 15*time.Second {
		a.closeAudioVolume()
		a.audioVolumeEndpoint = openDefaultAudioVolume()
		a.audioVolumeOpened = time.Now()
	}
	if a.audioVolumeEndpoint == 0 {
		a.audioVolumeAvailable = false
		return
	}
	var step, count uint32
	var scalar float32
	if webFailed(comWebCall(a.audioVolumeEndpoint, 16, uintptr(unsafe.Pointer(&step)), uintptr(unsafe.Pointer(&count)))) || webFailed(comWebCall(a.audioVolumeEndpoint, 9, uintptr(unsafe.Pointer(&scalar)))) || count < 2 {
		a.audioVolumeAvailable = false
		a.closeAudioVolume()
		return
	}
	a.audioVolumeAvailable = true
	a.audioVolumeStep, a.audioVolumeSteps = step, count
	a.audioVolumePercent = int(math.Round(float64(scalar) * 100))
}

func (a *Application) adjustAudioVolume(x int, r pickerRect) {
	if !a.audioVolumeAvailable || r.W < 20 {
		return
	}
	trackW := r.W - 91
	if trackW < 10 {
		return
	}
	target := uint32(math.Round(float64(clamp(x-r.X-80, 0, trackW)) / float64(trackW) * float64(a.audioVolumeSteps-1)))
	if target >= a.audioVolumeSteps {
		target = a.audioVolumeSteps - 1
	}
	step := a.audioVolumeStep
	for i := 0; i < 150 && step != target; i++ {
		method := 17
		if step > target {
			method = 18
		}
		if webFailed(comWebCall(a.audioVolumeEndpoint, method, 0)) {
			a.audioVolumeAvailable = false
			return
		}
		if method == 17 {
			step++
		} else {
			step--
		}
	}
	a.refreshAudioVolume()
	if hwnd := a.handles["gaming"]; hwnd != 0 {
		invalidate(hwnd)
	}
}
