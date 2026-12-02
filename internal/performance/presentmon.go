package performance

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Snapshot struct {
	FPS          float64
	Low1FPS      float64
	P95FrameMs   float64
	Game, Source string
	Updated      time.Time
	Frames       int
	Active       bool
	Err          error
}

func LatestCapture(base string) string {
	paths, _ := filepath.Glob(filepath.Join(base, "Intel", "PresentMon", "Capture", "pmcap-*.csv"))
	newest := ""
	last := time.Time{}
	for _, path := range paths {
		if strings.Contains(strings.ToLower(path), "-stats.csv") {
			continue
		}
		info, e := os.Stat(path)
		if e == nil && info.ModTime().After(last) {
			newest = path
			last = info.ModTime()
		}
	}
	return newest
}
func ReadRecentCSV(path string) Snapshot {
	return ReadRecentCSVForPID(path, 0)
}

// ReadRecentCSVForPID never combines frames from different processes. A
// manually imported capture without a selected PID uses only the process
// with the most valid recent frame rows.
func ReadRecentCSVForPID(path string, pid uint32) Snapshot {
	return readRecentCSVForPID(path, pid, false)
}

// ReadLiveCSVForPID presents the latest measured frame durations for the
// owned PID. Historical imports keep their full statistical window.
func ReadLiveCSVForPID(path string, pid uint32) Snapshot {
	return readRecentCSVForPID(path, pid, true)
}

func readRecentCSVForPID(path string, pid uint32, live bool) Snapshot {
	s := Snapshot{Source: path}
	if strings.TrimSpace(path) == "" {
		s.Err = errors.New("尚未找到 PresentMon CSV，請先使用 PresentMon 捕捉遊戲畫面")
		return s
	}
	f, e := os.Open(path)
	if e != nil {
		s.Err = e
		return s
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		s.Err = e
		return s
	}
	if info.Size() == 0 {
		s.Err = errors.New("捕捉檔案沒有內容")
		return s
	}
	s.Updated = info.ModTime()
	s.Active = time.Since(s.Updated) < 10*time.Second
	br := bufio.NewReader(f)
	r := csv.NewReader(br)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.ReuseRecord = true
	header, e := r.Read()
	if e != nil {
		s.Err = e
		return s
	}
	index := map[string]int{}
	for i, c := range header {
		index[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(c, "\ufeff")))] = i
	}
	timingCol := pickIndex(index, "msbetweenpresents", "frametime", "displayedtime", "msbetweendisplaychange")
	fpsCol := pickIndex(index, "presentedfps", "displayedfps", "fps")
	if timingCol < 0 && fpsCol < 0 {
		s.Err = fmt.Errorf("CSV 缺少 FPS / MsBetweenPresents 欄位")
		return s
	}
	gameIndex := pickIndex(index, "application")
	pidIndex := pickIndex(index, "processid")
	swapChainIndex := pickIndex(index, "swapchainaddress", "swapchain")
	if pid != 0 && pidIndex < 0 {
		s.Err = errors.New("CSV 沒有 ProcessID 欄位，無法驗證選定遊戲")
		return s
	}
	offset := info.Size() - int64(256<<10)
	if offset > 0 {
		_, e = f.Seek(offset, io.SeekStart)
		if e != nil {
			s.Err = e
			return s
		}
		br = bufio.NewReader(f)
		_, _ = br.ReadString('\n')
		r = csv.NewReader(br)
		r.FieldsPerRecord = -1
		r.LazyQuotes = true
		r.ReuseRecord = true
	}
	type frameGroup struct {
		title  string
		count  int
		next   int
		recent []float64
	}
	groups := map[string]*frameGroup{}
	keys := []string{}
	var best *frameGroup
	pidString := ""
	if pid != 0 {
		pidString = strconv.FormatUint(uint64(pid), 10)
	}
	for {
		row, e := r.Read()
		if e != nil {
			break
		}
		group := "capture"
		if pidIndex >= 0 && pidIndex < len(row) {
			group = strings.TrimSpace(row[pidIndex])
			if pid != 0 && group != pidString {
				continue
			}
		} else if pid != 0 {
			continue // never attribute a row without its process ID to a selected game
		} else if gameIndex >= 0 && gameIndex < len(row) {
			group = strings.TrimSpace(row[gameIndex])
		}
		// PresentMon can emit several independent swapchains for one PID
		// (e.g. a game plus overlay/video). Counting them together inflates FPS.
		if swapChainIndex >= 0 && swapChainIndex < len(row) {
			group += "\x00" + strings.TrimSpace(row[swapChainIndex])
		}
		col := timingCol
		if col < 0 {
			col = fpsCol
		}
		if col >= len(row) {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(row[col]), 64)
		if err != nil || math.IsInf(v, 0) || math.IsNaN(v) || v <= 0 {
			continue
		}
		if timingCol >= 0 {
			if v < 0.5 || v > 400 {
				continue
			}
		} else if v > 1000 {
			continue
		} else {
			v = 1000 / v
		}
		g := groups[group]
		if g == nil {
			g = &frameGroup{}
			groups[group] = g
			keys = append(keys, group)
		}
		g.count++
		const keep = 600
		if len(g.recent) < keep {
			if len(g.recent) == cap(g.recent) {
				grown := make([]float64, len(g.recent), min(keep, max(16, 2*cap(g.recent))))
				copy(grown, g.recent)
				g.recent = grown
			}
			g.recent = append(g.recent, v)
		} else {
			g.recent[g.next] = v
			g.next = (g.next + 1) % keep
		}
		if gameIndex >= 0 && gameIndex < len(row) {
			g.title = strings.TrimSpace(row[gameIndex])
		}
	}
	for _, key := range keys {
		g := groups[key]
		if best == nil || g.count > best.count {
			best = g
		}
	}
	var vals []float64
	if best != nil {
		vals = best.recent
		s.Game = best.title
	}
	if len(vals) < 3 {
		s.Err = errors.New("選定程式尚未取得足夠的真實畫面幀樣本")
		return s
	}
	timeMs := 0.0
	for _, v := range vals {
		timeMs += v
	}
	s.FPS = float64(len(vals)) * 1000 / timeMs
	if live && best != nil {
		// Walk back from the actual end of the ring; no old camera-scene
		// rate should dilute the current half-second readout.
		next := best.next
		if len(vals) < 600 {
			next = len(vals)
		}
		s.FPS = recentDurationFPS(vals, next)
	}
	ordered := append([]float64(nil), vals...)
	sort.Float64s(ordered)
	lowCount := max(1, int(math.Ceil(float64(len(ordered))*.01)))
	slowMs := 0.0
	for _, v := range ordered[len(ordered)-lowCount:] {
		slowMs += v
	}
	s.Low1FPS = float64(lowCount) * 1000 / slowMs
	s.P95FrameMs = ordered[min(len(ordered)-1, int(math.Ceil(float64(len(ordered))*.95))-1)]
	if s.Game == "" {
		s.Game = "選定遊戲"
	}
	s.Frames = len(vals)
	return s
}
func pickIndex(index map[string]int, names ...string) int {
	for _, n := range names {
		if i, ok := index[n]; ok {
			return i
		}
	}
	return -1
}

func recentDurationFPS(vals []float64, next int) float64 {
	var total float64
	n := 0
	for n < len(vals) && (total < 380 || n < 3) {
		total += vals[(next-1-n+len(vals))%len(vals)]
		n++
	}
	if total <= 0 || n < 3 {
		return 0
	}
	return float64(n) * 1000 / total
}
