package main

type timedReminderKind uint8

const (
	timedAlarm timedReminderKind = iota
	timedFocus
	timedBreak
	timedLongBreak
)

func timedReminderWAV(kind timedReminderKind) []byte {
	return exactThemedReminderWAV("ink", kind)
}

func focusReminderKind(onBreak bool) timedReminderKind {
	if onBreak {
		return timedBreak
	}
	return timedFocus
}

type timedAudioMode uint8

const (
	timedAudioMute timedAudioMode = iota
	timedAudioDefault
	timedAudioCustom
)

func timedAudioPolicy(path string, muted, quiet bool) timedAudioMode {
	if muted || quiet {
		return timedAudioMute
	}
	if path != "" {
		return timedAudioCustom
	}
	return timedAudioDefault
}
