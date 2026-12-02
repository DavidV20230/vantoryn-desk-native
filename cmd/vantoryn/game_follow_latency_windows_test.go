//go:build windows

package main

import (
	"context"
	"fmt"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"net/netip"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestGameFollowIsDefaultAndPositionFitsSecondaryMonitor(t *testing.T) {
	c := state.Defaults()
	if widgetLayer(c.Widgets["gaming"]) != "follow" || widgetLayer(c.Widgets["clock"]) != "top" {
		t.Fatal("wrong layer defaults")
	}
	w := c.Widgets["gaming"]
	w.GamePositionManual = true
	w.LayerMode = "bottom"
	w.GameLayerExplicit = true
	c.Widgets["gaming"] = w
	c.Normalize()
	w = c.Widgets["gaming"]
	if !w.GamePositionManual || w.LayerMode != "bottom" {
		t.Fatal("manual setting was overwritten")
	}
	x, y := gameFollowCorner(RECT{Left: -1920, Top: -200, Right: 0, Bottom: 880}, 350, 128)
	if x != -370 || y != -180 {
		t.Fatalf("placement on left display: %d,%d", x, y)
	}
}
func TestNetworkDelayFieldNumericOrUnavailable(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8080", "[::1]:443", "224.0.0.1:80", "0.0.0.0:87"} {
		if eligibleGameLatencyPeer(netip.MustParseAddrPort(addr)) {
			t.Fatalf("accepted %v", addr)
		}
	}
	if !eligibleGameLatencyPeer(netip.MustParseAddrPort("192.0.2.1:443")) {
		t.Fatal("ordinary TCP peer unavailable")
	}
	a := &Application{gameTargetPID: 55, gameTargetHWND: 7}
	a.gameTelemetry.tcpAvailability = gameTCPAvailability{pid: 55, hwnd: 7, count: 1, available: true, rtt: 34 * time.Millisecond, at: time.Now(), handshake: true}
	if got := a.gameLiteMetricValues()[1]; got != "34 ms" {
		t.Fatalf("numeric delay not shown: %q", got)
	}
	a.gameTelemetry.tcpAvailability.rtt = 0
	if got := a.gameLiteMetricValues()[1]; got == "可測試" || got == "34 ms" {
		t.Fatalf("stale or manual label in readout: %s", got)
	}
}

func TestTwoBackgroundGamesDoNotPickAnArbitraryOne(t *testing.T) {
	a := gameTarget{PID: 22, Exe: "MuseDash.exe"}
	b := gameTarget{PID: 35, Exe: "r5apex_dx12.exe"}
	if got := automaticBackgroundTarget(nil, []gameTarget{a, b}); got.PID != 0 {
		t.Fatalf("selected an arbitrary background game: %d", got.PID)
	}
	if got := automaticBackgroundTarget(nil, []gameTarget{a}); got.PID != a.PID {
		t.Fatal("single unambiguous game was not recognized")
	}
}

func TestFixedGamingFollowMovesAcrossRealDisplays(t *testing.T) {
	coords := os.Getenv("VANTORYN_QA_TWO_DISPLAYS")
	if coords == "" {
		t.Skip("Windows session with two verified displays required")
	}
	var x1, y1, x2, y2 int
	if _, err := fmt.Sscanf(coords, "%d;%d;%d;%d", &x1, &y1, &x2, &y2); err != nil {
		t.Fatal(err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	widget := makeWindow("STATIC", "Vantoryn QA widget", x1, y1, 350, 128, gameOverlayNoActivate, WS_POPUP, 0)
	game := makeWindow("STATIC", "Vantoryn QA target", x2, y2, 400, 230, gameOverlayNoActivate, WS_POPUP, 0)
	if widget == 0 || game == 0 {
		t.Fatal("could not create native fixtures")
	}
	defer pDestroyWindow.Call(widget)
	defer pDestroyWindow.Call(game)
	monitor := func(h uintptr) uintptr { m, _, _ := pMonitorFromWindow.Call(h, MONITOR_DEFAULTTONEAREST); return m }
	start, target := monitor(widget), monitor(game)
	if start == 0 || start == target {
		t.Fatal("fixtures not on different displays")
	}
	a := &Application{handles: map[string]uintptr{"gaming": widget},
		gameTargetHWND: game, gameTargetPID: uint32(os.Getpid()), store: &state.Store{Config: state.Defaults()}}
	a.store.Mutate(func(c *state.Config) { c.GameAutoTarget = false })
	a.refreshGamingFollow()
	if monitor(widget) != target {
		t.Fatal("widget did not follow the game's display")
	}
	a.store.Mutate(func(c *state.Config) { w := c.Widgets["gaming"]; w.GamePositionManual = true; c.Widgets["gaming"] = w })
	pSetWindowPos.Call(game, 0, signed(x1), signed(y1), 0, 0, SWP_NOACTIVATE|SWP_NOSIZE|SWP_NOZORDER)
	a.refreshGamingFollow()
	if monitor(widget) != target {
		t.Fatal("manual position was overwritten")
	}
	t.Log("native window moved to second monitor automatically and then stayed on the manually chosen display")
}

func TestGameLatencyAgainstExistingPeer(t *testing.T) {
	s := os.Getenv("VANTORYN_QA_LATENCY_PID")
	if s == "" {
		t.Skip("one existing connection of a verified local test game required")
	}
	p, e := strconv.ParseUint(s, 10, 32)
	if e != nil || p == 0 {
		t.Fatal("invalid target process ID")
	}
	peers, ok := gameConnections(uint32(p))
	if !ok || len(peers) != 1 || !eligibleGameLatencyPeer(peers[0]) {
		t.Skipf("not one eligible existing peer (%d found)", len(peers))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	latency, err := gameTCPConnectTime(ctx, peers[0])
	if err != nil {
		t.Skip("existing peer did not accept a handshake")
	}
	a := &Application{gameTargetPID: uint32(p)}
	a.gameTelemetry.tcpAvailability = gameTCPAvailability{pid: uint32(p), rtt: latency, at: time.Now(), handshake: true}
	t.Logf("game connection RTT tile: %s (one handshake; no data payload)", a.gameLiteMetricValues()[1])
}
