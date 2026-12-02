package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"testing"
)

func TestEveryStudioThemeHasFourAudibleLicensedCues(t *testing.T) {
	kinds := []timedReminderKind{timedAlarm, timedFocus, timedBreak, timedLongBreak}
	all := map[[32]byte]string{}
	durations := map[int]bool{}
	var minRMS, minOnset, maxPeak float64 = 1, 1, 0
	for _, theme := range studioThemes {
		for _, kind := range kinds {
			wav := exactThemedReminderWAV(theme.key, kind)
			if len(wav) < 44 || string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" || string(wav[36:40]) != "data" {
				t.Fatalf("%s/%d missing PCM", theme.key, kind)
			}
			hdr := binary.LittleEndian
			bytes := len(wav) - 44
			if int(hdr.Uint32(wav[4:8])) != len(wav)-8 || int(hdr.Uint32(wav[40:44])) != bytes || hdr.Uint16(wav[20:22]) != 1 || hdr.Uint16(wav[22:24]) != 1 || hdr.Uint32(wav[24:28]) != 22050 || hdr.Uint16(wav[34:36]) != 16 || bytes%2 != 0 {
				t.Fatalf("%s/%d malformed PCM", theme.key, kind)
			}
			ms := bytes * 1000 / 44100
			if ms < 170 || ms > 3000 || kind == timedAlarm && ms < 600 {
				t.Fatalf("%s/%d cue %d ms outside target", theme.key, kind, ms)
			}
			durations[ms] = true
			peak, power, onset := 0., 0., 0.
			// Alarms must speak in 50 ms; gentle focus/break cues can bloom over 100 ms.
			attackBytes := 4400
			if kind == timedAlarm {
				attackBytes = 2200
			}
			for i := 44; i < len(wav); i += 2 {
				v := math.Abs(float64(int16(hdr.Uint16(wav[i:]))) / 32768)
				peak = math.Max(peak, v)
				power += v * v
				if i-44 < attackBytes {
					onset = math.Max(onset, v)
				}
			}
			rms := math.Sqrt(power / float64(bytes/2))
			if peak < .70 || peak > .91 || rms < .095 || onset < .20 || kind == timedAlarm && peak < .84 {
				t.Errorf("%s/%d: peak %.3f RMS %.3f onset %.3f", theme.key, kind, peak, rms, onset)
			}
			minRMS = math.Min(minRMS, rms)
			minOnset = math.Min(minOnset, onset)
			maxPeak = math.Max(maxPeak, peak)
			d := sha256.Sum256(wav)
			key := theme.key + "/" + themedReminderNames[kind]
			if old, ok := all[d]; ok {
				t.Fatalf("same cue %s and %s", old, key)
			}
			all[d] = key
			got := themedReminderWAV(theme.key, kind)
			if len(got) != len(wav) || &got[0] != &wav[0] {
				t.Fatalf("unretained or wrong theme cue %s", key)
			}
		}
	}
	t.Logf("%d licensed WAVs; %d durations; max peak %.3f, min RMS %.3f, min early attack peak %.3f", len(all), len(durations), maxPeak, minRMS, minOnset)
	if len(all) != len(studioThemes)*4 || len(durations) < 30 {
		t.Fatal("incomplete licensed cue bank")
	}
	for _, kind := range kinds {
		got, want := themedReminderWAV("../not-a-theme", kind), exactThemedReminderWAV("ink", kind)
		if &got[0] != &want[0] {
			t.Fatal("unknown theme does not fall back to ink")
		}
	}
	if themedReminderWAV("ink", 255) != nil {
		t.Fatal("out of range kind")
	}
}
