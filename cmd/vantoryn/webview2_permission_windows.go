//go:build windows

package main

import "unsafe"

// ICoreWebView2 and ICoreWebView2PermissionRequestedEventArgs ABI verified
// against WebView2.h from Microsoft.Web.WebView2 1.0.4314.35.
var webPermissionRequestedIID = webGUID{0x15e1c6a3, 0xc72a, 0x4df3, [8]byte{0x91, 0xd7, 0xd0, 0x97, 0xfb, 0xec, 0x6b, 0xfd}}

const (
	webAddPermissionRequested           = 23
	webRemovePermissionRequested        = 24
	webGetPermissionKind                = 4
	webSetPermissionState               = 7
	webPermissionMicrophone      uint32 = 1
	webPermissionCamera          uint32 = 2
	webPermissionGeolocation     uint32 = 3
	webPermissionDeny                   = 2
)

func (a *Application) installWebDevicePermissionGuard(id string, view *embeddedWebView) uintptr {
	handler := a.newWebHandler("permission", id)
	result := comWebCall(view.core, webAddPermissionRequested, uintptr(unsafe.Pointer(handler)), uintptr(unsafe.Pointer(&view.permissionToken)))
	view.permissionRegistered = !webFailed(result)
	return result
}

func (view *embeddedWebView) removeWebDevicePermissionGuard() {
	if view.permissionRegistered {
		comWebCall(view.core, webRemovePermissionRequested, uintptr(view.permissionToken))
		view.permissionRegistered = false
	}
}

func enforceWebDevicePermission(event uintptr) uintptr {
	if event == 0 {
		return 0x80004003 // E_POINTER
	}
	var kind uint32
	if hr := comWebCall(event, webGetPermissionKind, uintptr(unsafe.Pointer(&kind))); webFailed(hr) {
		return hr
	}
	switch kind {
	case webPermissionCamera, webPermissionMicrophone, webPermissionGeolocation:
		return comWebCall(event, webSetPermissionState, webPermissionDeny)
	}
	// Other requests keep WebView2's own permission policy. We don't
	// automatically grant anything, or affect the user's external browser.
	return 0
}
