package performance

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type CaptureTarget struct {
	PID         uint32
	Application string
}

// CaptureTargets lists attributable PIDs near the end of a finite local
// PresentMon CSV. A capture without PID data cannot be imported as game data.
func CaptureTargets(path string) ([]CaptureTarget, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, fmt.Errorf("not a regular nonempty CSV")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const headLimit, tailLimit = 64 << 10, 256 << 10
	newReader := func(src io.Reader) *csv.Reader {
		r := csv.NewReader(src)
		r.FieldsPerRecord, r.LazyQuotes, r.ReuseRecord = -1, true, true
		return r
	}
	r := newReader(io.LimitReader(f, headLimit))
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	index := make(map[string]int)
	for i, c := range head {
		index[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(c, "\ufeff")))] = i
	}
	pidCol, nameCol := pickIndex(index, "processid"), pickIndex(index, "application")
	if pidCol < 0 || pickIndex(index, "msbetweenpresents", "frametime", "displayedtime", "msbetweendisplaychange", "presentedfps", "displayedfps", "fps") < 0 {
		return nil, fmt.Errorf("expected ProcessID and frame timing columns")
	}
	if info.Size() > tailLimit {
		if _, err := f.Seek(info.Size()-tailLimit, io.SeekStart); err != nil {
			return nil, err
		}
		br := bufio.NewReader(io.LimitReader(f, tailLimit))
		if _, err := br.ReadString('\n'); err != nil {
			return nil, err
		}
		r = newReader(br)
	} else {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		r = newReader(io.LimitReader(f, tailLimit))
		if _, err := r.Read(); err != nil {
			return nil, err
		}
	}
	pids := make(map[uint32]string)
	for {
		row, err := r.Read()
		if err != nil {
			break
		}
		if pidCol >= len(row) {
			continue
		}
		pid64, err := strconv.ParseUint(strings.TrimSpace(row[pidCol]), 10, 32)
		if err != nil || pid64 == 0 {
			continue
		}
		pid := uint32(pid64)
		if _, seen := pids[pid]; seen {
			continue
		}
		if len(pids) >= 32 {
			return nil, fmt.Errorf("too many PIDs; export a capture for the game only")
		}
		name := ""
		if nameCol >= 0 && nameCol < len(row) {
			name = strings.Join(strings.Fields(row[nameCol]), " ")
		}
		pids[pid] = name
	}
	if len(pids) == 0 {
		return nil, fmt.Errorf("no attributable process IDs")
	}
	targets := make([]CaptureTarget, 0, len(pids))
	for pid, name := range pids {
		targets = append(targets, CaptureTarget{pid, name})
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].PID < targets[j].PID })
	return targets, nil
}
