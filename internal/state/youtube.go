package state

import (
	"net/url"
	"strings"
)

const YouTubeWidgetID = "web_youtube"
const YouTubeHome = "https://m.youtube.com/"
const YouTubeSubscriptions = "https://www.youtube.com/feed/subscriptions"

func (c Config) Website(id string) WebTool {
	if id == YouTubeWidgetID {
		return WebTool{Name: "YouTube", URL: YouTubeHome, Icon: "play"}
	}
	return c.WebTools[id]
}

func (c Config) IsYouTubeWidget(id string) bool {
	if id == YouTubeWidgetID {
		return true
	}
	return WebNumber(id) > 0 && IsYouTubeAddress(c.Website(id).URL)
}

func IsYouTubeAddress(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch strings.ToLower(u.Host) {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be":
		return true
	}
	return false
}
