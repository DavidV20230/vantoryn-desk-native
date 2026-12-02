package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestAuditedLocaleCatalogsMatchEmbeddedFiles(t *testing.T) {
	defer uiSetLanguage("zh-TW")
	for i, lang := range []string{"zh-CN", "en", "ja", "zh-TW"} {
		uiSetLanguage(lang)
		raw, err := bundledUILanguages.ReadFile("locales/" + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		file := map[string]string{}
		if err := json.Unmarshal(raw, &file); err != nil {
			t.Fatal(err)
		}
		for key, values := range uiAuditCatalog {
			want := key
			if i < len(values) {
				want = values[i]
			}
			if want == "" || file[key] != want || uiText(key) != want {
				t.Errorf("%s %q: embedded=%q, runtime=%q, want %q", lang, key, file[key], uiText(key), want)
			}
			// Compare exact width/type and escaped percent tokens; formatting
			// should never turn a real count into a Go's missing-argument marker.
			wantCodes := uiFormatCode.FindAllString(key, -1)
			if gotCodes := uiFormatCode.FindAllString(want, -1); !reflect.DeepEqual(gotCodes, wantCodes) {
				t.Errorf("%s %q: placeholders %v; want %v", lang, key, gotCodes, wantCodes)
			}
			if lang == "en" {
				for _, r := range want {
					if unicode.Is(unicode.Han, r) {
						t.Errorf("unexpected Han in English: %q", want)
						break
					}
				}
			}
		}
	}
}

func TestAuditedDynamicCopyKeepsUserAndSystemData(t *testing.T) {
	defer uiSetLanguage("zh-TW")
	c := state.Defaults()
	c.Todos = []state.Todo{{Title: "下一件待辦", Priority: true}, {Title: "書類を読む"}}
	for _, row := range []struct{ lang, tasks, diagnostic string }{
		{"zh-TW", "還有 2 項：★下一件待辦、書類を読む。", "無法匯入背景：path denied\n\nE_ACCESSDENIED"},
		{"zh-CN", "还有 2 项：★下一件待辦、書類を読む。", "无法导入背景：path denied\n\nE_ACCESSDENIED"},
		{"en", "2 remaining: ★下一件待辦, 書類を読む.", "Could not import wallpaper: path denied\n\nE_ACCESSDENIED"},
		{"ja", "残り 2 件：★下一件待辦、書類を読む。", "背景を取り込めませんでした：path denied\n\nE_ACCESSDENIED"},
	} {
		uiSetLanguage(row.lang)
		if got := mimiPendingTodos(c); got != row.tasks {
			t.Errorf("%s: %q != %q", row.lang, got, row.tasks)
		}
		if got := uiText("無法匯入背景：path denied\n\nE_ACCESSDENIED"); got != row.diagnostic {
			t.Errorf("%s: %q != %q", row.lang, got, row.diagnostic)
		}
	}
	uiSetLanguage("en")
	if got := mimiDaySummary(c, time.Now()); !strings.HasPrefix(got, "2 pending (1 starred) · ") {
		t.Errorf("English overview did not render the locale: %q", got)
	}
}
