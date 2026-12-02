package state

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNoDummyWebsites(t *testing.T) {
	c := Defaults()
	if len(c.WebTools) != 0 {
		t.Fatalf("preloaded websites: %+v", c.WebTools)
	}
	if got := PickerOrder(c); got[len(got)-1] != "web_add" {
		t.Fatalf("new website action must be last: %v", got)
	}
	for _, id := range PickerOrder(c) {
		if IsWebID(id) && id != YouTubeWidgetID {
			t.Fatalf("unrequested website in picker: %s", id)
		}
	}
}
func TestExactlyOneWidgetPerUserSavedWebsite(t *testing.T) {
	c := Defaults()
	first, err := c.AddWebsite("OpenAI", "https://openai.com")
	if err != nil || first != "web1" {
		t.Fatalf("first %q: %v", first, err)
	}
	second, err := c.AddWebsite("參考站", "https://example.org")
	if err != nil || second != "web2" {
		t.Fatalf("second %q: %v", second, err)
	}
	want := []string{"web1", "web2"}
	if got := WebIDs(c); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	ordered := PickerOrder(c)
	if !reflect.DeepEqual(ordered[len(ordered)-3:], []string{"web1", "web2", "web_add"}) {
		t.Fatalf("last items %v", ordered)
	}
	if c.Widgets["web1"].Width != WebsiteComfortSize(c.WebTools["web1"].URL)[0] || c.Widgets["web1"].Height != WebsiteComfortSize(c.WebTools["web1"].URL)[1] {
		t.Fatal("bad default web bounds")
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	store := Store{Path: path, Config: c}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	restored, err := ReadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(WebIDs(restored), want) {
		t.Fatalf("lost saved websites %v", WebIDs(restored))
	}
}
func TestLegacyDummyWebsiteSlotsAreRemovedButCustomURLsKept(t *testing.T) {
	p := filepath.Join(t.TempDir(), "old.json")
	raw := `{"version":61,"webTools":{"web1":{"name":"網站工具 1","url":"https://www.google.com/"},"web2":{"name":"我的工具","url":"https://www.google.com/"},"web3":{"name":"網站工具 3","url":"https://example.com/"}}}`
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ReadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(WebIDs(c), []string{"web2", "web3"}) {
		t.Fatalf("unexpected migration: %v", WebIDs(c))
	}
	if _, exists := c.Widgets["web1"]; exists {
		t.Fatal("dummy window survived")
	}
}
func TestBadWebAddressesRejectedWithoutAddingWidgets(t *testing.T) {
	for _, u := range []string{"javascript:alert(1)", "file:///C:/config.json", "ftp://host", "https://example.com/ a", "https://user:pass@example.com", ""} {
		c := Defaults()
		if _, err := c.AddWebsite("", u); err == nil {
			t.Fatalf("accepted unsafe URL %q", u)
		}
		if len(c.WebTools) != 0 {
			t.Fatal("failed add changed settings")
		}
	}
}
func TestWeatherAndNewsAreSeparatePickerTools(t *testing.T) {
	c := Defaults()
	ids := PickerOrder(c)
	if WidgetTitle(c, "weather") != "天氣預報" || WidgetTitle(c, "news") != "新聞快訊" {
		t.Fatal("titles should be distinct")
	}
	foundWeather, foundNews := false, false
	for _, id := range ids {
		if id == "weather" {
			foundWeather = true
		}
		if id == "news" {
			foundNews = true
		}
	}
	if !foundWeather || !foundNews {
		t.Fatalf("both tools must be selectable: %v", ids)
	}
}

func TestOldAccidentalGoogleCardsAreDeleted(t *testing.T) {
	p := filepath.Join(t.TempDir(), "old.json")
	raw := `{"version":62,"webTools":{"web1":{"name":"Google","url":"https://www.google.com/"},"web2":{"name":"Google","url":"https://www.google.com/"},"web3":{"name":"我的網站","url":"https://www.google.com/"},"web4":{"name":"工作","url":"https://example.com/"}}}`
	if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ReadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(WebIDs(c), []string{"web3", "web4"}) {
		t.Fatalf("migration: %v", WebIDs(c))
	}
	if _, ok := c.Widgets["web1"]; ok {
		t.Fatal("phantom card widget survived")
	}
	// Migration must not erase a genuine website from the new version.
	newC := Defaults()
	id, err := newC.AddWebsite("Google", "https://www.google.com/")
	if err != nil {
		t.Fatal(err)
	}
	newC.Normalize()
	if len(WebIDs(newC)) != 1 || WebIDs(newC)[0] != id {
		t.Fatal("new explicitly added Google website removed")
	}
}
