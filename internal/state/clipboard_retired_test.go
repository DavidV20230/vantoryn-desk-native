package state

import "testing"

func TestRetiredClipboardWidgetCannotComeBackFromOldPreferences(t *testing.T) {
	c := Defaults()
	c.Widgets["controller"] = WidgetConfig{ID: "controller", Visible: true}
	c.Normalize()
	if _, ok := c.Widgets["controller"]; ok {
		t.Fatal("old clipboard layout survived migration")
	}
	if _, ok := WidgetTitles["controller"]; ok {
		t.Fatal("clipboard still visible as a widget")
	}
	if _, ok := c.Widgets["crypto"]; !ok {
		t.Fatal("crypto widget unintentionally removed")
	}
}
