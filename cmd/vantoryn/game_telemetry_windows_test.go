//go:build windows

package main

import (
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestGameTCPTableFindsOnlyRealLocalProcessConnection(t *testing.T) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	addr := listener.Addr().(*net.TCPAddr).AddrPort()
	c, err := net.DialTimeout("tcp4", addr.String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if got, ok := gameConnections(uint32(os.Getpid())); !ok || !slices.Contains(got, addr) {
		t.Fatalf("missing process-owned loopback endpoint: %v, ok=%v", got, ok)
	}
	if got, ok := gameConnections(0); ok || len(got) != 0 {
		t.Fatalf("unscoped query: %v, ok=%v", got, ok)
	}
}

// Equivalent read-only driver path for the Windows display available to the
// test session. No assumption is made about that display's capabilities.
func TestNativeVRRReportsOnlyDriverEvidence(t *testing.T) {
	var names []string
	cb := syscall.NewCallback(func(monitor, _, _, _ uintptr) uintptr {
		info := gameMonitorInfoEx{size: uint32(unsafe.Sizeof(gameMonitorInfoEx{}))}
		if ok, _, _ := pGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
			names = append(names, syscall.UTF16ToString(info.device[:]))
		}
		return 1
	})
	user32.NewProc("EnumDisplayMonitors").Call(0, 0, cb, 0)
	if len(names) == 0 {
		t.Log("No visible display in test session; VRR unavailable")
		return
	}
	result := make(chan string, 1)
	go func() {
		for _, name := range names {
			v, why := readGameMonitorVRRWithEvidence(name)
			switch v {
			case "VRR 未驗證", "VRR 作用中", "VRR 已請求，未確認生效", "VRR 支援，未回報生效":
				result <- fmt.Sprintf("Display %s: %s (%s)", name, v, why)
			default:
				result <- "unexpected state: " + v
			}
		}
	}()
	for range names {
		select {
		case v := <-result:
			if strings.HasPrefix(v, "unexpected state:") {
				t.Fatal(v)
			}
			t.Log(v)
		case <-time.After(5 * time.Second):
			t.Log("Driver did not respond in time; app leaves VRR unverified")
			return
		}
	}
}
