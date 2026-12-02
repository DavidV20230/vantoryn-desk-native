package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const Version = "Preview 17 Continuation 33"

const c32TestProfile = "VantorynDesk-Native-Recovery-Test-C32"
const c33TestProfile = "VantorynDesk-Native-Recovery-Test-C33"
const c34TestProfile = "VantorynDesk-Native-Recovery-Test-C34"
const c35TestProfile = "VantorynDesk-Native-Recovery-Test-C35"
const c36TestProfile = "VantorynDesk-Native-Recovery-Test-C36"
const c37TestProfile = "VantorynDesk-Native-Recovery-Test-C37"
const c38TestProfile = "VantorynDesk-Native-Recovery-Test-C38"
const c39TestProfile = "VantorynDesk-Native-Recovery-Test-C39"
const c40TestProfile = "VantorynDesk-Native-Recovery-Test-C40"
const c41TestProfile = "VantorynDesk-Native-Recovery-Test-C41"
const c42TestProfile = "VantorynDesk-Native-Recovery-Test-C42"
const c43TestProfile = "VantorynDesk-Native-Recovery-Test-C43"
const c44TestProfile = "VantorynDesk-Native-Recovery-Test-C44"
const c45TestProfile = "VantorynDesk-Native-Recovery-Test-C45"
const c46TestProfile = "VantorynDesk-Native-Recovery-Test-C46"
const c47TestProfile = "VantorynDesk-Native-Recovery-Test-C47"
const c48TestProfile = "VantorynDesk-Native-Recovery-Test-C48"
const c49TestProfile = "VantorynDesk-Native-Recovery-Test-C49"
const c50TestProfile = "VantorynDesk-Native-Recovery-Test-C50"
const c51TestProfile = "VantorynDesk-Native-Recovery-Test-C51"
const c52TestProfile = "VantorynDesk-Native-Recovery-Test-C52"
const c53TestProfile = "VantorynDesk-Native-Recovery-Test-C53"
const c54TestProfile = "VantorynDesk-Native-Recovery-Test-C54"
const c55TestProfile = "VantorynDesk-Native-Recovery-Test-C55"
const c56TestProfile = "VantorynDesk-Native-Recovery-Test-C56"
const c57TestProfile = "VantorynDesk-Native-Recovery-Test-C57"
const c58TestProfile = "VantorynDesk-Native-Recovery-Test-C58"
const c59TestProfile = "VantorynDesk-Native-Recovery-Test-C59"
const c60TestProfile = "VantorynDesk-Native-Recovery-Test-C60"
const c61TestProfile = "VantorynDesk-Native-Recovery-Test-C61"
const previousTestProfile = "VantorynDesk-Native-Recovery-Test-C62"
const c31TestProfile = "VantorynDesk-Native-Recovery-Test-C31"
const c30TestProfile = "VantorynDesk-Native-Recovery-Test-C30"
const c29TestProfile = "VantorynDesk-Native-Recovery-Test-C29"
const c28TestProfile = "VantorynDesk-Native-Recovery-Test-C28"
const c27TestProfile = "VantorynDesk-Native-Recovery-Test-C27"
const olderTestProfile = "VantorynDesk-Native-Recovery-Test"
const testProfile = "VantorynDesk-OpenSource"

var WidgetOrder = []string{"dock", "clock", "crypto", "weather", "news", "system", "gaming", "cleaner", "workbench", "todo", "note", "focus", "calendar", "dnd", "stocks", "market", YouTubeWidgetID, "web_add"}
var WidgetTitles = map[string]string{
	"dock": "控制中心", "clock": "時鐘與提醒", "crypto": "加密貨幣", "market": "市場與指數", "weather": "天氣預報", "system": "系統監控", "gaming": "遊戲效能專家", "cleaner": "自動清理", "workbench": "效能工作台", "todo": "今日待辦", "note": "隨手筆記", "focus": "專注計時", "calendar": "月曆", "dnd": "勿擾模式", "stocks": "股票與走勢", "news": "新聞快訊", "report": "遊戲效能報告",
	"web_add": "＋ 新增網站", YouTubeWidgetID: "YouTube",
}
var WidgetDefaultSize = map[string][2]int{
	"dock": {238, 156}, "clock": {268, 192}, "crypto": {308, 218}, "market": {440, 360}, "weather": {308, 212}, "system": {266, 204}, "gaming": {320, 198}, "cleaner": {274, 194}, "workbench": {402, 420}, "todo": {286, 202}, "note": {300, 194}, "focus": {272, 196}, "calendar": {270, 246}, "dnd": {272, 190}, "stocks": {332, 218}, "news": {306, 198}, "report": {480, 410}, "web_add": {336, 270}, YouTubeWidgetID: {724, 500},
}

var WidgetDetailSize = map[string][2]int{
	"calendar": {328, 340},
	"stocks":   {660, 516},
	"crypto":   {422, 562},
	"weather":  {396, 616},
	"clock":    {310, 342},
	"focus":    {330, 414},
	"todo":     {336, 342},
	"news":     {350, 392},
	"cleaner":  {340, 290},
	"dnd":      {312, 270},
	"gaming":   {360, 402},
}

type WidgetConfig struct {
	ID                 string `json:"id"`
	X                  int    `json:"x"`
	Y                  int    `json:"y"`
	Width              int    `json:"width"`
	Height             int    `json:"height"`
	Visible            bool   `json:"visible"`
	Locked             bool   `json:"locked"`
	AlwaysOnTop        bool   `json:"alwaysOnTop"`
	LayerMode          string `json:"layerMode,omitempty"`
	GamePositionManual bool   `json:"gamePositionManual,omitempty"`
	GameLayerExplicit  bool   `json:"gameLayerExplicit,omitempty"`
	AutoEdgeCollapse   bool   `json:"autoEdgeCollapse"`
	Opacity            int    `json:"opacity"`
	Compact            bool   `json:"compact"`
	NormalHeight       int    `json:"normalHeight,omitempty"`
	NormalWidth        int    `json:"normalWidth,omitempty"`
	BackgroundShade    int    `json:"backgroundShade"`
	BackgroundPath     string `json:"backgroundPath,omitempty"`
	EdgeDock           string `json:"edgeDock,omitempty"`
	EdgeY              int    `json:"edgeY,omitempty"`
	EdgeX              int    `json:"edgeX,omitempty"`
}
type Todo struct {
	Title    string `json:"title"`
	Done     bool   `json:"done"`
	Priority bool   `json:"priority,omitempty"`
}
type Alarm struct {
	Time     string `json:"time"`
	Enabled  bool   `json:"enabled"`
	LastDate string `json:"lastDate,omitempty"`
}
type WebTool struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Icon string `json:"icon,omitempty"`
}
type Config struct {
	MimiPetProfile        int                     `json:"mimiPetProfile,omitempty"`
	MimiMemory            string                  `json:"mimiMemory,omitempty"`
	MimiPetWalkOff        bool                    `json:"mimiPetWalkOff,omitempty"`
	MimiPetLocked         bool                    `json:"mimiPetLocked,omitempty"`
	MimiPetPositioned     bool                    `json:"mimiPetPositioned,omitempty"`
	MimiPetScale          int                     `json:"mimiPetScale,omitempty"`
	MimiPetX              int                     `json:"mimiPetX,omitempty"`
	MimiPetY              int                     `json:"mimiPetY,omitempty"`
	Version               int                     `json:"version"`
	WelcomeGuidePending   bool                    `json:"welcomeGuidePending,omitempty"`
	UIFontPercent         int                     `json:"uiFontPercent,omitempty"`
	Language              string                  `json:"language"`
	AccentHex             string                  `json:"accentHex"`
	ScrollbarHex          string                  `json:"scrollbarHex,omitempty"`
	StudioStill           bool                    `json:"studioStill,omitempty"`
	ComicTheme            string                  `json:"comicTheme,omitempty"`
	ComicBackdrop         string                  `json:"comicBackdrop,omitempty"`
	QuickPresetScale      int                     `json:"quickPresetScale"`
	GlobalOpacity         int                     `json:"globalOpacity"`
	BackgroundShade       int                     `json:"backgroundShade"`
	BackgroundPath        string                  `json:"backgroundPath,omitempty"`
	PersonalBackgrounds   []PersonalBackground    `json:"personalBackgrounds,omitempty"`
	StockChartRange       string                  `json:"stockChartRange,omitempty"`
	StockView             string                  `json:"stockView,omitempty"`
	IndexSymbols          string                  `json:"indexSymbols"`
	SelectedIndexSymbol   string                  `json:"selectedIndexSymbol,omitempty"`
	CryptoChartRange      string                  `json:"cryptoChartRange,omitempty"`
	PerformanceCSVPath    string                  `json:"performanceCSVPath,omitempty"`
	PresentMonCLIPath     string                  `json:"presentMonCLIPath,omitempty"`
	DeskEco               bool                    `json:"deskEco,omitempty"`
	DeskGameFocus         bool                    `json:"deskGameFocus,omitempty"`
	AutoTempCleanupOptIn  bool                    `json:"autoTempCleanupOptIn,omitempty"`
	TempCleanDays         int                     `json:"tempCleanDays,omitempty"`
	TempCleanLast         string                  `json:"tempCleanLast,omitempty"`
	TempCleanLastCount    int                     `json:"tempCleanLastCount,omitempty"`
	TempCleanLastBytes    int64                   `json:"tempCleanLastBytes,omitempty"`
	AlarmEnabled          bool                    `json:"alarmEnabled,omitempty"`
	AlarmTime             string                  `json:"alarmTime,omitempty"`
	AlarmSoundPath        string                  `json:"alarmSoundPath,omitempty"`
	AlarmSoundMuted       bool                    `json:"alarmSoundMuted,omitempty"`
	LastAlarmDate         string                  `json:"lastAlarmDate,omitempty"`
	Alarms                []Alarm                 `json:"alarms,omitempty"`
	CalendarEvents        map[string]string       `json:"calendarEvents,omitempty"`
	FocusLongBreakMinutes int                     `json:"focusLongBreakMinutes,omitempty"`
	FocusLongBreakEvery   int                     `json:"focusLongBreakEvery,omitempty"`
	FocusAutoStart        bool                    `json:"focusAutoStart,omitempty"`
	FocusCompleted        int                     `json:"focusCompleted,omitempty"`
	FocusDay              string                  `json:"focusDay,omitempty"`
	FocusDayRounds        int                     `json:"focusDayRounds,omitempty"`
	FocusDayMinutes       int                     `json:"focusDayMinutes,omitempty"`
	StockSymbols          string                  `json:"stockSymbols"`
	MarketSymbols         string                  `json:"marketSymbols"`
	SystemDrive           string                  `json:"systemDrive,omitempty"`
	ControllerAxisMode    string                  `json:"controllerAxisMode,omitempty"`
	SelectedStockSymbol   string                  `json:"selectedStockSymbol"`
	WeatherPlaceName      string                  `json:"weatherPlaceName,omitempty"`
	WeatherPlaceLabel     string                  `json:"weatherPlaceLabel,omitempty"`
	WeatherPlaceTimezone  string                  `json:"weatherPlaceTimezone,omitempty"`
	WeatherLatitude       float64                 `json:"weatherLatitude,omitempty"`
	WeatherLongitude      float64                 `json:"weatherLongitude,omitempty"`
	WeatherQuery          string                  `json:"weatherQuery"`
	NewsQuery             string                  `json:"newsQuery"`
	NewsRegion            string                  `json:"newsRegion,omitempty"`
	CryptoSymbols         string                  `json:"cryptoSymbols"`
	SelectedCryptoSymbol  string                  `json:"selectedCryptoSymbol"`
	FocusMinutes          int                     `json:"focusMinutes"`
	BreakMinutes          int                     `json:"breakMinutes"`
	NoteText              string                  `json:"noteText"`
	NoteColor             int                     `json:"noteColor,omitempty"`
	NoteFontSize          int                     `json:"noteFontSize,omitempty"`
	FocusTask             string                  `json:"focusTask,omitempty"`
	FocusSoundPath        string                  `json:"focusSoundPath,omitempty"`
	FocusSoundMuted       bool                    `json:"focusSoundMuted,omitempty"`
	GameAutoTarget        bool                    `json:"gameAutoTarget"`
	GameFPSProviderChoice string                  `json:"gameFPSProviderChoice,omitempty"`
	Todos                 []Todo                  `json:"recoveryTodos,omitempty"`
	Widgets               map[string]WidgetConfig `json:"widgets"`
	WebTools              map[string]WebTool      `json:"webTools,omitempty"`
}
type Store struct {
	mu     sync.Mutex
	Path   string
	Config Config
}

const DefaultPickerScale = 150

func Defaults() Config {
	c := Config{Version: 71, UIFontPercent: DefaultUIFontPercent, Language: "zh-TW", AccentHex: "#8B5CF6", QuickPresetScale: DefaultPickerScale, GlobalOpacity: 125, BackgroundShade: 70,
		StockSymbols: "2330:TPE, 2308:TPE, 2317:TPE, NVDA:NASDAQ", SelectedStockSymbol: "2330:TPE", MarketSymbols: "那斯達克, 費半, 台指", WeatherQuery: "台北", NewsQuery: "台股 OR 半導體 OR AI",
		CryptoSymbols: "BTC:CRYPTO, ETH:CRYPTO, SOL:CRYPTO", StockChartRange: "1D", StockView: "stocks", IndexSymbols: "IX0001:TPE, .IXIC:INDEXNASDAQ, SOX:INDEXNASDAQ", SelectedIndexSymbol: "IX0001:TPE", CryptoChartRange: "1D", BackgroundPath: "none", FocusMinutes: 25, BreakMinutes: 5, TempCleanDays: 7, AlarmTime: "07:30", NoteFontSize: 15, FocusLongBreakMinutes: 15, FocusLongBreakEvery: 4, GameAutoTarget: true, Widgets: map[string]WidgetConfig{}, WebTools: map[string]WebTool{}}
	visible := map[string]bool{"dock": true, "clock": true, "weather": true, "news": true, "system": true, "gaming": true, "cleaner": true, "todo": true, "note": true, "focus": true, "calendar": true, "dnd": true, "stocks": true, "crypto": true}
	for i, id := range WidgetOrder {
		if id == "web_add" {
			continue
		}
		dim := WidgetDefaultSize[id]
		layer := "top"
		if id == "gaming" {
			layer = "follow"
		}
		c.Widgets[id] = WidgetConfig{ID: id, X: 42 + (i%4)*80, Y: 80 + (i%5)*54, Width: dim[0], Height: dim[1], NormalHeight: dim[1], Visible: visible[id], LayerMode: layer, AlwaysOnTop: layer == "top", AutoEdgeCollapse: true, Opacity: 245, BackgroundShade: 70}
	}

	return c
}
func ConfigPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, testProfile)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}
func ReadJSON(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	if len(b) > 5<<20 {
		return Config{}, errors.New("configuration exceeds 5 MB")
	}
	c := Defaults()
	if err = json.Unmarshal(b, &c); err != nil {
		return Config{}, err
	}
	c.Normalize()
	return c, nil
}

const GamingStripHeight = 128

// PickerWidgetSelected keeps the user's return path available independently
// of optional widget presets, legacy saved values, and bulk clear.
func PickerWidgetSelected(c Config, id string) bool {
	return id == "dock" || c.Widgets[id].Visible
}

func (c *Config) keepPickerDockSelected() {
	if w, ok := c.Widgets["dock"]; ok && !w.Visible {
		w.Visible = true
		c.Widgets["dock"] = w
	}
}

func (c *Config) Normalize() {
	c.UIFontPercent = NormalizeUIFontPercent(c.UIFontPercent)
	defer c.keepPickerDockSelected()
	switch c.Language {
	case "en", "ja", "zh-CN", "zh-TW":
	default:
		c.Language = "zh-TW"
	}
	if c.Widgets == nil {
		c.Widgets = map[string]WidgetConfig{}
	}
	// Do not resurrect the retired Clipboard Shelf from user layouts.
	delete(c.Widgets, "controller")
	// Restore the independent news tool without changing saved weather geometry.
	// Preview 8-12 accidentally merged news into weather and erased its widget.
	// On the first upgrade we reintroduce news if that combined tool was selected.
	if c.Version < 63 {
		if _, exists := c.Widgets["news"]; !exists {
			news := Defaults().Widgets["news"]
			if w, ok := c.Widgets["weather"]; ok && w.Visible {
				news.Visible = true
				news.X, news.Y = w.X+35, w.Y+35
			}
			c.Widgets["news"] = news
		}
	}
	if c.WebTools == nil {
		c.WebTools = make(map[string]WebTool)
	}
	if c.Version < 62 {
		MigrateLegacyWebSlots(c)
	}
	if c.Version < 63 {
		MigrateAccidentalGoogleSlots(c)
	}
	// Never persist picker-only add action as a real widget.
	delete(c.Widgets, "web_add")
	d := Defaults()
	// Older previews saved the quick-control widget as a giant scrollable
	// dashboard. Reset only oversized legacy geometry on first upgrade.
	if c.Version < 64 {
		if dock, exists := c.Widgets["dock"]; exists && (dock.Width > 470 || dock.Height > 320) {
			dock.Width, dock.Height, dock.NormalHeight = 268, 174, 174
			dock.Compact = false
			c.Widgets["dock"] = dock
		}
		c.Version = 64
	}
	// Preview 15 used this field to fade the whole window (including text).
	// 65+ interprets it ONLY as wallpaper opacity. Migrate the old default
	// without changing an owner-customized slider value.
	if c.Version < 65 {
		if c.GlobalOpacity == 245 {
			c.GlobalOpacity = 125
		}
		// Preview 14/15 accidentally saved a large dashboard where the
		// owner's quick control must remain small. Preserve position and art.
		if dock, exists := c.Widgets["dock"]; exists && (dock.Width > 360 || dock.Height > 240) {
			dock.Width, dock.Height, dock.NormalHeight = 268, 174, 174
			dock.Compact = false
			c.Widgets["dock"] = dock
		}
		c.Version = 65
	}
	if c.Version < 66 {
		if old, ok := c.Widgets["market"]; ok && old.Visible {
			stocks := c.Widgets["stocks"]
			stocks.Visible = true
			c.Widgets["stocks"] = stocks
			c.StockView = "indices"
		}
		c.Version = 66
	}
	if c.Version < 67 {
		// These builds supplied the bundled picture when no photo was selected.
		if c.BackgroundPath == "builtin" || legacyTestWallpaper(c.BackgroundPath) {
			c.BackgroundPath = "none"
		}
		for id, w := range c.Widgets {
			if legacyTestWallpaper(w.BackgroundPath) {
				w.BackgroundPath = ""
				c.Widgets[id] = w
			}
		}
		c.Version = 67
	}
	if c.Version < 68 {
		// Resize only known factory geometry. Keep custom placement and sizing.
		previous := map[string][2]int{
			"clock":    {350, 390},
			"stocks":   {830, 670},
			"crypto":   {590, 610},
			"weather":  {500, 735},
			"system":   {320, 260},
			"gaming":   {400, 440},
			"todo":     {420, 480},
			"note":     {410, 340},
			"focus":    {365, 480},
			"calendar": {380, 365},
			"dnd":      {365, 280},
			"news":     {430, 470},
			"cleaner":  {370, 300},
		}
		for id, old := range previous {
			w, ok := c.Widgets[id]
			if !ok {
				continue
			}
			size := WidgetDefaultSize[id]
			if !w.Compact && w.Width == old[0] && w.Height == old[1] {
				w.Width, w.Height = size[0], size[1]
				w.NormalWidth, w.NormalHeight = size[0], size[1]
			} else if w.Compact && w.NormalWidth == old[0] && w.NormalHeight == old[1] {
				w.NormalWidth, w.NormalHeight = size[0], size[1]
			}
			c.Widgets[id] = w
		}
		c.Version = 68
	}
	if c.Version < 69 {
		if w, ok := c.Widgets["dock"]; ok && !w.Compact && w.Width == 268 && w.Height == 174 {
			size := WidgetDefaultSize["dock"]
			w.Width, w.Height = size[0], size[1]
			w.NormalWidth, w.NormalHeight = w.Width, w.Height
			c.Widgets["dock"] = w
		}
		c.Version = 69
	}
	if c.Version < 70 {
		for id, prior := range WidgetDetailSize {
			w, ok := c.Widgets[id]
			if !ok {
				continue
			}
			dim := WidgetDefaultSize[id]
			if w.NormalWidth == prior[0] && w.NormalHeight == prior[1] {
				w.NormalWidth, w.NormalHeight = dim[0], dim[1]
			}
			if !w.Compact && w.Width == prior[0] && w.Height == prior[1] {
				w.Width, w.Height = dim[0], dim[1]
			}
			c.Widgets[id] = w
		}
		for id, w := range c.Widgets {
			old := [2]int{}
			dim := WidgetDefaultSize[id]
			switch {
			case id == "note":
				old = [2]int{310, 246}
			case id == "system":
				old = [2]int{300, 220}
			case IsWebID(id):
				old = [2]int{480, 460}
				dim = WidgetDefaultSize["web_add"]
			default:
				continue
			}
			if !w.Compact && w.Width == old[0] && w.Height == old[1] {
				w.Width, w.Height = dim[0], dim[1]
				w.NormalWidth, w.NormalHeight = w.Width, w.Height
				c.Widgets[id] = w
			}
		}
		c.Version = 70
	}
	if c.Version < 71 {
		// Old manual selections disabled automatic monitoring. Migrate once.
		c.GameAutoTarget = true
		c.Version = 71
	}
	for _, id := range WidgetOrder {
		if id == "web_add" {
			continue
		}
		w, ok := c.Widgets[id]
		if !ok {
			c.Widgets[id] = d.Widgets[id]
			continue
		}
		w.ID = id
		if w.LayerMode != "top" && w.LayerMode != "follow" && w.LayerMode != "bottom" {
			if w.AlwaysOnTop {
				w.LayerMode = "top"
			} else {
				w.LayerMode = "follow"
			}
		}
		w.AlwaysOnTop = w.LayerMode == "top"
		if id == "gaming" && w.EdgeDock != "" {
			// Earlier builds saved the normal rectangle together with an icon dock.
			if !w.Compact {
				w.NormalWidth, w.NormalHeight = w.Width, w.Height
			}
			w.Compact, w.EdgeDock = true, ""
			w.Width, w.Height = 350, GamingStripHeight
		}
		if id == "gaming" && w.Compact {
			w.Height = GamingStripHeight
			if w.Width < 320 {
				w.Width = 350
			}
		}
		// Old builds could persist compact=true together with a tall manual
		// resize. That left a nearly empty black window with one summary row.
		if w.Compact && w.Height >= 175 {
			w.Compact = false
		}
		if w.Width < 190 {
			w.Width = d.Widgets[id].Width
		}
		if w.Compact {
			if w.Height < 105 {
				w.Height = 112
			}
		} else if w.Height < 140 {
			w.Height = d.Widgets[id].Height
		}
		if w.NormalHeight < 155 {
			if w.Compact {
				w.NormalHeight = d.Widgets[id].Height
			} else {
				w.NormalHeight = w.Height
			}
		}
		if w.NormalWidth < 190 {
			w.NormalWidth = w.Width
		}
		if w.Width > 1800 {
			w.Width = 1800
		}
		if w.Height > 1400 {
			w.Height = 1400
		}
		if w.Opacity < 60 {
			w.Opacity = 245
		}
		if w.EdgeDock != "left" && w.EdgeDock != "right" && w.EdgeDock != "top" && w.EdgeDock != "bottom" {
			w.EdgeDock = ""
		}
		if w.EdgeX < -5000 || w.EdgeX > 12000 {
			w.EdgeX = 0
		}
		if w.EdgeY < -5000 || w.EdgeY > 12000 {
			w.EdgeY = 0
		}
		c.Widgets[id] = w
	}
	if marketWidget, ok := c.Widgets["market"]; ok {
		marketWidget.Visible = false
		c.Widgets["market"] = marketWidget
	}
	if c.StockView != "indices" {
		c.StockView = "stocks"
	}
	if strings.TrimSpace(c.IndexSymbols) == "" {
		c.IndexSymbols = d.IndexSymbols
	}
	indices := strings.Split(c.IndexSymbols, ",")
	found := false
	for _, s := range indices {
		if strings.TrimSpace(s) == c.SelectedIndexSymbol {
			found = true
			break
		}
	}
	if !found {
		c.SelectedIndexSymbol = strings.TrimSpace(indices[0])
	}
	if c.StockChartRange != "1S" && c.StockChartRange != "1D" && c.StockChartRange != "5D" && c.StockChartRange != "1M" && c.StockChartRange != "6M" && c.StockChartRange != "1Y" {
		c.StockChartRange = "1D"
	}
	if c.CryptoChartRange != "1S" && c.CryptoChartRange != "1D" && c.CryptoChartRange != "5D" && c.CryptoChartRange != "1M" && c.CryptoChartRange != "6M" && c.CryptoChartRange != "1Y" {
		c.CryptoChartRange = "1D"
	}
	if c.CryptoSymbols == "" {
		c.CryptoSymbols = "BTC:CRYPTO, ETH:CRYPTO, SOL:CRYPTO"
	}
	cryptoList := strings.Split(c.CryptoSymbols, ",")
	cryptoSeen := map[string]bool{}
	cryptoClean := []string{}
	for _, item := range cryptoList {
		item = strings.ToUpper(strings.TrimSpace(item))
		code := strings.TrimSuffix(item, ":CRYPTO")
		if !strings.HasSuffix(item, ":CRYPTO") || len(code) < 2 || len(code) > 15 || cryptoSeen[item] {
			continue
		}
		valid := true
		for _, ch := range code {
			if (ch < 'A' || ch > 'Z') && (ch < '0' || ch > '9') {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		cryptoSeen[item] = true
		cryptoClean = append(cryptoClean, item)
		if len(cryptoClean) >= 30 {
			break
		}
	}
	if len(cryptoClean) == 0 {
		cryptoClean = []string{"BTC:CRYPTO"}
	}
	c.CryptoSymbols = strings.Join(cryptoClean, ", ")
	if !cryptoSeen[c.SelectedCryptoSymbol] {
		c.SelectedCryptoSymbol = cryptoClean[0]
	}
	// Older builds used a free slider (70-170); migrate to the nearest
	// owner's discrete preset so one zoom button is always selected.
	presets := []int{100, 125, 150, 200}
	best, distance := presets[0], 1<<30
	if c.QuickPresetScale < 50 || c.QuickPresetScale > 200 {
		c.QuickPresetScale = DefaultPickerScale
	}
	for _, v := range presets {
		d := c.QuickPresetScale - v
		if d < 0 {
			d = -d
		}
		if d < distance {
			best, distance = v, d
		}
	}
	c.QuickPresetScale = best
	if c.GlobalOpacity < 0 || c.GlobalOpacity > 255 {
		c.GlobalOpacity = 125
	}
	if len(c.AlarmTime) != 5 || c.AlarmTime[2] != ':' {
		c.AlarmTime = "07:30"
	} else if _, err := time.Parse("15:04", c.AlarmTime); err != nil {
		c.AlarmTime = "07:30"
	}
	if len(c.Alarms) == 0 && c.AlarmEnabled {
		c.Alarms = []Alarm{{Time: c.AlarmTime, Enabled: true, LastDate: c.LastAlarmDate}}
	}
	validAlarms := c.Alarms[:0]
	for _, alarm := range c.Alarms {
		if _, err := time.Parse("15:04", alarm.Time); err == nil && len(validAlarms) < 12 {
			validAlarms = append(validAlarms, alarm)
		}
	}
	c.Alarms = validAlarms
	for date, label := range c.CalendarEvents {
		if _, err := time.Parse("2006-01-02", date); err != nil || strings.TrimSpace(label) == "" {
			delete(c.CalendarEvents, date)
			continue
		}
		runes := []rune(strings.TrimSpace(label))
		if len(runes) > 28 {
			runes = runes[:28]
		}
		c.CalendarEvents[date] = string(runes)
	}
	if c.FocusLongBreakMinutes < 1 || c.FocusLongBreakMinutes > 240 {
		c.FocusLongBreakMinutes = 15
	}
	if c.FocusLongBreakEvery < 1 || c.FocusLongBreakEvery > 12 {
		c.FocusLongBreakEvery = 4
	}
	c.FocusDayRounds = max(0, c.FocusDayRounds)
	c.FocusDayMinutes = max(0, c.FocusDayMinutes)
	if c.FocusCompleted < 0 {
		c.FocusCompleted = 0
	}
	if c.TempCleanDays < 1 || c.TempCleanDays > 365 {
		c.TempCleanDays = 7
	}
	if c.FocusMinutes < 1 || c.FocusMinutes > 240 {
		c.FocusMinutes = 25
	}
	if c.BreakMinutes < 1 || c.BreakMinutes > 120 {
		c.BreakMinutes = 5
	}
	if c.NoteColor < 0 || c.NoteColor > 4 {
		c.NoteColor = 0
	}
	if c.NoteFontSize < 12 || c.NoteFontSize > 24 {
		c.NoteFontSize = 15
	}
	switch c.ComicTheme {
	case "ink", "sakura", "mecha", "print", "manga", "neon", "linen", "mochi", "pixel", "prism", "tea", "ticket", "tankobon", "pageflip", "ending", "arcade", "blockcraft", "music", "shop", "rain":
	default:
		c.ComicTheme = "ink"
	}
	switch c.ComicBackdrop {
	case "classic":
		c.ComicBackdrop = "match"
	case "", "match", "plain", "night", "sakura", "grid", "paper", "tone", "orbit", "circuit", "cloud", "pixels", "facets", "tatami", "marquee", "linen", "tankobon", "pageflip", "ending", "arcade", "blockcraft", "music", "shop", "rain":
	default:
		c.ComicBackdrop = ""
	}
	if !strings.HasPrefix(c.AccentHex, "#") || len(c.AccentHex) != 7 {
		c.AccentHex = "#8B5CF6"
	}
	if len(c.ScrollbarHex) != 7 || !strings.HasPrefix(c.ScrollbarHex, "#") || strings.Trim(c.ScrollbarHex[1:], "0123456789ABCDEFabcdef") != "" {
		c.ScrollbarHex = ""
	}
	if c.StockSymbols == "" {
		c.StockSymbols = d.StockSymbols
	}
	// Keep index quotes in the independent market widget. Existing user-picked
	// indices remain in the stock watchlist until the owner removes them.
	if c.SelectedStockSymbol == "" {
		c.SelectedStockSymbol = "2330:TPE"
	}
	if len(c.SystemDrive) != 2 || c.SystemDrive[1] != ':' || c.SystemDrive[0] < 'A' || c.SystemDrive[0] > 'Z' {
		c.SystemDrive = "C:"
	}
	if c.ControllerAxisMode != "zr" && c.ControllerAxisMode != "uv" {
		c.ControllerAxisMode = "auto"
	}
	c.WeatherQuery = strings.TrimSpace(c.WeatherQuery)
	// Ensure every saved custom website has its own persistent independent window.
	for _, id := range WebIDs(*c) {
		w, ok := c.Widgets[id]
		if !ok {
			size := WebsiteComfortSize(c.WebTools[id].URL)
			w = WidgetConfig{ID: id, X: 110, Y: 120, Width: size[0], Height: size[1], NormalHeight: size[1], NormalWidth: size[0], Visible: false, LayerMode: "top", AlwaysOnTop: true, AutoEdgeCollapse: true, Opacity: 245, BackgroundShade: 70}
		}
		w.ID = id
		if w.Width < 250 {
			w.Width = 336
		}
		if w.Height < 160 {
			w.Height = 270
		}
		if w.Opacity < 60 {
			w.Opacity = 245
		}
		c.Widgets[id] = w
	}
	for id := range c.Widgets {
		if WebNumber(id) > 0 {
			if _, ok := c.WebTools[id]; !ok {
				delete(c.Widgets, id)
			}
		}
	}
	c.normalizePersonalBackgrounds()
}

// WebIDs sorts only websites actually saved by the user, never placeholders.
func WebIDs(c Config) []string {
	ids := make([]string, 0, len(c.WebTools))
	for id, entry := range c.WebTools {
		if WebNumber(id) > 0 && strings.TrimSpace(entry.URL) != "" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return WebNumber(ids[i]) < WebNumber(ids[j]) })
	return ids
}
func WebNumber(id string) int {
	if !strings.HasPrefix(id, "web") || id == "web_add" {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "web"))
	if err != nil || n < 1 || n > 100000 {
		return 0
	}
	return n
}
func IsWebID(id string) bool { return id == YouTubeWidgetID || WebNumber(id) > 0 }
func PickerOrder(c Config) []string {
	ids := make([]string, 0, len(WidgetOrder)+len(c.WebTools))
	for _, id := range WidgetOrder[:len(WidgetOrder)-1] {
		if id != "market" {
			ids = append(ids, id)
		}
	}
	ids = append(ids, WebIDs(c)...)
	return append(ids, "web_add")
}
func NextWebID(c Config) string {
	maxID := 0
	for id := range c.WebTools {
		if n := WebNumber(id); n > maxID {
			maxID = n
		}
	}
	return fmt.Sprintf("web%d", maxID+1)
}
func WidgetTitle(c Config, id string) string {
	if IsWebID(id) && c.Website(id).Name != "" {
		return c.Website(id).Name
	}
	if title := WidgetTitles[id]; title != "" {
		return title
	}
	return "自訂網站"
}

// The previous recovery created seven dummy entries pointing at Google.
// Keep an explicitly renamed or changed website; silently discard all unused slots.
func MigrateLegacyWebSlots(c *Config) {
	for id, entry := range c.WebTools {
		if !IsWebID(id) {
			delete(c.WebTools, id)
			continue
		}
		name := strings.TrimSpace(entry.Name)
		url := strings.TrimRight(strings.ToLower(strings.TrimSpace(entry.URL)), "/")
		defaultName := name == fmt.Sprintf("網站工具 %d", WebNumber(id)) || name == "新增自己的網站" || name == "新增自訂網站" || name == ""
		if (url == "https://www.google.com" || url == "") && defaultName {
			delete(c.WebTools, id)
			delete(c.Widgets, id)
		}
	}
}

// MigrateAccidentalGoogleSlots cleans the two phantom "Google" cards that
// Preview 10-12 could carry over from the old seven-slot interface. This runs
// only once and never touches websites added in Preview 13 or later.
func MigrateAccidentalGoogleSlots(c *Config) {
	for id, entry := range c.WebTools {
		if n := WebNumber(id); n < 1 || n > 7 {
			continue
		}
		name := strings.TrimSpace(entry.Name)
		address := strings.TrimRight(strings.ToLower(strings.TrimSpace(entry.URL)), "/")
		if strings.EqualFold(name, "Google") && (address == "https://www.google.com" || address == "https://google.com") {
			delete(c.WebTools, id)
			delete(c.Widgets, id)
		}
	}
}

// AddWebsite guarantees one user action creates exactly one persistent widget.
func (c *Config) AddWebsite(name, addr string) (string, error) {
	return c.AddWebsiteWithIcon(name, addr, "web")
}

func ValidWebIcon(icon string) bool {
	switch icon {
	case "web", "play", "music", "book", "work", "star":
		return true
	}
	return false
}

func (c *Config) AddWebsiteWithIcon(name, addr, icon string) (string, error) {
	addr = strings.TrimSpace(addr)
	u, err := url.Parse(addr)
	if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || strings.ContainsAny(addr, "\r\n\t ") {
		return "", errors.New("請輸入有效的 http 或 https 網址")
	}
	if c.WebTools == nil {
		c.WebTools = make(map[string]WebTool)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = u.Hostname()
	}
	if len([]rune(name)) > 32 {
		return "", errors.New("名稱最多 32 字")
	}
	if len(c.WebTools) >= 100 {
		return "", errors.New("最多 100 個網站工具")
	}
	id := NextWebID(*c)
	if !ValidWebIcon(icon) {
		icon = "web"
	}
	c.WebTools[id] = WebTool{Name: name, URL: addr, Icon: icon}
	if c.Widgets == nil {
		c.Widgets = map[string]WidgetConfig{}
	}
	size := WebsiteComfortSize(addr)
	c.Widgets[id] = WidgetConfig{ID: id, X: 130 + 23*(len(c.WebTools)%8), Y: 130 + 23*(len(c.WebTools)%8), Width: size[0], Height: size[1], NormalHeight: size[1], NormalWidth: size[0], Visible: true, LayerMode: "top", AlwaysOnTop: true, AutoEdgeCollapse: true, Opacity: 245, BackgroundShade: 70}
	return id, nil
}

func Open() (*Store, bool, error) { return OpenWithDefaults(nil) }

// Apply regional defaults only when no stored or imported profile exists.
func OpenWithDefaults(apply func(*Config)) (*Store, bool, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, false, err
	}
	if c, err := ReadJSON(path); err == nil {
		return &Store{Path: path, Config: c}, false, nil
	}
	// A cancelled write or damaged primary file must not erase the owner's
	// saved wallpaper and layout when the last valid backup is still present.
	if c, err := ReadJSON(path + ".bak"); err == nil {
		s := &Store{Path: path, Config: c}
		if backup, err := os.ReadFile(path + ".bak"); err == nil {
			// Keep using the verified backup if repairing the primary file is
			// temporarily impossible. A later successful save can repair it.
			_ = os.WriteFile(path, backup, 0600)
		}
		return s, false, nil
	}
	c := Defaults()
	imported := false
	if !imported && apply != nil {
		apply(&c)
	}
	if imported {
		v := c.Widgets["gaming"]
		if !v.GameLayerExplicit && v.LayerMode == "top" && !v.GamePositionManual {
			v.LayerMode, v.AlwaysOnTop = "follow", false
			c.Widgets["gaming"] = v
		}
	}
	c.Normalize()
	s := &Store{Path: path, Config: c}
	if err := s.Save(); err != nil {
		return nil, false, err
	}
	return s, imported, nil
}
func priorTestConfigs(home string) []string {
	const priorGamingProfile = "VantorynDesk-Native-Recovery-Test-C73"
	return []string{
		filepath.Join(home, priorGamingProfile, "config.json"),
		filepath.Join(home, priorGamingProfile, "config.json.bak"),
		filepath.Join(home, previousTestProfile, "config.json"),
		filepath.Join(home, previousTestProfile, "config.json.bak"),
		filepath.Join(home, c61TestProfile, "config.json"),
		filepath.Join(home, c61TestProfile, "config.json.bak"),
		filepath.Join(home, c60TestProfile, "config.json"),
		filepath.Join(home, c60TestProfile, "config.json.bak"),
		filepath.Join(home, c59TestProfile, "config.json"),
		filepath.Join(home, c59TestProfile, "config.json.bak"),
		filepath.Join(home, c58TestProfile, "config.json"),
		filepath.Join(home, c58TestProfile, "config.json.bak"),
		filepath.Join(home, c57TestProfile, "config.json"),
		filepath.Join(home, c57TestProfile, "config.json.bak"),
		filepath.Join(home, c56TestProfile, "config.json"),
		filepath.Join(home, c56TestProfile, "config.json.bak"),
		filepath.Join(home, c55TestProfile, "config.json"),
		filepath.Join(home, c55TestProfile, "config.json.bak"),
		filepath.Join(home, c54TestProfile, "config.json"),
		filepath.Join(home, c54TestProfile, "config.json.bak"),
		filepath.Join(home, c53TestProfile, "config.json"),
		filepath.Join(home, c53TestProfile, "config.json.bak"),
		filepath.Join(home, c52TestProfile, "config.json"),
		filepath.Join(home, c52TestProfile, "config.json.bak"),
		filepath.Join(home, c51TestProfile, "config.json"),
		filepath.Join(home, c51TestProfile, "config.json.bak"),
		filepath.Join(home, c50TestProfile, "config.json"),
		filepath.Join(home, c50TestProfile, "config.json.bak"),
		filepath.Join(home, c49TestProfile, "config.json"),
		filepath.Join(home, c49TestProfile, "config.json.bak"),
		filepath.Join(home, c48TestProfile, "config.json"),
		filepath.Join(home, c48TestProfile, "config.json.bak"),
		filepath.Join(home, c47TestProfile, "config.json"),
		filepath.Join(home, c47TestProfile, "config.json.bak"),
		filepath.Join(home, c46TestProfile, "config.json"),
		filepath.Join(home, c46TestProfile, "config.json.bak"),
		filepath.Join(home, c45TestProfile, "config.json"),
		filepath.Join(home, c45TestProfile, "config.json.bak"),
		filepath.Join(home, c44TestProfile, "config.json"),
		filepath.Join(home, c44TestProfile, "config.json.bak"),
		filepath.Join(home, c43TestProfile, "config.json"),
		filepath.Join(home, c43TestProfile, "config.json.bak"),
		filepath.Join(home, c42TestProfile, "config.json"),
		filepath.Join(home, c42TestProfile, "config.json.bak"),
		filepath.Join(home, c41TestProfile, "config.json"),
		filepath.Join(home, c41TestProfile, "config.json.bak"),
		filepath.Join(home, c40TestProfile, "config.json"),
		filepath.Join(home, c40TestProfile, "config.json.bak"),
		filepath.Join(home, c39TestProfile, "config.json"),
		filepath.Join(home, c39TestProfile, "config.json.bak"),
		filepath.Join(home, c38TestProfile, "config.json"),
		filepath.Join(home, c38TestProfile, "config.json.bak"),
		filepath.Join(home, c37TestProfile, "config.json"),
		filepath.Join(home, c37TestProfile, "config.json.bak"),
		filepath.Join(home, c36TestProfile, "config.json"),
		filepath.Join(home, c36TestProfile, "config.json.bak"),
		filepath.Join(home, c35TestProfile, "config.json"),
		filepath.Join(home, c35TestProfile, "config.json.bak"),
		filepath.Join(home, c34TestProfile, "config.json"),
		filepath.Join(home, c34TestProfile, "config.json.bak"),
		filepath.Join(home, c33TestProfile, "config.json"),
		filepath.Join(home, c33TestProfile, "config.json.bak"),
		filepath.Join(home, c32TestProfile, "config.json"),
		filepath.Join(home, c32TestProfile, "config.json.bak"),
		filepath.Join(home, c31TestProfile, "config.json"),
		filepath.Join(home, c31TestProfile, "config.json.bak"),
		filepath.Join(home, c30TestProfile, "config.json"),
		filepath.Join(home, c30TestProfile, "config.json.bak"),
		filepath.Join(home, c29TestProfile, "config.json"),
		filepath.Join(home, c29TestProfile, "config.json.bak"),
		filepath.Join(home, c28TestProfile, "config.json"),
		filepath.Join(home, c28TestProfile, "config.json.bak"),
		filepath.Join(home, c27TestProfile, "config.json"),
		filepath.Join(home, c27TestProfile, "config.json.bak"),
		filepath.Join(home, olderTestProfile, "config.json"),
		filepath.Join(home, olderTestProfile, "config.json.bak"),
		filepath.Join(home, "LumiFloat-V7-S01-Test", "config.json"),
		filepath.Join(home, "Lumifloat-V7-S01-Test", "config.json"),
		filepath.Join(home, "LumiFloat-V7-S01-Test(2)", "config.json"),
	}
}

func (s *Store) PerformancePath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Config.PerformanceCSVPath
}

func (s *Store) Save() error { s.mu.Lock(); defer s.mu.Unlock(); return s.saveLocked() }
func (s *Store) saveLocked() error {
	s.Config.Normalize()
	b, err := json.MarshalIndent(s.Config, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	if _, readErr := ReadJSON(s.Path); readErr == nil {
		backupTmp := s.Path + ".bak.new"
		if copyErr := copyFile(s.Path, backupTmp); copyErr == nil {
			_ = os.Rename(backupTmp, s.Path+".bak")
		}
		_ = os.Remove(backupTmp)
	}
	if err = os.Rename(tmp, s.Path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
func copyFile(src, dst string) error {
	b, e := os.ReadFile(src)
	if e != nil {
		return e
	}
	return os.WriteFile(dst, b, 0600)
}

// ReplaceConfig is an explicit import; if saving fails the old in-memory
// configuration remains active. The current settings file is backed up.
func (s *Store) ReplaceConfig(next Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next.Normalize()
	old := s.Config
	s.Config = next
	if err := s.saveLocked(); err != nil {
		s.Config = old
		return err
	}
	return nil
}

// Mutate holds the same mutex as Update but defers disk persistence. Use for
// animation-only changes that are saved by the host's debounced timer.
func (s *Store) Mutate(fn func(*Config)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.Config)
	s.Config.keepPickerDockSelected()
}

func (s *Store) Update(fn func(*Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.Config)
	return s.saveLocked()
}

// GameFPSFollowsDisplay reads the FPS target preference without copying the
// entire widget, alarm and theme configuration on every telemetry repaint.
func (s *Store) GameFPSFollowsDisplay() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Config.GameAutoTarget
}

func (s *Store) Snapshot() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.Config
	c.Widgets = make(map[string]WidgetConfig, len(s.Config.Widgets))
	for id, w := range s.Config.Widgets {
		c.Widgets[id] = w
	}
	c.WebTools = make(map[string]WebTool, len(s.Config.WebTools))
	for id, w := range s.Config.WebTools {
		c.WebTools[id] = w
	}
	c.CalendarEvents = make(map[string]string, len(s.Config.CalendarEvents))
	for day, label := range s.Config.CalendarEvents {
		c.CalendarEvents[day] = label
	}
	c.Todos = append([]Todo(nil), s.Config.Todos...)
	c.Alarms = append([]Alarm(nil), s.Config.Alarms...)
	c.PersonalBackgrounds = append([]PersonalBackground(nil), s.Config.PersonalBackgrounds...)
	return c
}

// Widget reads a single scalar widget configuration without JSON cloning the
// entire store. Pointer hit testing calls this on every mouse movement.
func (s *Store) Widget(id string) (WidgetConfig, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.Config.Widgets[id]
	return w, ok
}
func (s *Store) MarkSaved() { _ = time.Now() }

// MergeMarketWatchlist migrates saved indices into the stock widget without duplicates.
// Market names previously used in v7 are mapped to their quote identifiers.
func MergeMarketWatchlist(stocks, markets string) string {
	result := []string{}
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		key := strings.ToUpper(s)
		if !seen[key] {
			result = append(result, s)
			seen[key] = true
		}
	}
	for _, s := range strings.Split(stocks, ",") {
		add(s)
	}
	for _, s := range strings.Split(markets, ",") {
		s = strings.TrimSpace(s)
		switch s {
		case "那斯達克", "NASDAQ", ".IXIC:INDEXNASDAQ":
			add(".IXIC:INDEXNASDAQ")
		case "費半", "費城半導體", "SOX", "SOX:INDEXNASDAQ":
			add("SOX:INDEXNASDAQ")
		case "台指", "台灣加權", "TAIEX", "IX0001:TPE":
			add("IX0001:TPE")
		case "":
		default:
			if strings.Contains(s, ":") {
				add(s)
			}
		}
	}
	return strings.Join(result, ", ")
}

func (s *Store) ControllerAxes() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Config.ControllerAxisMode
}

func WebsiteComfortSize(addr string) [2]int {
	if u, err := url.Parse(addr); err == nil {
		h := strings.ToLower(u.Hostname())
		if h == "youtube.com" || strings.HasSuffix(h, ".youtube.com") || h == "youtu.be" {
			return [2]int{806, 538}
		}
	}
	return [2]int{684, 462}
}
