package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"testing"
)

func TestTimedReminderAudioDistinctAndNormalized(t *testing.T) {
	seen := map[[32]byte]bool{}
	for _, kind := range []timedReminderKind{timedAlarm, timedFocus, timedBreak, timedLongBreak} {
		data := timedReminderWAV(kind)
		if len(data) < 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
			t.Fatalf("reminder %d has no valid WAV header", kind)
		}
		order := binary.LittleEndian
		if int(order.Uint32(data[4:8])) != len(data)-8 {
			t.Fatalf("reminder %d has malformed RIFF length", kind)
		}
		foundFormat, foundData := false, false
		for p := 12; p+8 <= len(data); {
			size := int(order.Uint32(data[p+4 : p+8]))
			start := p + 8
			end := start + size
			if size < 0 || end < start || end > len(data) {
				t.Fatalf("reminder %d corrupt chunk", kind)
			}
			switch string(data[p : p+4]) {
			case "fmt ":
				foundFormat = size >= 16 && order.Uint16(data[start:]) == 1 &&
					order.Uint16(data[start+2:]) == 1 && order.Uint32(data[start+4:]) == 22050 &&
					order.Uint16(data[start+14:]) == 16
			case "data":
				// 22,050 Hz mono 16 bit gives 44,100 bytes per second.
				peak, energy, onset := 0., 0., 0.
				if size < 44100/6 || size >= 44100*3 || size%2 != 0 {
					t.Fatalf("reminder %d outside the short-cue duration: %d bytes", kind, size)
				}
				for i := start; i < end; i += 2 {
					p := math.Abs(float64(int16(order.Uint16(data[i:]))) / 32768)
					peak = math.Max(peak, p)
					energy += p * p
					if i-start < 2200 {
						onset = math.Max(onset, p)
					}
				}
				rms := math.Sqrt(energy / float64(size/2))
				if peak < .70 || peak > .91 || rms < .095 || onset < .20 {
					t.Fatalf("reminder %d is quiet, late, or clipping: peak %.3f RMS %.3f onset %.3f", kind, peak, rms, onset)
				}
				t.Logf("reminder %d: peak %.3f RMS %.3f first 50 ms peak %.3f", kind, peak, rms, onset)
				foundData = energy > 0
			}
			p = end + size%2
		}
		if !foundFormat || !foundData {
			t.Fatalf("reminder %d format or audio data invalid", kind)
		}
		digest := sha256.Sum256(data)
		if seen[digest] {
			t.Fatalf("reminder %d repeats another sound", kind)
		}
		seen[digest] = true
	}
	if len(timedReminderWAV(99)) != 0 {
		t.Fatal("unknown timer should not choose audio")
	}
}

func TestTimedReminderAudioPolicy(t *testing.T) {
	if timedAudioPolicy("", false, false) != timedAudioDefault ||
		timedAudioPolicy("my.wav", false, false) != timedAudioCustom ||
		timedAudioPolicy("my.wav", true, false) != timedAudioMute ||
		timedAudioPolicy("my.wav", false, true) != timedAudioMute ||
		timedAudioPolicy("", false, true) != timedAudioMute ||
		focusReminderKind(false) != timedFocus || focusReminderKind(true) != timedBreak {
		t.Fatal("default, custom, mute, or focus phase behavior changed")
	}
}
