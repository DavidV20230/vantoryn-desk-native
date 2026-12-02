package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"strings"
	"testing"
)

func TestMimiWidgetGuideEntry(t *testing.T) {
	savedChoices, savedTimer := petDlg.choices, petDlg.awaitingTimer
	t.Cleanup(func() { petDlg.choices, petDlg.awaitingTimer = savedChoices, savedTimer })
	petDlg.choices, petDlg.awaitingTimer = nil, false
	a := &Application{store: &state.Store{Config: state.Defaults()}, handles: map[string]uintptr{}}
	expected := mimiWidgetGuide["cleaner"].text()
	reply := a.answerMimiChat("自動清理怎麼用")
	if !strings.Contains(reply, expected) || len(petDlg.choices) != 1 || petDlg.choices[0] != "cleaner" || len(a.handles) != 0 {
		t.Fatalf("guide must explain and offer the tool without opening it: %q %v", reply, petDlg.choices)
	}
	reply = a.answerMimiChat("天氣和股票怎麼用")
	if len(petDlg.choices) != 0 || len(a.handles) != 0 || reply == "" {
		t.Fatalf("ambiguous help must not open a tool: %q", reply)
	}
}
