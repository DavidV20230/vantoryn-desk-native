package main

import (
	"testing"
	"time"
)

func TestMimiLiveRigStates(t *testing.T) {
	now := time.UnixMilli(6850)
	m := mimiLivePose(now, now.Add(-5*time.Second), mimiIdle, 0, true)
	if m.lift >= 0 || m.blink < 1 {
		t.Fatalf("idle note glance: %+v", m)
	}
	if m = mimiLivePose(time.UnixMilli(4360), now, mimiIdle, 0, true); m.blink < 3 {
		t.Fatalf("idle blink: %+v", m)
	}
	if m = mimiLivePose(now, now.Add(-450*time.Millisecond), mimiHappy, 0, true); m.spark != 1 || m.mouth < 1 || m.lift < 3 {
		t.Fatalf("greeting: %+v", m)
	}
	if m = mimiLivePose(now, now.Add(-300*time.Millisecond), mimiSpeaking, 0, true); m.mouth < 1 {
		t.Fatalf("speech: %+v", m)
	}
	if m = mimiLivePose(now, now, mimiSpeaking, 2, false); m != (mimiMotion{}) {
		t.Fatalf("reduced motion: %+v", m)
	}
}
func TestMimiConversationalIntents(t *testing.T) {
	for _, tc := range []struct{ raw, kind, arg string }{
		{"咪咪，待辦還有什麼？", "list", ""},
		{"咪咪，記一下 明天要拍封面！", "note", "明天要拍封面！"},
		{"咪咪，可以幫我專注個 25 分鐘嗎", "focus", ""},
		{"把澆花加到待辦", "todo", "澆花"},
		{"咪咪，還剩多久？", "remaining", ""},
		{"謝啦～", "thanks", ""},
		{"開啟 PowerShell", "bad", ""},
	} {
		s, k := mimiConversational(tc.raw, 60)
		a, e := parseMimiAction(s)
		if k != "" {
			if k != tc.kind {
				t.Errorf("%q -> %q", tc.raw, k)
			}
			continue
		}
		if tc.kind == "bad" {
			if e == nil {
				t.Errorf("unexpected success: %q", tc.raw)
			}
			continue
		}
		if e != nil || a.kind != tc.kind || a.arg != tc.arg {
			t.Errorf("%q -> %+v %v", tc.raw, a, e)
		}
	}
}
