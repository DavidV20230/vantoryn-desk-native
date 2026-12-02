package state

import "testing"

func TestGamingEdgeMigrationIsStable(t *testing.T) {
	for _, edge := range []string{"left", "right", "top", "bottom"} {
		c := Defaults()
		w := c.Widgets["gaming"]
		w.Width, w.Height, w.Compact, w.EdgeDock = 442, 520, false, edge
		c.Widgets["gaming"] = w
		c.Normalize()
		w = c.Widgets["gaming"]
		if !w.Compact || w.EdgeDock != "" || w.Height != 128 || w.Width != 350 || w.NormalWidth != 442 || w.NormalHeight != 520 {
			t.Fatal(edge, w)
		}
		c.Normalize()
		if c.Widgets["gaming"] != w {
			t.Fatal("normalizing reopened HUD changes geometry")
		}
	}
}
