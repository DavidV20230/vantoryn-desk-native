//go:build windows

package main

// Each desktop preset has a hand-drawn two-ink stamp. The clock, focus,
// and break symbols stay readable while the material and scenery change.
var reminderStamps = map[string][7]string{
	"manga":      {"....o....", "...###.o.", "..#...#..", "o#######o", "..#...#..", ".o.###...", "....o...."},
	"neon":       {"o##...##o", "..#...#..", "..##o##..", "....#....", "..##o##..", "..#...#..", "o##...##o"},
	"linen":      {"########.", "#......#.", "#.###..#.", "#.#..#.#.", "#.###..#.", "#...o..#.", "########."},
	"mochi":      {".........", "..oo.oo..", ".#######.", "##o###o##", "#########", ".#####.#.", "..#####.."},
	"prism":      {"....#....", "...#o#...", "..#oo##..", ".#oo#..#.", "..#o#.#..", "...###...", "....#...."},
	"tea":        {"....o....", "...o.....", ".........", ".#######.", ".#.....#.", "..#####..", "...###..."},
	"ticket":     {"#########", "#.o.o.o.#", "o.......o", "..#####..", "o.......o", "#.o.o.o.#", "#########"},
	"pixel":      {".#######.", "#########", "##o...o##", "##.....##", "##.ooo.##", "##.....##", ".#######."},
	"ink":        {"...#.....", "..##...o.", ".##...ooo", ".#.....o.", ".##......", "..#####..", "...###..."},
	"sakura":     {"....o....", ".oo.#.oo.", "..####...", "o##o#o##o", "...####..", ".oo.#.oo.", "....o...."},
	"mecha":      {"##.....##", ".###.###.", "..#####..", ".#oo#oo#.", ".#######.", "..#.#.#..", "...###..."},
	"print":      {".#...o.#.", "o#..o#.#o", "..#.#.#..", "...###...", ".o#####o.", "o#.###.#o", "...#.#..."},
	"tankobon":   {"....o....", "...o#o...", "..#####..", ".##o#o##.", "#########", ".##ooo##.", "..#####.."},
	"pageflip":   {"#......o.", "####..o..", ".#..##...", "..###.###", "...#o###.", "....##...", "....#...."},
	"ending":     {"....o....", "...ooo...", "..ooooo..", ".#######.", "#.#.#.#.#", ".#######.", "...###..."},
	"arcade":     {"#########", "#oo.....#", "...####.#", "###...#.#", "#.#.o.#.#", "#.#...o.#", "#.#######"},
	"blockcraft": {"..#####..", ".#..o..#.", "#oo#...o#", "#...#...#", "#...#...#", ".#..#..#.", "..#####.."},
	"music":      {"..#####..", ".#.....#.", "#.#####.#", "#.#.o.#.#", "#.#####.#", ".#.....#.", "..#####.."},
	"shop":       {".#######.", "o#o#o#o#o", "#########", ".#.....#.", ".#.##o.#.", ".#.###.#.", ".#######."},
	"rain":       {".o..o..o.", "o..o..o..", "...###...", ".#######.", "#########", "....#....", "..###...."},
}

func reminderThemeStamp(theme string) [7]string {
	if stamp, ok := reminderStamps[theme]; ok {
		return stamp
	}
	return reminderStamps["ink"]
}

func reminderThemeShell(p *Canvas, theme string, kind timedReminderKind, accent uintptr) uintptr {
	w, h := p.W, p.H
	material := mixComic(card, accent, 26)
	ink := mixComic(comicInk, accent, 22)
	rim := mixComic(comicBase, comicTrim, 148)
	p.fill(0, 0, w, h, rim)
	p.rounded(1, 1, w-2, h-2, 16, comicBase)
	plate := pickerRect{12, 12, w - 24, 112}
	cardSilhouette(p, plate, theme, mixComic(material, comicTrim, 146))
	cardSilhouette(p, pickerRect{14, 14, w - 28, 108}, theme, material)
	face := pickerRect{19, 24, 63, 85}
	cardSilhouette(p, face, theme, mixComic(ink, accent, 115))
	cardSilhouette(p, pickerRect{21, 26, 59, 81}, theme, ink)
	widgetMaterialEdge(p, pickerRect{26, 31, 49, 5}, accent)
	widgetMaterialEdge(p, pickerRect{26, 94, 49, 5}, accent)
	// Keep decorative linework below the label and above the buttons.
	rail := pickerRect{19, 128, w - 78, 10}
	p.line(19, 137, w-79, 137, mixComic(comicBase, comicTrim, 95), 1)
	paintStudioTrack(p.HDC, rail, mixComic(comicBase, accent, 174), func(emit studioTrackSink) {
		studioThemeTrack(theme, rail.W, rail.H, .23+float64(kind)*.11, 0, emit)
	})
	for j, row := range reminderThemeStamp(theme) {
		for i, key := range row {
			color := accent
			if key == 'o' {
				color = comicPaper
			}
			if key != '.' {
				p.fill(w-60+i*4, 115+j*4, 3, 3, color)
			}
		}
	}
	return ink
}
