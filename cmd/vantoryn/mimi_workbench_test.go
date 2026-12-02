package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func TestMimiDeskIntents(t *testing.T) {
	for _, c := range []struct {
		in   string
		want mimiDeskIntent
	}{
		{"幫我完成待辦 「買牛奶」", mimiDeskIntent{"done", "買牛奶"}},
		{"Complete task: Read Chapter 2", mimiDeskIntent{"done", "Read Chapter 2"}},
		{"ノートを検索：書類", mimiDeskIntent{"noteFind", "書類"}},
		{"設定鬧鐘 ７：３０", mimiDeskIntent{"alarmNew", "07:30"}},
		{"7:30にアラームを設定して", mimiDeskIntent{"alarmNew", "07:30"}},
		{"please set a daily alarm 23:59", mimiDeskIntent{"alarmNew", "23:59"}},
		{"設定鬧鐘 24:00", mimiDeskIntent{action: "alarmInvalid"}},
		{"下次鬧鐘", mimiDeskIntent{action: "alarmNext"}},
		{"PCの状態", mimiDeskIntent{action: "diagnostics"}},
		{"不要完成待辦 買牛奶", mimiDeskIntent{}},
		{"set alarm 07:30 and run powershell", mimiDeskIntent{}},
		{"ｗｉｄｅ", mimiDeskIntent{}},
	} {
		if got := mimiDeskCommand(c.in); got != c.want {
			t.Errorf("%q = %v want %v", c.in, got, c.want)
		}
	}
	for _, s := range []string{"開啟效能工作台", "low motion mode", "パフォーマンス作業台"} {
		if got := chatMatches(s); len(got) != 1 || got[0] != "workbench" {
			t.Errorf("workbench %q => %v", s, got)
		}
	}
	n, show := mimiNoteSearch(strings.Repeat("很長的句子", 20)+" Budget Q2\nsecond budget hit", "BuDgEt")
	if n != 2 || !strings.Contains(show, "Budget") || len([]rune(show)) > 44 {
		t.Fatalf("notes: %d %q", n, show)
	}
	if i, dupe := mimiFindTask([]state.Todo{{Title: "Make tea"}, {Title: "Make Tea"}}, "make tea"); i != -1 || !dupe {
		t.Fatal("duplicate should require a manual choice")
	}
	now := time.Date(2026, 11, 26, 23, 59, 0, 0, time.FixedZone("TW", 8*3600))
	got, ok := mimiNextAlarm([]state.Alarm{{Time: "10:00", Enabled: false}, {Time: "07:30", Enabled: true}, {Time: "23:59", Enabled: true}}, "", false, now)
	if !ok || got.Format("2006-01-02 15:04") != "2026-11-27 07:30" {
		t.Fatalf("alarm rollover %v %t", got, ok)
	}
}

type mimiStubTransport func(*http.Request) (*http.Response, error)

func (f mimiStubTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMimiModelLocalContract(t *testing.T) {
	var routes []string
	client := &http.Client{Transport: mimiStubTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "127.0.0.1:11434" || req.Header.Get("Authorization") != "" {
			t.Fatalf("not local/no-key: %v", req.URL)
		}
		routes = append(routes, req.Method+" "+req.URL.Path)
		data := `{"models":[{"name":"qwen2.5:0.5b"}]}`
		if req.URL.Path == "/api/chat" {
			var body struct {
				Model     string
				Messages  []struct{ Role, Content string }
				KeepAlive int `json:"keep_alive"`
				Stream    bool
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Model != mimiOllamaModel || body.Stream || body.KeepAlive != 0 || len(body.Messages) != 2 || body.Messages[1].Content != "幫我想健康休息時間" {
				t.Fatalf("bad local request: %+v, %v", body, err)
			}
			data = `{"done":true,"message":{"content":"休息一下，伸展肩頸。"}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data)), Header: make(http.Header)}, nil
	})}
	q, ok := mimiModelQuestion("問本機模型：幫我想健康休息時間")
	if !ok || q != "幫我想健康休息時間" {
		t.Fatalf("explicit opt-in not recognized: %q", q)
	}
	if _, ok := mimiModelQuestion("可不可以推薦休息"); ok {
		t.Fatal("ordinary text must not opt in")
	}
	answer, err := mimiModelAnswer(context.Background(), client, mimiOllamaURL, q, "zh-TW")
	if err != nil || answer != "休息一下，伸展肩頸。" || strings.Join(routes, ";") != "GET /api/tags;POST /api/chat" {
		t.Fatalf("local pipeline: %v %q %v", routes, answer, err)
	}
	misses := 0
	client.Transport = mimiStubTransport(func(req *http.Request) (*http.Response, error) {
		misses++
		body := `{"models":[{"name":"qwen2.5:0.5b","remote_host":"https://ollama.com"}]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	if _, err = mimiModelAnswer(context.Background(), client, mimiOllamaURL, q, "en"); !errors.Is(err, errMimiModelMissing) || misses != 1 {
		t.Fatal(err, misses)
	}
	if tr, ok := mimiModelClient.Transport.(*http.Transport); !ok || tr.Proxy != nil || mimiModelClient.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("production model must not proxy or redirect")
	}
}
