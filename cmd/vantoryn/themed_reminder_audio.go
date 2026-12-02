package main

import (
	"embed"
	"sync"
)

// The score bank is pre-rendered for immediate playback. Only used cues
// are read into writable process-lifetime memory for asynchronous WinMM.
//
//go:embed reminder_audio/themes/*/*.wav
var bundledThemeReminderWAVs embed.FS

var themedReminderNames = [...]string{"alarm", "focus", "break", "long-break"}

type themedReminderKey struct {
	theme string
	kind  timedReminderKind
}

var themedReminderCache sync.Map // comparable themedReminderKey -> []byte

func normalizeReminderAudioTheme(theme string) string {
	for _, item := range studioThemes {
		if item.key == theme {
			return theme
		}
	}
	return "ink"
}

func exactThemedReminderWAV(theme string, kind timedReminderKind) []byte {
	if int(kind) >= len(themedReminderNames) {
		return nil
	}
	k := themedReminderKey{theme, kind}
	if v, ok := themedReminderCache.Load(k); ok {
		return v.([]byte)
	}
	data, err := bundledThemeReminderWAVs.ReadFile("reminder_audio/themes/" + theme + "/" + themedReminderNames[kind] + ".wav")
	if err != nil || len(data) < 44 {
		return nil
	}
	wav, _ := themedReminderCache.LoadOrStore(k, data)
	return wav.([]byte)
}

func themedReminderWAV(theme string, kind timedReminderKind) []byte {
	theme = normalizeReminderAudioTheme(theme)
	if data := exactThemedReminderWAV(theme, kind); len(data) > 0 {
		return data
	}
	if theme != "ink" {
		if data := exactThemedReminderWAV("ink", kind); len(data) > 0 {
			return data
		}
	}
	return timedReminderWAV(kind)
}
