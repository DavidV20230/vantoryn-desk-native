//go:build windows

package main

import (
	"context"
	"fmt"
	"net/netip"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"time"
	"unsafe"
)

type gameProbe struct {
	pid      uint32
	endpoint netip.AddrPort
	elapsed  time.Duration
	at       time.Time
	err      error
}

type gameVRRSample struct {
	monitor uintptr
	pid     uint32
	result  string
}

type gameTCPAvailability struct {
	pid       uint32
	hwnd      uintptr
	count     int
	available bool
	at        time.Time
	rtt       time.Duration
	peer      netip.AddrPort
	probeAt   time.Time
	handshake bool
}

type gameTelemetryState struct {
	tcpAvailability  gameTCPAvailability
	tcpPending       chan gameTCPAvailability
	lastTCPAutoProbe time.Time
	process          gameCPUMeter
	history          gameFPSHistoryImport
	ownedFPS         fpsSampleInput
	probe            gameProbe
	pending          chan gameProbe
	vrr              string
	vrrPID           uint32
	vrrMonitor       uintptr
	vrrChecked       time.Time
	vrrPending       chan gameVRRSample
}

var gameSystemDirectory = kernel32.NewProc("GetSystemDirectoryW")

func gameSystemDLL(name string) *syscall.LazyDLL {
	dir := make([]uint16, 260)
	length, _, _ := gameSystemDirectory.Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	if length == 0 || length >= uintptr(len(dir)) {
		return nil
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(dir[:length]), name))
}

var gameGetTCPTable = func() *syscall.LazyProc {
	dll := gameSystemDLL("iphlpapi.dll")
	if dll == nil {
		return nil
	}
	return dll.NewProc("GetExtendedTcpTable")
}()

func gameConnections(pid uint32) ([]netip.AddrPort, bool) {
	if pid == 0 || gameGetTCPTable == nil {
		return nil, false
	}
	return gameConnectionsUsing(gameGetTCPTable, pid)
}

func gameConnectionsUsing(p *syscall.LazyProc, pid uint32) ([]netip.AddrPort, bool) {
	return gameConnectionsVisit(p, pid, nil)
}
func gameConnectionsVisit(p *syscall.LazyProc, pid uint32, visit func(netip.AddrPort, []byte, int)) ([]netip.AddrPort, bool) {
	if p == nil || p.Find() != nil {
		return nil, false
	}
	const ownerPIDConnections = 4
	var result []netip.AddrPort
	ok := false
	for _, family := range []int{gameIPv4, gameIPv6} {
		var size uint32
		r, _, _ := p.Call(0, uintptr(unsafe.Pointer(&size)), 0, uintptr(family), ownerPIDConnections, 0)
		for n := 0; n < 3 && r == 122 && size >= 4 && size <= 4<<20; n++ {
			b := make([]byte, size)
			r, _, _ = p.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&size)), 0, uintptr(family), ownerPIDConnections, 0)
			if r == 0 && size <= uint32(len(b)) {
				result = append(result, gameTCPRowsWithVisit(b[:size], family, pid, visit)...)
				ok = true
			}
		}
	}
	slices.SortFunc(result, func(x, y netip.AddrPort) int { return x.Compare(y) })
	return slices.Compact(result), ok
}

func (a *Application) gameNetworkValue() string {
	passive := a.gameTelemetry.tcpAvailability
	if a.gameTargetPID != 0 && passive.pid == a.gameTargetPID && passive.hwnd == a.gameTargetHWND &&
		passive.rtt > 0 && time.Since(passive.at) < 12*time.Second {
		if passive.rtt < time.Millisecond {
			return "<1 ms"
		}
		return fmt.Sprintf("%.0f ms", passive.rtt.Seconds()*1000)
	}
	v := a.gameTelemetry.probe
	if a.gameTargetPID == 0 || v.pid != a.gameTargetPID || v.at.IsZero() || time.Since(v.at) > time.Minute || v.err != nil {
		return "—"
	}
	if v.elapsed < time.Millisecond {
		return "<1 ms"
	}
	return fmt.Sprintf("%.0f ms", float64(v.elapsed)/float64(time.Millisecond))
}

func (a *Application) gameNetworkNote() string {
	t := &a.gameTelemetry
	if t.pending != nil {
		return "正在單次測試 TCP 握手"
	}
	if v := t.probe; v.pid != 0 && v.pid == a.gameTargetPID && time.Since(v.at) <= time.Minute {
		if v.err != nil {
			return "TCP 握手失敗；未提供延遲"
		}
		return "TCP 握手 " + a.gameNetworkValue() + "（非遊戲內 Ping）"
	}
	v := t.tcpAvailability
	if a.gameNetworkValue() == "—" {
		a.sysMu.Lock()
		s := a.sys
		a.sysMu.Unlock()
		if reading, general := a.gamingLatencyReadout(s); general {
			return uiPick("一般網路延遲", "一般网络延迟", "General network latency", "一般回線遅延") + " · " + reading + " · 1.1.1.1"
		}
	}
	if v.pid == a.gameTargetPID && v.hwnd == a.gameTargetHWND && v.rtt > 0 && time.Since(v.at) < 12*time.Second {
		if v.handshake {
			return uiPick("遊戲連線握手", "游戏连接握手", "Game connection handshake", "ゲーム接続のハンドシェイク") + " · " + a.gameNetworkValue()
		}
		return uiPick("現有連線延遲", "现有连接延迟", "Current connection RTT", "既存接続の RTT") + " · " + a.gameNetworkValue()
	}
	switch a.gameConnectionState() {
	case "TCP 可測試":
		if v.count > 1 {
			return uiPick("有多條遊戲連線，未選擇特定伺服器", "有多条游戏连接，未选择特定服务器", "Multiple peers; server not selected", "複数の接続先がありサーバー未選択")
		}
		return uiPick("遊戲有連線，暫無延遲數值", "游戏有连接，暂无延迟数值", "Connected; no latency sample", "接続済み・遅延データなし")
	case "無 TCP 連線":
		return uiText("未找到已建立的 TCP 連線；請看遊戲內 Ping")
	default:
		return uiText(a.gameConnectionState())
	}
}

func (a *Application) refreshGameTCPFromPanel(hwnd uintptr) {
	if pid := a.gameTargetPID; pid != 0 && a.gameTelemetry.tcpPending == nil {
		hwnd := a.gameTargetHWND
		owner := a.passiveGameOwner(pid, hwnd)
		a.gameTelemetry.tcpAvailability = gameTCPAvailability{}
		a.refreshGameConnections(pid, hwnd, owner)
	}
	invalidate(hwnd) // No dialogs, foreground activation, or network probes.
}

func (a *Application) chooseGameTCPTest(hwnd uintptr) {
	t := &a.gameTelemetry
	if t.pending != nil {
		return
	}
	pid := a.gameTargetPID
	if pid == 0 || !a.gameTargetAvailable() {
		message(hwnd, "遊戲連線", "請先啟動遊戲、連上伺服器，再選擇遊戲目標。")
		return
	}
	matches, ok := gameConnections(pid)
	if !ok {
		message(hwnd, "遊戲連線", "Windows 未提供這個遊戲的 TCP 連線資料。未量測，也不會拿外部網站代替。")
		return
	}
	if len(matches) == 0 {
		message(hwnd, "遊戲連線", "目標遊戲沒有已建立的 TCP 連線。若遊戲只有 UDP，請以遊戲內 Ping 為準。")
		return
	}
	if len(matches) > 30 {
		message(hwnd, "遊戲連線", "遊戲的 TCP 連線太多，無法安全判斷伺服器。請以遊戲內 Ping 為準。")
		return
	}
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	pAppendMenu.Call(menu, MF_STRING|1, 0, uintptr(unsafe.Pointer(str(uiText("請只選擇你已確認的遊戲伺服器")))))
	for i, addr := range matches {
		pAppendMenu.Call(menu, MF_STRING, uintptr(4400+i), uintptr(unsafe.Pointer(str(addr.String()))))
	}
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	sel, _, _ := pTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, signed(int(pt.X)), signed(int(pt.Y)), 0, hwnd, 0)
	if sel < 4400 || sel >= uintptr(4400+len(matches)) {
		return
	}
	addr := matches[sel-4400]
	prompt := fmt.Sprintf(uiPick(
		"你確定 %s 是遊戲伺服器，而不是登入或下載節點？\n\n只會建立一次 TCP 連線，不送遊戲資料。結果是握手時間，不是遊戲內 Ping。",
		"你确定 %s 是游戏服务器，而不是登录或下载节点？\n\n只建立一次 TCP 连接，不发送游戏数据。结果是握手时间，不是游戏内 Ping。",
		"Have you confirmed that %s is your game server, not a login or download server?\n\nThis opens one TCP connection and sends no game data. The result is handshake time, not in-game ping.",
		"%s はログインやダウンロードではなく、ゲームのサーバーであることを確認しましたか？\n\nTCP 接続を 1 回だけ行い、ゲームデータは送信しません。結果はハンドシェイク時間であり、ゲーム内 Ping ではありません。",
	), addr)
	yes, _, _ := pMessageBox.Call(hwnd, uintptr(unsafe.Pointer(str(uiText(prompt)))), uintptr(unsafe.Pointer(str(uiText("確認 TCP 測試")))), MB_YESNO|MB_ICONWARNING|MB_DEFBUTTON2)
	if yes != IDYES || pid != a.gameTargetPID || !a.gameTargetAvailable() {
		return
	}
	if current, verified := gameConnections(pid); !verified || !slices.Contains(current, addr) {
		message(hwnd, "遊戲連線", "這個 TCP 連線已經結束，沒有進行測試。")
		return
	}
	out := make(chan gameProbe, 1)
	t.pending = out
	t.probe = gameProbe{}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
		defer cancel()
		d, err := gameTCPConnectTime(ctx, addr)
		out <- gameProbe{pid: pid, endpoint: addr, elapsed: d, at: time.Now(), err: err}
	}()
	invalidate(hwnd)
}

type gameMonitorInfoEx struct {
	size          uint32
	monitor, work RECT
	flags         uint32
	device        [32]uint16
}

type nvDisplayVRRInfo struct {
	version, flags uint32
	reserved       [4]uint32
}

var nvapiGameQuery = func() *syscall.LazyProc {
	if runtime.GOARCH != "amd64" {
		return nil
	}
	dll := gameSystemDLL("nvapi64.dll")
	if dll == nil {
		return nil
	}
	return dll.NewProc("nvapi_QueryInterface")
}()

func readGameMonitorVRR(display string) string {
	value, _ := readGameMonitorVRRWithEvidence(display)
	return value
}

func readGameMonitorVRRWithEvidence(display string) (string, string) {
	if display == "" || nvapiGameQuery == nil || nvapiGameQuery.Find() != nil {
		return "VRR 未驗證", "no display or NVIDIA driver API unavailable"
	}
	// IDs and structure from NVIDIA's public NVAPI SDK. No settings are changed.
	init, _, _ := nvapiGameQuery.Call(0x0150e828)
	unload, _, _ := nvapiGameQuery.Call(0xd22bdd7e)
	getID, _, _ := nvapiGameQuery.Call(0xae457190)
	getVRR, _, _ := nvapiGameQuery.Call(0xdf8fda57)
	if init == 0 || unload == 0 || getID == 0 || getVRR == 0 {
		return "VRR 未驗證", "driver has no NVIDIA VRR query"
	}
	if result, _, _ := syscall.SyscallN(init); int32(result) != 0 {
		return "VRR 未驗證", fmt.Sprintf("NvAPI_Initialize returned %d", int32(result))
	}
	defer syscall.SyscallN(unload)
	name, err := syscall.BytePtrFromString(display)
	if err != nil {
		return "VRR 未驗證", "invalid Windows display name"
	}
	var id uint32
	result, _, _ := syscall.SyscallN(getID, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&id)))
	runtime.KeepAlive(name)
	if int32(result) != 0 || id == 0 {
		return "VRR 未驗證", fmt.Sprintf("driver did not map the Windows display (NvAPI status %d)", int32(result))
	}
	info := nvDisplayVRRInfo{version: uint32(unsafe.Sizeof(nvDisplayVRRInfo{})) | (1 << 16)}
	if result, _, _ := syscall.SyscallN(getVRR, uintptr(id), uintptr(unsafe.Pointer(&info))); int32(result) != 0 {
		return "VRR 未驗證", fmt.Sprintf("driver mapped the display but returned VRR error %d", int32(result))
	}
	return nvidiaDisplayVRR(info.flags), fmt.Sprintf("driver mapped the display and reported VRR flags 0x%x", info.flags)
}

// Passive OS reads may use a verified known render PID before its HWND is
// accessible. Active network tests and display-specific readings still require a window.
func (a *Application) passiveGameOwner(pid uint32, hwnd uintptr) uint32 {
	var owner uint32
	if hwnd != 0 {
		getWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&owner)))
	} else if pid != 0 && pid == a.gameTargetPID && renderProcessGameTitle(a.gameTargetExe) != "" && a.gameTargetAvailable() {
		owner = pid
	}
	return owner
}

func (a *Application) refreshGameTelemetry() {
	a.acceptHistoricalGameFPS()
	t := &a.gameTelemetry
	pid := a.gameTargetPID
	if t.pending != nil {
		select {
		case result := <-t.pending:
			t.pending = nil
			if result.pid == pid && a.gameTargetAvailable() {
				t.probe = result
			}
		default:
		}
	}
	hwnd := a.gameTargetHWND
	owner := a.passiveGameOwner(pid, hwnd)
	a.refreshGameConnections(pid, hwnd, owner)
	var monitor uintptr
	if hwnd != 0 && owner == pid && pid != 0 {
		monitor, _, _ = pMonitorFromWindow.Call(hwnd, 0) // MONITOR_DEFAULTTONULL
	}
	if t.probe.pid != 0 && (t.probe.pid != pid || owner != pid) {
		t.probe = gameProbe{}
	}
	if t.vrrPID != pid || t.vrrMonitor != monitor {
		t.vrr, t.vrrPID, t.vrrMonitor, t.vrrChecked = "VRR 未驗證", pid, monitor, time.Time{}
	}
	if t.vrrPending != nil {
		select {
		case sample := <-t.vrrPending:
			t.vrrPending = nil
			if sample.pid == pid && sample.monitor == monitor {
				t.vrr = sample.result
				t.vrrChecked = time.Now()
			}
		default:
			if time.Since(t.vrrChecked) > 15*time.Second {
				t.vrr = "VRR 未驗證"
			}
			return
		}
	}
	if monitor == 0 || time.Since(t.vrrChecked) < 10*time.Second {
		return
	}
	info := gameMonitorInfoEx{size: uint32(unsafe.Sizeof(gameMonitorInfoEx{}))}
	if ok, _, _ := pGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return
	}
	display := syscall.UTF16ToString(info.device[:])
	out := make(chan gameVRRSample, 1)
	t.vrrPending = out
	go func() { out <- gameVRRSample{monitor, pid, readGameMonitorVRR(display)} }()

}

func (a *Application) gameConnectionState() string {
	data := a.gameTelemetry.tcpAvailability
	switch {
	case a.gameTargetPID == 0:
		return "尚未辨識遊戲"
	case data.pid != a.gameTargetPID || data.hwnd != a.gameTargetHWND || time.Since(data.at) > 12*time.Second:
		return "正在查看連線"
	case !data.available:
		return "TCP 資料不可用"
	case data.count == 0:
		return "無 TCP 連線"
	default:
		return "TCP 可測試"
	}
}

// Prefer existing Windows RTT. The optional low-frequency handshake is used
// only for a single existing peer of the foreground game; no payload is sent.
func eligibleGameLatencyPeer(addr netip.AddrPort) bool {
	return addr.IsValid() && addr.Port() != 0 && addr.Addr().IsGlobalUnicast() && !addr.Addr().IsLoopback()
}
func (a *Application) refreshGameConnections(pid uint32, hwnd uintptr, owner uint32) {
	t := &a.gameTelemetry
	if t.tcpPending != nil {
		select {
		case v := <-t.tcpPending:
			t.tcpPending = nil
			if !v.probeAt.IsZero() && v.probeAt.After(t.lastTCPAutoProbe) {
				t.lastTCPAutoProbe = v.probeAt
			}
			if pid == v.pid && owner == pid && hwnd == v.hwnd {
				t.tcpAvailability = v
			}
		default:
			return
		}
	}
	if pid == 0 || pid != owner {
		t.tcpAvailability = gameTCPAvailability{}
		return
	}
	if v := t.tcpAvailability; v.pid == pid && v.hwnd == hwnd && time.Since(v.at) < 4*time.Second {
		return
	}
	result := make(chan gameTCPAvailability, 1)
	t.tcpPending = result
	previous := t.tcpAvailability
	lastProbe := t.lastTCPAutoProbe
	var foregroundPID uint32
	fg, _, _ := getForegroundWindow.Call()
	if fg != 0 {
		getWindowThreadProcessID.Call(fg, uintptr(unsafe.Pointer(&foregroundPID)))
	}
	canProbe := foregroundPID == pid && (lastProbe.IsZero() || time.Since(lastProbe) >= 20*time.Second)
	go func() {
		read := map[netip.AddrPort]time.Duration{}
		peers, ok := gameConnectionsVisit(gameGetTCPTable, pid, func(addr netip.AddrPort, row []byte, family int) {
			if len(read) >= 8 || addr.Addr().IsLoopback() {
				return
			}
			if _, seen := read[addr]; !seen {
				read[addr] = existingGameTCPRTT(row, family)
			}
		})
		out := gameTCPAvailability{pid: pid, hwnd: hwnd, count: len(peers), available: ok}
		if len(peers) == 1 {
			out.peer = peers[0]
			out.rtt = read[out.peer]
			if out.rtt == 0 && eligibleGameLatencyPeer(out.peer) {
				if previous.pid == pid && previous.hwnd == hwnd && previous.peer == out.peer && previous.handshake && time.Since(previous.probeAt) < 25*time.Second {
					out.rtt, out.probeAt, out.handshake = previous.rtt, previous.probeAt, true
				}
				if canProbe {
					out.probeAt = time.Now()
					ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
					rtt, err := gameTCPConnectTime(ctx, out.peer)
					cancel()
					if err == nil {
						out.rtt, out.handshake = rtt, true
					}
				}
			}
		}
		out.at = time.Now()
		result <- out
	}()
}
