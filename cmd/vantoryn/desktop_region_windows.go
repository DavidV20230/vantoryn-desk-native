//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/news"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/weather"
)

var getUserGeoName = kernel32.NewProc("GetUserDefaultGeoName")
var getSystemUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

// Windows geographical region is independent of the app's chosen language.
// Do not infer a home country from the current language or use IP location.
var desktopRegion = readDesktopRegion()

func readDesktopRegion() string {
	if getUserGeoName.Find() != nil {
		return ""
	}
	var region [16]uint16
	if n, _, _ := getUserGeoName.Call(uintptr(unsafe.Pointer(&region[0])), uintptr(len(region))); n == 0 {
		return ""
	}
	return normalizeDesktopRegion(syscall.UTF16ToString(region[:]))
}

func normalizeDesktopRegion(raw string) string {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[1] >= 'A' && s[1] <= 'Z' && s != "XX" && s != "ZZ" {
		return s
	}
	return ""
}

// Win32 LANGIDs: retain the supported local UI; use English where the
// customer's Windows display language is not shipped by this app.
func regionStarterLanguage(langID uint16) string {
	switch langID {
	case 0x0404, 0x0c04, 0x1404, 0x7c04:
		return "zh-TW"
	case 0x0804, 0x1004, 0x0004:
		return "zh-CN"
	}
	if langID&0x03ff == 0x11 {
		return "ja"
	}
	return "en"
}
func applyDesktopDefaults(c *state.Config) {
	id, _, _ := getSystemUILanguage.Call()
	applyFirstRunRegion(c, desktopRegion, uint16(id))
	c.ComicBackdrop = "match"
	c.WelcomeGuidePending = true
	guideFreshSelection(c)
}
func applyFirstRunRegion(c *state.Config, region string, langID uint16) {
	c.Language = regionStarterLanguage(langID)
	if region == "TW" {
		return
	}
	c.WeatherQuery = weather.InitialQuery(region)
	c.NewsQuery = news.Headlines
	c.StockSymbols, c.SelectedStockSymbol = "AAPL:NASDAQ, MSFT:NASDAQ, NVDA:NASDAQ", "AAPL:NASDAQ"
	c.MarketSymbols = "SPX, IXIC, N225"
	if region == "JP" {
		c.StockSymbols, c.SelectedStockSymbol = "7203:TSE, AAPL:NASDAQ, MSFT:NASDAQ", "7203:TSE"
		c.MarketSymbols = "N225, SPX, IXIC"
	}
	if news.SupportsRegion(region) {
		c.NewsRegion = region
	}
}

func chooseExtraNewsRegion(hwnd uintptr, pt POINT, current string) string {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return ""
	}
	defer pDestroyMenu.Call(menu)
	for i, code := range newsExtraRegionCodes {
		flags := uintptr(MF_STRING)
		if code == current {
			flags |= 8
		}
		label := newsRegionName(code) + " · " + code
		pAppendMenu.Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(str(label))))
	}
	pStudioClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	selected := themedPopup(menu, TPM_LEFTALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON, pt, hwnd, "news")
	if selected < 1 || selected > uintptr(len(newsExtraRegionCodes)) {
		return ""
	}
	return newsExtraRegionCodes[selected-1]
}
