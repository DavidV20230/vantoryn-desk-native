package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotCopyIsIndependentOfStore(t *testing.T) {
	s := &Store{Config: Defaults()}
	s.Config.CalendarEvents = map[string]string{"2026-11-18": "重要"}
	s.Config.Todos = []Todo{{Title: "A"}}
	s.Config.Alarms = []Alarm{{Time: "07:30"}}
	a := s.Snapshot()
	a.Widgets["focus"] = WidgetConfig{ID: "focus", Visible: false}
	a.CalendarEvents["2026-11-18"] = "changed"
	a.Todos[0].Title = "changed"
	a.Alarms[0].Time = "changed"
	a.WebTools["web1"] = WebTool{Name: "changed"}
	b := s.Snapshot()
	if !b.Widgets["focus"].Visible || b.CalendarEvents["2026-11-18"] != "重要" || b.Todos[0].Title != "A" || b.Alarms[0].Time != "07:30" || len(b.WebTools) != 0 {
		t.Fatal("snapshot mutated live configuration")
	}
}

func TestWebsiteIconPersistsAndOldSitesStillLoad(t *testing.T) {
	c := Defaults()
	id, err := c.AddWebsiteWithIcon("影片", "https://example.com", "play")
	if err != nil || c.WebTools[id].Icon != "play" {
		t.Fatalf("icon creation: %v %+v", err, c.WebTools[id])
	}
	id2, err := c.AddWebsite("舊網站", "https://example.org")
	if err != nil || c.WebTools[id2].Icon != "web" {
		t.Fatalf("default icon: %v %+v", err, c.WebTools[id2])
	}
}

func TestSaveKeepsValidBackupWhenPrimaryIsDamaged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	backup := Defaults()
	backup.BackgroundPath = "wallpaper.png"
	good, err := json.Marshal(backup)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".bak", good, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	s := &Store{Path: path, Config: backup}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	recovered, err := ReadJSON(path + ".bak")
	if err != nil || recovered.BackgroundPath != "wallpaper.png" {
		t.Fatalf("backup was overwritten: %v", err)
	}
}
