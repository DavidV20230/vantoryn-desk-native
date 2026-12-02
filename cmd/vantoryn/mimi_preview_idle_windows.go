//go:build windows

package main

import "time"

// A preview that waits for a person should still feel alive. The cue is
// driven by monotonic elapsed time and the actual desktop cat sprites.
func mimiBlackPreviewCue(age time.Duration) (string, time.Duration) {
	if age < 0 {
		return "", 0
	}
	age %= 14 * time.Second
	switch {
	case age >= 1050*time.Millisecond && age < 4450*time.Millisecond:
		return "catIdle", age - 1050*time.Millisecond
	case age >= 5350*time.Millisecond && age < 7900*time.Millisecond:
		return "catPerk", age - 5350*time.Millisecond
	case age >= 9600*time.Millisecond && age < 12900*time.Millisecond:
		return "catStretch", age - 9600*time.Millisecond
	default:
		return "", 0
	}
}
func mimiBlackPreviewFrame(age time.Duration, enabled bool) (*mimiMotionClip, int) {
	if !enabled {
		return nil, -1
	}
	bank := mimiMotionData.Load()
	if bank == nil {
		return nil, -1
	}
	id, at := mimiBlackPreviewCue(age)
	clip := bank.clips[id]
	if clip == nil || at >= mimiClipDuration(clip) {
		return nil, -1
	}
	return clip, mimiTickIndex(at, len(clip.frames))
}

var mimiPreviewStarted = time.Now()

func mimiCardPreviewFrame(now time.Time, idx int) (*mimiMotionClip, int) {
	// The picker is a still portrait. Do not loop the old C133 gestures
	// here after the desktop allowlist has removed them.
	return nil, -1
}
