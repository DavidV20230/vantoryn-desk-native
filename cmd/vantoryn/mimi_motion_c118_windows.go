//go:build windows

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

var mimiMotionBytes []byte

type mimiMotionClip struct {
	name   string
	frames [][]byte
	key    int
}
type mimiMotionBank struct{ clips map[string]*mimiMotionClip }

var mimiMotionOnce sync.Once
var mimiMotionData atomic.Pointer[mimiMotionBank]

func warmMimiMotion() {
	mimiMotionOnce.Do(func() {
		go func() {
			loadMimiSprites()
			if m := decodeMimiMotion(); m != nil {
				mimiMotionData.Store(m)
			}
		}()
	})
}

func decodeMimiMotion() *mimiMotionBank {
	return decodeMimiMotionAsset(mimiMotionBytes, 160<<20)
}

func decodeMimiMotionAsset(asset []byte, limit uint32) *mimiMotionBank {
	z, err := gzip.NewReader(bytes.NewReader(asset))
	if err != nil {
		return nil
	}
	defer z.Close()
	// The embedded asset is one gzip member. Allocate the bounded expanded
	// buffer once, then read through EOF to validate the stream checksum.
	if len(asset) < 18 {
		return nil
	}
	size := binary.LittleEndian.Uint32(asset[len(asset)-4:])
	if size < 12 || size > limit {
		return nil
	}
	raw := make([]byte, int(size))
	if _, err := io.ReadFull(z, raw); err != nil || string(raw[:4]) != "MMA1" {
		return nil
	}
	var end [1]byte
	if n, err := z.Read(end[:]); n != 0 || err != io.EOF {
		return nil
	}
	read := func(i int) int { return int(binary.LittleEndian.Uint16(raw[i : i+2])) }
	if read(4) != petSize || read(6) != petSize || read(8) != 12 || read(10) < 4 || read(10) > 32 {
		return nil
	}
	key, total, at := read(8), read(10), 12
	out := &mimiMotionBank{clips: make(map[string]*mimiMotionClip, total)}
	for j := 0; j < total; j++ {
		if at >= len(raw) {
			return nil
		}
		n := int(raw[at])
		at++
		if n < 1 || n > 24 || at+n+2 > len(raw) {
			return nil
		}
		id := string(raw[at : at+n])
		at += n
		count := read(at)
		at += 2
		if out.clips[id] != nil || count < 24 || count > 420 {
			return nil
		}
		c := &mimiMotionClip{name: id, key: key, frames: make([][]byte, count)}
		for f := range c.frames {
			b := at
			if at+2 > len(raw) {
				return nil
			}
			spans := read(at)
			at += 2
			last := 0
			for r := 0; r < spans; r++ {
				if at+4 > len(raw) {
					return nil
				}
				start, count := read(at), read(at+2)
				at += 4
				if start < last || count == 0 || start+count > petSize*petSize || at+count*4 > len(raw) {
					return nil
				}
				last = start + count
				at += count * 4
			}
			if f%key == 0 && spans == 0 {
				return nil
			}
			c.frames[f] = raw[b:at:at]
		}
		out.clips[id] = c
	}
	if at != len(raw) {
		return nil
	}
	return out
}

type mimiMotionCursor struct {
	clip   *mimiMotionClip
	tick   int
	pixels []byte
}

func (m *mimiMotionCursor) draw(c *mimiMotionClip, i int, dst []byte) bool {
	if c == nil || i < 0 || i >= len(c.frames) || len(dst) < petSize*petSize*4 {
		return false
	}
	if len(m.pixels) == 0 {
		m.pixels = make([]byte, petSize*petSize*4)
	}
	key := i - i%c.key
	if m.clip != c || m.tick < key || m.tick > i {
		clear(m.pixels)
		m.tick = key - 1
	}
	for f := m.tick + 1; f <= i; f++ {
		v := c.frames[f]
		for at := 2; at < len(v); {
			low := int(binary.LittleEndian.Uint16(v[at:])) * 4
			n := int(binary.LittleEndian.Uint16(v[at+2:])) * 4
			at += 4
			copy(m.pixels[low:low+n], v[at:at+n])
			at += n
		}
	}
	m.tick, m.clip = i, c
	copy(dst, m.pixels)
	return true
}

type mimiMotionChoice struct{ id, tw, cn, en, jp string }

var mimiGirlChoices = []mimiMotionChoice{
	{"look", "左右張望", "左右张望", "Look around", "見回す"},
	{"listen", "側耳聽", "侧耳听", "Listen", "耳を傾ける"},
	{"yes", "點頭", "点头", "Nod", "うなずく"},
	{"no", "搖頭", "摇头", "Shake head", "首を振る"},
	{"think", "思考", "思考", "Think", "考える"},
	{"read", "看筆記", "看笔记", "Read notes", "メモを読む"},
	{"write", "寫筆記", "写笔记", "Write a note", "メモを書く"},
	{"tea", "喝茶", "喝茶", "Have tea", "お茶を飲む"},
	{"page", "翻頁", "翻页", "Turn the page", "ページをめくる"},
	{"watch", "看懷錶", "看怀表", "Check pocket watch", "懐中時計を見る"},
	{"beat", "跟著節拍", "跟着节拍", "Tap to the beat", "リズムを刻む"},
	{"sit", "蹲坐休息", "蹲坐休息", "Crouch and rest", "しゃがんで一休み"},
	{"pickup", "蹲下撿咖啡", "蹲下捡咖啡", "Pick up coffee", "コーヒーを拾う"},
}
var mimiCatChoices = []mimiMotionChoice{
	{"catPerk", "抬頭張望", "抬头张望", "Perk up", "顔を上げる"},
	{"catStretch", "伸懶腰", "伸懒腰", "Stretch", "伸びをする"},
	{"catNap", "打個小盹", "打个小盹", "Doze", "まどろむ"},
}

func mimiChoices(girl bool) []mimiMotionChoice {
	if girl {
		return mimiGirlChoices
	}
	return mimiCatChoices
}
func (p *mimiDesktopPet) triggerClip(id string, now time.Time) {
	bank := mimiMotionData.Load()
	if p.reduce || p.pressed || p.presence.obscured || bank == nil || bank.clips[id] == nil || !p.spriteStarted.IsZero() {
		return
	}
	if p.motionChoice != "" {
		if id != p.motionChoice {
			p.motionPending = id
		}
		return
	}
	oldMode := p.mode
	p.reactAt(petIdle, now)
	p.motionChoice, p.motionAtStart = id, now
	if oldMode != petIdle {
		p.idle.started = time.Time{}
	}
}
func (p *mimiDesktopPet) clearFullMotion() {
	p.motionChoice, p.motionPending = "", ""
	p.motionAtStart = time.Time{}
}
func mimiModeClip(mode int, girl bool) string {
	if !girl {
		switch mode {
		case petNap, petWake:
			return "catNap"
		case petStretch, petTea, petTidy:
			return "catStretch"
		case petIdle, petCarry:
			return ""
		default:
			return "catPerk"
		}
	}
	switch mode {
	case petNap, petWake:
		return "sleep"
	case petTea:
		return "tea"
	case petWatch:
		return "watch"
	case petNotebook, petInspectNote:
		return "read"
	case petChecklist, petTidy:
		return "write"
	case petListen, petEarGroom:
		return "listen"
	case petLookAround, petPerk:
		return "look"
	case petConfirmNote, petButlerBow:
		return "yes"
	case petFacePuzzled:
		return "think"
	case petFaceSurprised:
		return "no"
	case petStretch:
		return "sit"
	case petIdle, petCarry:
		return ""
	default:
		return "think"
	}
}
func mimiTickIndex(d time.Duration, n int) int {
	return min(n-1, int(max(0, d+time.Second/120)*60/time.Second))
}
func mimiClipDuration(c *mimiMotionClip) time.Duration {
	return time.Duration(len(c.frames)-1) * time.Second / 60
}
func (p *mimiDesktopPet) desktopActionLength() time.Duration {
	if b := mimiMotionData.Load(); b != nil {
		if c := b.clips[mimiModeClip(p.mode, p.spriteGirl)]; c != nil {
			return mimiClipDuration(c)
		}
	}
	return petActionLength(p.mode)
}
func (p *mimiDesktopPet) newMotionFrame(now time.Time, quiet, changing bool) (*mimiMotionClip, int) {
	b := mimiMotionData.Load()
	if b == nil || changing || p.reduce || p.pressed || p.dragging {
		return nil, 0
	}
	sec := func(id string, d time.Duration) (*mimiMotionClip, int) {
		if c := b.clips[id]; c != nil {
			return c, mimiTickIndex(d, len(c.frames))
		}
		return nil, 0
	}
	if !p.walk.started.IsZero() && p.spriteGirl {
		id := "right"
		if p.walk.to.X < p.walk.from.X {
			id = "left"
		}
		return sec(id, now.Sub(p.walk.started))
	}
	if p.motionChoice != "" {
		if c := b.clips[p.motionChoice]; c != nil && now.Sub(p.motionAtStart) <= mimiClipDuration(c) {
			return sec(p.motionChoice, now.Sub(p.motionAtStart))
		}
		next := p.motionPending
		p.clearFullMotion()
		if b.clips[next] != nil {
			p.motionChoice, p.motionAtStart = next, now
			return sec(next, 0)
		}
		p.deferIdle(now)
		return nil, 0
	}
	if id := mimiModeClip(p.mode, p.spriteGirl); id != "" {
		c := b.clips[id]
		if c == nil {
			return nil, 0
		}
		d := now.Sub(p.changed)
		if p.mode == petWake {
			d = max(0, mimiClipDuration(c)*2/3-d)
		}
		if p.mode == petNap {
			d = min(d, mimiClipDuration(c)*2/3)
		}
		return sec(id, d)
	}
	if p.mode != petIdle || !p.walk.pause.IsZero() || p.idle.started.IsZero() {
		return nil, 0
	}
	if quiet && p.motionCursor.clip == nil {
		return nil, 0
	}
	c := b.clips[mimiIdleClip(p.idle.index, p.spriteGirl)]
	if c == nil || now.Sub(p.idle.started) > mimiClipDuration(c) {
		return nil, 0
	}
	return sec(c.name, now.Sub(p.idle.started))
}

func mimiWalkCadence(t float64) float64 {
	u := max(0., min(1., (t-.20)/.60))
	const r = .13
	if u < r {
		return u * u / (2 * r * (1 - r))
	}
	if u > 1-r {
		return 1 - (1-u)*(1-u)/(2*r*(1-r))
	}
	return (u - r/2) / (1 - r)
}

// Native submission telemetry only, sampled during an explicit QA session.
type mimiMotionGauge struct {
	active             string
	last               time.Time
	gaps               []time.Duration
	skipped, submitted int
	tick               int
}

func (m *mimiMotionGauge) put(id string, i int, now time.Time) {
	if id == "" {
		m.last = time.Time{}
		m.active = ""
		return
	}
	if m.active == id && !m.last.IsZero() && i > m.tick {
		m.gaps = append(m.gaps, now.Sub(m.last))
		m.skipped += max(0, i-m.tick-1)
	}
	m.active, m.tick, m.last = id, i, now
	m.submitted++
}
func (m *mimiMotionGauge) p95() time.Duration {
	if len(m.gaps) == 0 {
		return 0
	}
	v := append([]time.Duration(nil), m.gaps...)
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	return v[(len(v)-1)*95/100]
}
