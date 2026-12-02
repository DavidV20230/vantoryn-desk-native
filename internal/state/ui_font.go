package state

const DefaultUIFontPercent = 100

func NormalizeUIFontPercent(value int) int {
	switch value {
	case 115, 130:
		return value
	default:
		return DefaultUIFontPercent
	}
}
