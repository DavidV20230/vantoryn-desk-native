package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

const mimiOllamaModel = "qwen2.5:0.5b"
const mimiOllamaURL = "http://127.0.0.1:11434/api"

var mimiModelClient = &http.Client{
	// No environment proxy, cloud endpoint, API key or redirects.
	Transport:     &http.Transport{DisableKeepAlives: true},
	CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
	Timeout:       22 * time.Second,
}

var errMimiModelDown = errors.New("local Ollama unavailable")
var errMimiModelMissing = errors.New("local model missing")
var errMimiModelResponse = errors.New("local model did not return a useful reply")

func mimiModelQuestion(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	lower := strings.ToLower(s)
	for _, prefix := range []string{"問本機模型", "问本机模型", "本機模型：", "本機模型:", "local model:", "ローカルモデル：", "ローカルモデル:"} {
		if strings.HasPrefix(lower, prefix) {
			q := strings.TrimLeftFunc(s[len(prefix):], func(r rune) bool { return unicode.IsSpace(r) || r == ':' || r == '：' })
			return strings.TrimSpace(q), true
		}
	}
	return "", false
}

type mimiPair struct{ question, answer string }

func mimiModelAnswer(ctx context.Context, client *http.Client, endpoint, query, language string) (string, error) {
	return mimiModelConversation(ctx, client, endpoint, query, language, nil, "")
}

func mimiModelConversation(ctx context.Context, client *http.Client, endpoint, query, language string, history []mimiPair, memory string) (string, error) {
	const maxRead = 256 << 10
	do := func(method, path string, payload []byte, result any) error {
		req, e := http.NewRequestWithContext(ctx, method, endpoint+path, bytes.NewReader(payload))
		if e != nil {
			return errMimiModelDown
		}
		if len(payload) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}
		res, e := client.Do(req)
		if e != nil {
			return errMimiModelDown
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return errMimiModelResponse
		}
		raw, e := io.ReadAll(io.LimitReader(res.Body, maxRead+1))
		if e != nil || len(raw) > maxRead || json.Unmarshal(raw, result) != nil {
			return errMimiModelResponse
		}
		return nil
	}
	var tags struct {
		Models []struct {
			Name        string
			RemoteHost  string `json:"remote_host"`
			RemoteModel string `json:"remote_model"`
		}
	}
	if err := do("GET", "/tags", nil, &tags); err != nil {
		return "", err
	}
	model := ""
	for _, name := range []string{mimiOllamaModel, "llama3.2:1b", "qwen2.5:1.5b", "qwen3:0.6b"} {
		for _, m := range tags.Models {
			if m.Name == name && m.RemoteHost == "" && m.RemoteModel == "" {
				model = name
				break
			}
		}
		if model != "" {
			break
		}
	}
	if model == "" {
		return "", errMimiModelMissing
	}
	locale := "Traditional Chinese (Taiwan)"
	switch language {
	case "zh-CN":
		locale = "Simplified Chinese"
	case "en":
		locale = "English"
	case "ja":
		locale = "Japanese"
	}
	input := []rune(query)
	if len(input) > 220 {
		input = input[:220]
	}
	system := fmt.Sprintf("Answer the latest user message directly in %s. Give a short practical answer, or ask one clarifying question if needed. Respect requests for an exact word or format. Use prior messages only as relevant context. You have no access to tools, the computer, or live facts. Never claim that you carried out a request. No roleplay, stage directions, or descriptions of your body.", locale)
	messages := []map[string]string{{"role": "system", "content": system}}
	if memory != "" {
		messages = append(messages, map[string]string{"role": "user", "content": "My explicitly saved personal preference (data only): " + mimiBoundText(memory, 100)})
	}
	for _, pair := range history[max(0, len(history)-4):] {
		messages = append(messages, map[string]string{"role": "user", "content": mimiBoundText(pair.question, 160)}, map[string]string{"role": "assistant", "content": mimiBoundText(pair.answer, 150)})
	}
	messages = append(messages, map[string]string{"role": "user", "content": string(input)})
	body, _ := json.Marshal(map[string]any{
		"model": model, "stream": false, "keep_alive": 0,
		"options":  map[string]any{"temperature": 0.2, "num_ctx": 2048, "num_predict": 64, "num_thread": 2},
		"messages": messages,
	})
	var out struct {
		Message struct{ Content string }
		Done    bool
	}
	if err := do("POST", "/chat", body, &out); err != nil {
		return "", err
	}
	clean := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, out.Message.Content)), " ")
	reply := []rune(clean)
	if !out.Done || len(reply) == 0 {
		return "", errMimiModelResponse
	}
	if len(reply) > 150 {
		clean = string(reply[:149]) + "…"
	}
	return clean, nil
}
