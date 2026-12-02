package main

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

type youtubeToolbar struct {
	home, reload, account, field, submit pickerRect
	body                                 webViewport
}

func youtubeLayout(w, h int) youtubeToolbar {
	g := youtubeToolbar{
		home: pickerRect{13, 64, 58, 30}, reload: pickerRect{76, 64, 31, 30},
		account: pickerRect{w - 153, 64, 140, 30},
	}
	y, x, end, top := 64, 114, w-159, 101
	if w < 584 {
		y, x, end, top = 100, 13, w-13, 137
	}
	g.field = pickerRect{x, y, max(1, end-x-68), 30}
	g.submit = pickerRect{end - 63, y, 63, 30}
	g.body = webViewport{Left: 12, Top: top, Right: w - 12, Bottom: h - 10}
	return g
}

var youtubeVideoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

func youtubeAddress(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		host := strings.ToLower(strings.SplitN(raw, "/", 2)[0])
		switch host {
		case "youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be":
			raw = "https://" + raw
		}
	}
	if !state.IsYouTubeAddress(raw) {
		return "", false
	}
	input, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	u := &url.URL{Scheme: "https", Host: "m.youtube.com", Path: input.Path}
	if u.Path == "" {
		u.Path = "/"
	}
	values := input.Query()
	if strings.EqualFold(input.Host, "youtu.be") {
		v := strings.Trim(input.Path, "/")
		if !youtubeVideoID.MatchString(v) {
			return "", false
		}
		u.Path = "/watch"
		values.Set("v", v)
	}
	if parts := strings.Split(strings.Trim(u.Path, "/"), "/"); len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "live" || parts[0] == "embed") {
		if !youtubeVideoID.MatchString(parts[1]) {
			return "", false
		}
		u.Path = "/watch"
		values.Set("v", parts[1])
	}
	switch {
	case u.Path == "/", u.Path == "/watch", u.Path == "/results", u.Path == "/playlist",
		u.Path == "/feed/trending", u.Path == "/feed/explore", strings.HasPrefix(u.Path, "/@"),
		strings.HasPrefix(u.Path, "/channel/"), strings.HasPrefix(u.Path, "/c/"), strings.HasPrefix(u.Path, "/user/"):
	default:
		return "", false
	}
	if u.Path == "/watch" && !youtubeVideoID.MatchString(values.Get("v")) {
		return "", false
	}
	safe := url.Values{}
	for _, key := range []string{"v", "list", "index", "t", "start", "search_query"} {
		if value := values.Get(key); value != "" && len(value) <= 512 {
			safe.Set(key, value)
		}
	}
	u.RawQuery = safe.Encode()
	return u.String(), true
}

func youtubeInputDestination(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 512 {
		return "", false
	}
	if dest, ok := youtubeAddress(raw); ok {
		return dest, true
	}
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "//") || !strings.ContainsAny(raw, " \t") && strings.Contains(raw, "/") {
		return "", false
	}
	return "https://m.youtube.com/results?" + url.Values{"search_query": {raw}}.Encode(), true
}

const youtubePlayerHost = "vantoryndesk.example"

func youtubePlayerDestination(raw, language string) (string, bool) {
	canonical, ok := youtubeAddress(raw)
	if !ok {
		return "", false
	}
	u, err := url.Parse(canonical)
	if err != nil || (u.Path != "/watch" && u.Path != "/playlist") {
		return "", false
	}
	source, q := u.Query(), url.Values{}
	if id := source.Get("v"); u.Path == "/watch" && youtubeVideoID.MatchString(id) {
		q.Set("v", id)
	}
	if playlist := source.Get("list"); youtubePlaylistID.MatchString(playlist) {
		q.Set("list", playlist)
	}
	if q.Get("v") == "" && q.Get("list") == "" {
		return "", false
	}
	start := source.Get("start")
	if start == "" {
		start = source.Get("t")
	}
	if secs, err := strconv.Atoi(strings.TrimSuffix(start, "s")); err == nil && secs > 0 && secs <= 86400 {
		q.Set("start", strconv.Itoa(secs))
	} else if d, err := time.ParseDuration(start); err == nil && d >= time.Second && d <= 24*time.Hour {
		q.Set("start", strconv.Itoa(int(d/time.Second)))
	}
	switch strings.ToLower(language) {
	case "zh-tw", "zh-hant":
		q.Set("lang", "zh-Hant")
	case "zh-cn", "zh-hans":
		q.Set("lang", "zh-Hans")
	case "ja", "ja-jp":
		q.Set("lang", "ja")
	default:
		q.Set("lang", "en")
	}
	return (&url.URL{Scheme: "https", Host: youtubePlayerHost, Path: "/index.html", RawQuery: q.Encode()}).String(), true
}

var youtubePlaylistID = regexp.MustCompile("^[A-Za-z0-9_-]{2,150}$")
