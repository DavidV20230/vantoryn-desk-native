package main

import (
	"math"
	"testing"
	"time"
)

func TestGameCPUScopeSeparatesWindowAndChromiumCompositor(t *testing.T) {
	native := gameCPUScope(12, 12, 7, "game.exe", false, false)
	browser := gameCPUScope(34, 12, 7, "chrome.exe", true, false)
	if native.pid != 12 || native.windowPID != 12 || native.browser ||
		browser.pid != 34 || browser.windowPID != 12 || !browser.browser {
		t.Fatalf("bad attributed targets: game=%+v browser=%+v", native, browser)
	}
	if s := gameCPUScope(34, 12, 7, "game.exe", false, false); s.pid != 0 {
		t.Fatalf("unrelated HWND owner accepted: %+v", s)
	}
	if s := gameCPUScope(34, 0, 7, "chrome.exe", true, false); s.pid != 0 {
		t.Fatalf("destroyed HWND accepted: %+v", s)
	}
	if s := gameCPUScope(34, 0, 0, "game.exe", false, false); s.pid != 0 {
		t.Fatalf("unverified windowless process accepted: %+v", s)
	}
	if s := gameCPUScope(34, 0, 0, "game.exe", false, true); s.pid != 34 || s.windowPID != 34 {
		t.Fatalf("verified windowless game rejected: %+v", s)
	}
}

func TestGameCPUBrowserFamilyExcludesUnrelatedAndPIDReuse(t *testing.T) {
	const img = `C:\App Files\Browser\Chrome.exe`
	process := func(pid, parent uint32, born uint64, image string) gameCPUProcess {
		return gameCPUProcess{gameProcessReading: gameProcessReading{pid: pid, created: born}, parent: parent, image: image}
	}
	procs := map[uint32]gameCPUProcess{
		12: process(12, 90, 3, img),
		13: process(13, 12, 9, img),
		14: process(14, 13, 15, img), // renderer via accepted child
		15: process(15, 12, 2, img),  // child from an older process with reused root PID
		16: process(16, 17, 2, img),
		17: process(17, 16, 2, img), // malformed cycle
		18: process(18, 12, 15, `D:\Elsewhere\chrome.exe`),
		19: process(19, 90, 15, img), // identical exe in another independently launched profile
		20: process(20, 19, 19, img),
		21: process(21, 13, 8, img), // alleged parent was created after child
		34: process(34, 12, 13, `c:\APP FILES\BROWSER\chrome.exe`),
	}
	family := gameCPUBrowserFamily(12, procs)
	if len(family) != 4 || family[12].pid != 12 || family[13].pid != 13 || family[14].pid != 14 || family[34].pid != 34 {
		t.Fatalf("wrong family: %+v", family)
	}
	if got := gameCPUImageName(img); got != "Chrome.exe" {
		t.Fatalf("wrong Windows path basename: %q", got)
	}
}

func TestGameCPUIntervalUsesRealDeltasAndHandlesProcessChurn(t *testing.T) {
	t0 := time.Now()
	read := func(pid uint32, birth, ticks uint64, at time.Time) gameProcessReading {
		return gameProcessReading{pid: pid, created: birth, ticks: ticks, at: at}
	}
	browser := gameCPUScope(22, 12, 7, "chrome.exe", true, false)
	prev := gameCPUObservation{target: browser, at: t0, members: map[uint32]gameProcessReading{
		12: read(12, 2, 10000000, t0),
		22: read(22, 3, 10000000, t0),
		23: read(23, 4, 29000000, t0),
		24: read(24, 9, 9000000, t0),
	}}
	t1 := t0.Add(500 * time.Millisecond)
	now := gameCPUObservation{target: browser, at: t1, members: map[uint32]gameProcessReading{
		12: read(12, 2, 10500000, t1),
		22: read(22, 3, 13500000, t1),
		24: read(24, 10, 13500000, t1), // reused PID must not add a large false delta
		25: read(25, 11, 7000000, t1),  // no baseline for a new renderer yet
	}}
	if got := now.readingFrom(prev, 4); !got.cpuValid || math.Abs(got.cpu-20) > .001 {
		t.Fatalf("expected root+compositor on 500 ms windows, got %+v", got)
	}
	now.target.hwnd++
	if got := now.readingFrom(prev, 4); got.cpuValid {
		t.Fatalf("previous window reading was reused: %+v", got)
	}
	now.target = browser
	reusedRoot := now.members[12]
	reusedRoot.created++
	now.members[12] = reusedRoot
	if got := now.readingFrom(prev, 4); got.cpuValid {
		t.Fatalf("previous root reading was reused: %+v", got)
	}
}

func TestNativeGameCPUUpdatesFromBusyToTrueZero(t *testing.T) {
	t0 := time.Now()
	target := gameCPUScope(44, 44, 7, "game.exe", false, false)
	observe := func(at time.Time, ticks uint64) gameCPUObservation {
		return gameCPUObservation{target: target, at: at, members: map[uint32]gameProcessReading{
			44: {pid: 44, created: 9, at: at, ticks: ticks},
		}}
	}
	base := observe(t0, 7000000)
	busy := observe(t0.Add(500*time.Millisecond), 11000000)
	idle := observe(t0.Add(time.Second), 11000000)
	if got := busy.readingFrom(gameCPUObservation{}, 8); got.cpuValid {
		t.Fatalf("missing baseline not distinguished: %+v", got)
	}
	if got := busy.readingFrom(base, 8); !got.cpuValid || math.Abs(got.cpu-10) > .001 {
		t.Fatalf("busy sample invalid: %+v", got)
	}
	if got := idle.readingFrom(busy, 8); !got.cpuValid || got.cpu != 0 {
		t.Fatalf("idle sample invalid: %+v", got)
	}
	if got := observe(t0.Add(time.Minute), 12000000).readingFrom(idle, 8); got.cpuValid {
		t.Fatalf("sleep or suspended telemetry crossed a long interval: %+v", got)
	}
}
