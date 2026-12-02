package main

import "time"
import "github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"

var studioThemes = [...]struct{ key, label, backdrop string }{
	{"manga", "星環宇宙", "orbit"}, {"neon", "電子遊戲風｜霓虹連線", "circuit"},
	{"linen", "樸素風｜靜灰書桌", "linen"}, {"mochi", "可愛風｜莓果麻糬", "cloud"},
	{"prism", "稜鏡玻璃", "facets"}, {"tea", "抹茶和室", "tatami"}, {"ticket", "電影院票根", "marquee"},
	{"pixel", "像素電玩風｜掌機冒險", "pixels"},
	{"ink", "夜墨漫畫", "night"}, {"sakura", "櫻色放學", "sakura"},
	{"mecha", "電光機甲", "grid"}, {"print", "格鬥｜霓虹對決", "paper"},
	{"tankobon", "史萊姆農場｜彩虹牧場", "tankobon"},
	{"pageflip", "熱血漫畫風", "pageflip"}, {"ending", "動畫片尾", "ending"}, {"arcade", "街機迷宮", "arcade"},
	{"blockcraft", "Minecraft｜方塊野境", "blockcraft"},
	{"music", "音樂｜午夜唱片室", "music"},
	{"shop", "購物｜城市洋行", "shop"},
	{"rain", "雨天｜窗邊慢雨", "rain"},
}

const studioNewCount = 8

var studioBackdrops = [...]struct{ key, label string }{
	{"match", "隨主題自動搭配"}, {"tone", "書店小劇場"}, {"orbit", "群星軌道"}, {"circuit", "電玩連線場"}, {"cloud", "果園麵包店"}, {"pixels", "像素港町"}, {"night", "湖畔燈市"}, {"sakura", "花季小車站"}, {"grid", "藍電機庫"}, {"paper", "街頭對決"}, {"facets", "水晶天文台"}, {"tatami", "新綠抹茶室"}, {"marquee", "電影院票根"}, {"linen", "午後書桌"}, {"plain", "純色底"}, {"tankobon", "彩虹草坡"}, {"pageflip", "紙飛機三格"}, {"ending", "晚霞末班車"}, {"arcade", "霓虹迷宮"},
	{"blockcraft", "方塊河谷"},
	{"music", "夜間黑膠"},
	{"shop", "緋紅櫥窗"},
	{"rain", "雨窗暖燈"},
}

func studioThemeName(key string) string {
	for _, v := range studioThemes {
		if key == v.key {
			return v.label
		}
	}
	return "夜墨漫畫"
}
func studioWallpaper(c state.Config, id string) (pattern, path string) {
	if id != "" && c.Widgets[id].BackgroundPath != "" {
		return "", c.Widgets[id].BackgroundPath
	}
	switch c.ComicBackdrop {
	case "plain":
		return "", "none"
	case "match", "classic":
		for _, v := range studioThemes {
			if v.key == c.ComicTheme {
				return v.backdrop, "none"
			}
		}
		return "", "none"
	case "night", "sakura", "grid", "paper", "tone", "orbit", "circuit", "cloud", "pixels", "facets", "tatami", "marquee", "linen", "tankobon", "pageflip", "ending", "arcade", "blockcraft", "music", "shop", "rain":
		return c.ComicBackdrop, "none"
	default:
		return "", c.BackgroundPath
	}
}

func mimiPose(now, react time.Time, animate bool) int {
	if !animate {
		return 0
	}
	d := now.Sub(react)
	if !react.IsZero() && d >= 0 && d < 720*time.Millisecond {
		if d < 180*time.Millisecond {
			return 3
		}
		if d < 410*time.Millisecond {
			return 2
		}
		return 1
	}
	if now.UnixMilli()%4200 < 290 {
		return 4
	}
	return 0
}

// A preset is a complete look. Keep the imported photo path and explicit
// per-widget overrides; only select the preset's own shared artwork.
func applyStudioPreset(c *state.Config, key string) {
	c.ComicTheme = key
	c.ComicBackdrop = "match"
}

func applyStudioButtonPreset(c *state.Config, key string) {
	// Freeze a matched background at the image already on screen.
	// Otherwise changing a button theme would secretly switch the image.
	if c.ComicBackdrop == "match" {
		pattern, path := studioWallpaper(*c, "")
		if pattern == "" && path == "none" {
			pattern = "plain"
		}
		c.ComicBackdrop = pattern
	}
	c.ComicTheme = key
}
