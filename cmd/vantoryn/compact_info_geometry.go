package main

// The compact heading starts below the window titlebar. Body/value and
// metadata collapse into separate, non-overlapping lanes at the minimum size.
type compactInfoGeometry struct {
	label, value, detail, primary, expand pickerRect
}

func compactInfoLayoutFor(w, h int) compactInfoGeometry {
	detailY := h - 63
	return compactInfoGeometry{
		label:   pickerRect{15, 60, w - 30, 20},
		value:   pickerRect{15, 81, w - 30, detailY - 83},
		detail:  pickerRect{15, detailY, w - 30, 18},
		primary: pickerRect{12, h - 40, w - 113, 30},
		expand:  pickerRect{w - 95, h - 40, 83, 30},
	}
}

type compactCalendarGeometry struct {
	title, today          pickerRect
	gridTop, cellW, cellH int
}

func compactCalendarLayoutFor(w, h int) compactCalendarGeometry {
	today := compactCalendarTodayRect(w)
	return compactCalendarGeometry{
		title:   pickerRect{15, today.Y, today.X - 24, today.H},
		today:   today,
		gridTop: 83,
		cellW:   (w - 24) / 7,
		cellH:   (h - 127) / 7,
	}
}

func compactWeekday(day int) string {
	switch uiLanguage() {
	case "en":
		return [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[day]
	case "ja":
		return [...]string{"日", "月", "火", "水", "木", "金", "土"}[day]
	default:
		return [...]string{"日", "一", "二", "三", "四", "五", "六"}[day]
	}
}
