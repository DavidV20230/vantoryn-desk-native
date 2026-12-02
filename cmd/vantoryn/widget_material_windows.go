//go:build windows

package main

// The tool keeps its badge and own engraving; the active theme supplies the
// material outside and around it. This never shifts the interactive regions.
func materialPlate(p *Canvas, r pickerRect, face uintptr) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w < 5 || h < 5 {
		return
	}
	k := min(13, min(w/6, h/4))
	switch studioStyle {
	case "prism", "tea", "ticket":
		extraThemeShape(p, r, studioStyle, mixComic(face, comicTrim, 105))
		extraThemeShape(p, pickerRect{x + 2, y + 2, w - 4, h - 4}, studioStyle, face)
		widgetMaterialEdge(p, pickerRect{x + k, y + 3, w - 2*k, 5}, comicTrim)
	case "tankobon", "pageflip", "ending", "arcade":
		cardSilhouette(p, r, studioStyle, mixComic(face, comicTrim, 134))
		cardSilhouette(p, pickerRect{x + 2, y + 2, w - 4, h - 4}, studioStyle, face)
	case "manga":
		p.rounded(x, y, w, h, min(12, h/3), mixComic(face, comicTrim, 88))
		p.rounded(x+1, y+1, w-2, h-2, min(11, h/3), face)
		widgetMaterialEdge(p, pickerRect{x + k, y + 2, w - 2*k, 5}, comicTrim)
	case "neon":
		p.comicCut(x, y, w, h, max(2, k), face)
		p.line(x+k, y+1, x+w-k, y+1, mixComic(face, comicMint, 84), 1)
	case "linen":
		p.rounded(x, y, w, h, 4, mixComic(face, comicPaper, 49))
		p.rounded(x+1, y+1, w-2, h-2, 3, face)
	case "mochi":
		p.rounded(x, y, w, h, min(h/2, 22), mixComic(face, comicPink, 82))
		p.rounded(x+2, y+2, w-4, h-4, min(h/2, 20), face)
		p.rounded(x+k, y+3, w-2*k, min(3, h/5), 2, mixComic(face, comicPaper, 45))
	case "pixel":
		studioShape(p, x, y, w, h, 3, mixComic(face, comicMint, 97))
		studioShape(p, x+2, y+2, w-4, h-4, 2, face)
	case "sakura":
		p.rounded(x, y, w, h, min(17, h/2), face)
		p.line(x+k, y+h-3, x+w-k, y+h-3, mixComic(face, comicPink, 140), 1)
	case "mecha":
		p.comicCut(x, y, w, h, max(2, k+1), mixComic(face, comicTrim, 92))
		p.comicCut(x+2, y+2, w-4, h-4, max(2, k-1), face)
		p.fill(x+1, y+h/3, 4, max(2, h/3), comicTrim)
		p.fill(x+w-5, y+h/3, 4, max(2, h/3), comicTrim)
	case "print":
		p.fill(x, y, w, h, mixComic(face, comicGold, 56))
		p.fill(x+1, y+3, w-2, h-6, face)
	default:
		p.comicCut(x, y, w, h, max(2, k-2), face)
		p.line(x+k, y+h-3, x+w-k, y+h-3, mixComic(face, comicMint, 140), 1)
	}
}

func widgetMaterialEdge(p *Canvas, r pickerRect, c uintptr) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	if w < 28 || h < 4 {
		return
	}
	faint := mixComic(comicBase, c, 110)
	rail := mixComic(comicBase, c, 175)
	switch studioStyle {
	case "prism", "tea", "ticket":
		extraThemeTrim(studioStyle, w, h, .55, .4, func(a, b, ww, hh int) {
			z := intersectComicRect(pickerRect{x + a, y + b, ww, hh}, r)
			p.fill(z.X, z.Y, z.W, z.H, rail)
		})
	case "manga":
		for i := 0; i < 3; i++ {
			cx := x + 5 + i*8
			p.circle(cx, y+h/2, 1+i/2, rail)
		}
		p.fill(x+4, y+h-2, min(w-8, 23), 1, faint)
	case "neon":
		p.line(x, y+h-2, x+w/3, y+h-2, rail, 1)
		p.line(x+w/3, y+h-2, x+w/3+min(8, h-1), y+1, rail, 1)
		p.line(x+w/3+min(8, h-1), y+1, x+w-4, y+1, rail, 1)
		p.fill(x+w-5, y, 4, 3, rail)
	case "linen":
		p.fill(x, y+h/2, w, 1, faint)
		p.fill(x+w-6, y+h/2-1, 6, 3, rail)
	case "mochi":
		for i := 0; i < 4; i++ {
			p.circle(x+5+i*(w-10)/4, y+h/2, min(h/2, 1+i), rail)
		}
	case "pixel":
		for i := 0; i < min(11, w/6); i++ {
			p.fill(x+i*6, y+h-2-i%2*2, 4, 2, rail)
		}
	case "sakura":
		for i := 0; i < 3; i++ {
			d := i * (w - 8) / 3
			p.line(x+d, y+h-2, x+d+4, y+1, rail, 2)
			p.fill(x+d+4, y+1, 2, 2, faint)
		}
	case "mecha":
		p.fill(x, y, w/4, 2, rail)
		p.fill(x+w*3/4, y+h-2, w/4, 2, rail)
		for i := 0; i < 3; i++ {
			p.fill(x+w/2+i*4-5, y+h/2-1, 2, 2, rail)
		}
	case "print":
		p.fill(x, y+h-1, w, 1, rail)
		for i := 0; i < w-2; i += 4 {
			p.fill(x+i, y+1+i%3, 2, 1, rail)
		}
	default:
		p.line(x, y+h-2, x+w-6, y+1, faint, 1)
		p.circle(x+w-7, y+h/2, 2, rail)
	}
}

func drawWidgetShell(p *Canvas, personal bool) {
	if p.W < 130 || p.H < 92 || p.tool.mark == toolNone {
		return
	}
	w, h := p.W, p.H
	if !personal {
		face := mixComic(backdrop, toolAccent(p.tool), 22)
		materialPlate(p, pickerRect{5, 53, w - 10, h - 60}, face)
	}
	widgetMaterialEdge(p, pickerRect{16, h - 7, min(94, w-30), 5}, toolAccent(p.tool))
}

func badgeMaterial(p *Canvas, r pickerRect, c uintptr) {
	if r.W < 22 || r.H < 20 {
		return
	}
	widgetMaterialEdge(p, pickerRect{r.X + 5, r.Y + r.H - 6, r.W - 10, 4}, c)
}
