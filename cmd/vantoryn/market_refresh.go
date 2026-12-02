package main

// marketPageSymbols asks for only the selected symbol and the currently
// displayed rows. Hidden watchlists do not consume provider quota.
func marketPageSymbols(selected string, symbols []string, page, pageSize int) []string {
	pageSize = max(1, pageSize)
	page = max(0, min(page, (len(symbols)-1)/pageSize))
	start := page * pageSize
	out := make([]string, 0, min(pageSize+1, len(symbols)+1))
	add := func(symbol string) {
		if symbol == "" {
			return
		}
		for _, old := range out {
			if old == symbol {
				return
			}
		}
		out = append(out, symbol)
	}
	add(selected)
	for _, symbol := range symbols[start:min(start+pageSize, len(symbols))] {
		add(symbol)
	}
	return out
}
