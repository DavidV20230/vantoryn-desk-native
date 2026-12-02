package main

import "testing"

func TestScrollBounds(t *testing.T) {
	for _, tc := range []struct{ start, document, client, want int }{
		{-50, 600, 300, 0}, {2000, 600, 300, 300}, {52, 600, 300, 52},
		{100, 200, 350, 0}, {0, 200, 350, 0},
	} {
		if got := clampScroll(tc.start, tc.document, tc.client); got != tc.want {
			t.Fatalf("clampScroll(%d,%d,%d)=%d want %d", tc.start, tc.document, tc.client, got, tc.want)
		}
	}
}
func TestPickerColumns(t *testing.T) {
	for _, tc := range []struct{ width, columns, page int }{{800, 2, 8}, {999, 2, 8}, {1000, 4, 16}, {1080, 4, 16}} {
		col, page := pickerColumns(tc.width)
		if col != tc.columns || page != tc.page {
			t.Fatalf("width=%d got %d/%d", tc.width, col, page)
		}
	}
}

func TestScrollableWidgets(t *testing.T) {
	if virtualWidgetHeight("weather", 240) < 720 {
		t.Fatal("weather content must remain scrollable")
	}
	if virtualWidgetHeight("stocks", 250) != 490 {
		t.Fatal("stocks content must remain scrollable")
	}
	if virtualWidgetHeight("note", 240) != 240 {
		t.Fatal("native note edit handles its own scrolling")
	}
	if widgetScrollStart("weather") != 119 {
		t.Fatal("weather input must not scroll")
	}
	if widgetScrollStart("stocks") != 119 {
		t.Fatal("stock input must not scroll")
	}
	if widgetScrollStart("clock") != 57 {
		t.Fatal("clock titlebar must stay fixed")
	}
	minW, _ := detailMinSize("stocks", false)
	if minW < 425 {
		t.Fatal("stock minimum width clips detail panel")
	}
}

func TestEightWayResizeHit(t *testing.T) {
	cases := []struct{ x, y, want int }{
		{0, 0, 13}, {99, 0, 14}, {0, 99, 16}, {99, 99, 17},
		{0, 50, 10}, {99, 50, 11}, {50, 0, 12}, {50, 99, 15}, {50, 50, 0},
	}
	for _, tc := range cases {
		if got := resizeHitCode(tc.x, tc.y, 100, 100, 9); got != tc.want {
			t.Errorf("at %d,%d got %d want %d", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestVisibleListRows(t *testing.T) {
	if visibleListRows(360, 98, 90, 41) != 4 {
		t.Fatal("unexpected todo rows")
	}
	if visibleListRows(160, 98, 90, 41) != 1 {
		t.Fatal("must allow one row")
	}
}

// News and todo have their own scroll offsets and live row hit-test math;
// clock keeps its native alarm edit anchored to the current client height.
func TestNativeEditAndListWidgetsHaveNoVirtualPage(t *testing.T) {
	for _, id := range []string{"news", "todo", "clock"} {
		for _, height := range []int{160, 220, 400} {
			if got := virtualWidgetHeight(id, height); got != height {
				t.Errorf("%s at %d: virtual height = %d", id, height, got)
			}
		}
	}
	if got := virtualWidgetHeight("gaming", 260); got < 400 {
		t.Errorf("gaming control buttons clipped in virtual document: %d", got)
	}
	if got := virtualWidgetHeight("web7", 180); got != 180 {
		t.Errorf("embedded website must fill the native viewport rather than create a virtual page: %d", got)
	}
}

func TestChartRangeCycle(t *testing.T) {
	order := []string{"1D", "5D", "1M", "6M", "1Y"}
	for _, c := range []struct{ from, want string }{{"1D", "5D"}, {"1Y", "1D"}, {"bad", "1D"}} {
		if got := nextRange(c.from, order); got != c.want {
			t.Errorf("%s -> %s, want %s", c.from, got, c.want)
		}
	}
}

func TestWeatherAndNewsSeparateViewport(t *testing.T) {
	for _, h := range []int{230, 350, 635, 800} {
		weatherDoc := weatherDocumentHeight(300, h)
		newsDoc := virtualWidgetHeight("news", h)
		if weatherDoc < 616 {
			t.Fatalf("forecast chart and daily rows clipped: %d", weatherDoc)
		}
		if newsDoc != h {
			t.Fatalf("news must use its own list viewport, got %d", newsDoc)
		}
	}
	if got := weatherDocumentHeight(500, 735); got != 735 {
		t.Fatalf("default weather panel should not need scrolling: %d", got)
	}
}

func TestCompactResizingRevealsFullContent(t *testing.T) {
	for _, tc := range []struct {
		compact bool
		height  int
		want    bool
	}{{true, 112, false}, {true, 174, false}, {true, 175, true}, {true, 400, true}, {false, 400, false}} {
		if got := shouldExitCompactOnResize(tc.compact, tc.height); got != tc.want {
			t.Errorf("compact=%v h=%d got=%v", tc.compact, tc.height, got)
		}
	}
}

func TestWebBrowserRemainsAttachedToWidgetGeometry(t *testing.T) {
	for _, dims := range [][2]int{{210, 155}, {250, 180}, {480, 460}, {830, 700}} {
		w, h := dims[0], dims[1]
		b, valid := webViewportBounds(w, h)
		if !valid || b.Left != webViewMargin || b.Top != webViewTop || b.Right != w-webViewMargin || b.Bottom != h-webViewMargin {
			t.Fatalf("web view detached from widget %dx%d: %+v ok=%v", w, h, b, valid)
		}
		grown, ok := webViewportBounds(w+165, h+110)
		if !ok || grown.Right-b.Right != 165 || grown.Bottom-b.Bottom != 110 {
			t.Fatalf("web view did not follow parent resize: %v -> %v", b, grown)
		}
	}
	if _, ok := webViewportBounds(50, 70); ok {
		t.Fatal("undersized web content should be hidden")
	}
}

func TestTallWeatherWindowRendersFullContentDespiteStaleCompactFlag(t *testing.T) {
	for _, tc := range []struct {
		height      int
		wantCompact bool
	}{{112, true}, {174, true}, {175, false}, {310, false}, {630, false}} {
		if got := compactVisualMode(true, tc.height); got != tc.wantCompact {
			t.Errorf("height=%d compact visual=%v want=%v", tc.height, got, tc.wantCompact)
		}
	}
}
