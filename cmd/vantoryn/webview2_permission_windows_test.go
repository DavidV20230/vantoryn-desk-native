//go:build windows

package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

type fakeWebPermissionEvent struct {
	VTable    *[8]uintptr
	Kind      uint32
	State     uintptr
	ReadError uintptr
	SetCount  int
}

func TestWebViewSensitivePermissionGuard(t *testing.T) {
	vtbl := [8]uintptr{
		webGetPermissionKind: syscall.NewCallback(func(self, out uintptr) uintptr {
			e := (*fakeWebPermissionEvent)(unsafe.Pointer(self))
			*(*uint32)(unsafe.Pointer(out)) = e.Kind
			return e.ReadError
		}),
		webSetPermissionState: syscall.NewCallback(func(self, value uintptr) uintptr {
			e := (*fakeWebPermissionEvent)(unsafe.Pointer(self))
			e.State = value
			e.SetCount++
			return 0
		}),
	}
	for _, c := range []struct {
		name string
		kind uint32
		deny bool
	}{
		{"microphone", 1, true},
		{"camera", 2, true},
		{"geolocation", 3, true},
		{"notifications", 4, false},
		{"clipboard", 6, false},
		{"unknown", 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := &fakeWebPermissionEvent{VTable: &vtbl, Kind: c.kind}
			handler := &webCOMHandler{owner: &Application{}, kind: "permission", refs: 1}
			var out uintptr
			if hr := webQueryInterface(uintptr(unsafe.Pointer(handler)), uintptr(unsafe.Pointer(&webPermissionRequestedIID)), uintptr(unsafe.Pointer(&out))); webFailed(hr) || out != uintptr(unsafe.Pointer(handler)) {
				t.Fatalf("WebView2 handler must expose the PermissionRequested IID: %#x", hr)
			}
			hr := webInvoke(uintptr(unsafe.Pointer(handler)), 0, uintptr(unsafe.Pointer(e)))
			if webFailed(hr) || (e.SetCount == 1) != c.deny || c.deny && e.State != webPermissionDeny {
				t.Fatalf("kind %d: hr=%#x sets=%d state=%d", c.kind, hr, e.SetCount, e.State)
			}
			runtime.KeepAlive(handler)
			runtime.KeepAlive(e)
		})
	}
	e := &fakeWebPermissionEvent{VTable: &vtbl, Kind: webPermissionCamera, ReadError: 0x80004005}
	if hr := enforceWebDevicePermission(uintptr(unsafe.Pointer(e))); hr != e.ReadError || e.SetCount != 0 {
		t.Fatalf("could not read permission kind: hr=%#x sets=%d", hr, e.SetCount)
	}
	runtime.KeepAlive(e)
}

type fakePermissionCore struct {
	VTable               *[25]uintptr
	Handler, RemoveToken uintptr
	RegisterError        uintptr
}

func TestWebViewPermissionGuardRegistersAndRemovesToken(t *testing.T) {
	const token = 1025
	vtbl := [25]uintptr{
		webAddPermissionRequested: syscall.NewCallback(func(self, handler, out uintptr) uintptr {
			core := (*fakePermissionCore)(unsafe.Pointer(self))
			core.Handler = handler
			*(*int64)(unsafe.Pointer(out)) = token
			return core.RegisterError
		}),
		webRemovePermissionRequested: syscall.NewCallback(func(self, received uintptr) uintptr {
			core := (*fakePermissionCore)(unsafe.Pointer(self))
			core.RemoveToken = received
			return 0
		}),
	}
	for _, registerError := range []uintptr{0, 0x80004005} {
		fakeCore := &fakePermissionCore{VTable: &vtbl, RegisterError: registerError}
		view := &embeddedWebView{core: uintptr(unsafe.Pointer(fakeCore))}
		a := &Application{}
		if hr := a.installWebDevicePermissionGuard("test-embedded-view", view); hr != registerError || view.permissionRegistered != (registerError == 0) || fakeCore.Handler == 0 {
			t.Fatalf("unexpected result from permission registration: %#x, registered %v", hr, view.permissionRegistered)
		}
		view.removeWebDevicePermissionGuard()
		wantRemove := uintptr(token)
		if registerError != 0 {
			wantRemove = 0
		}
		if view.permissionRegistered || fakeCore.RemoveToken != wantRemove {
			t.Fatalf("wrong permission unregister token %d, want %d", fakeCore.RemoveToken, wantRemove)
		}
		runtime.KeepAlive(fakeCore)
	}
}
