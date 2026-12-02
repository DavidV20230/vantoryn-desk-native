//go:build windows

package main

import (
	"embed"
	"image"
	"image/png"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

// Each file contains antialiased coverage at each native size from 16 through 32.
//
//go:embed icons/*.png
var iconArt embed.FS

var iconNames = map[string]string{
	"dock": "layout-grid", "clock": "clock-3", "crypto": "bitcoin", "weather": "cloud-sun",
	"news": "newspaper", "system": "activity", "gaming": "gauge",
	"cleaner": "brush", "todo": "list-checks", "note": "notebook-pen", "focus": "timer",
	"calendar": "calendar-days", "dnd": "moon", "stocks": "chart-no-axes-combined", "market": "chart-no-axes-combined",
	"web": "globe", "web_add": "plus", "play": "play", "music": "music", "book": "book-open",
	"work": "briefcase-business", "workbench": "briefcase-business", "star": "star", "report": "chart-column",
}
var iconMasks = map[string]*image.Gray{}

func loadIconMask(name string) *image.Gray {
	if mask := iconMasks[name]; mask != nil {
		return mask
	}
	f, err := iconArt.Open("icons/" + name + ".png")
	if err != nil {
		return nil
	}
	img, err := png.Decode(f)
	f.Close()
	if err != nil {
		return nil
	}
	mask, _ := img.(*image.Gray)
	if mask != nil {
		iconMasks[name] = mask
	}
	return mask
}

func drawToolIcon(p *Canvas, id string, cx, cy, size int, fg uintptr) {
	var batch pickerIconBatch
	defer batch.close()
	n := min(32, max(16, size))
	drawToolGlyph(p, &batch, id, cx-n/2, cy-n/2, n, fg)
}
func drawCollapsedIcon(p *Canvas, c state.Config, id string) {
	fx := p.comicInput(pickerRect{0, 0, edgeTabW, edgeTabH})
	drawCollapsedTabShell(p, studioStyle, fx)
	// Use the same span data for the transparent glyph as the desktop region.
	// This also keeps antialiasing inside the silhouette in an offscreen buffer.
	art := tabArtwork(studioStyle)
	slot := art.glyph
	if slot.size == 0 {
		return
	}
	reg := tabRegion(art.outer)
	if reg == 0 {
		return
	}
	defer pDeleteObject.Call(reg)
	if saved, _, _ := pSaveDC.Call(p.HDC); saved != 0 {
		defer pRestoreDC.Call(p.HDC, saved)
		if ok, _, _ := pExtSelectClipRgn.Call(p.HDC, reg, 1); ok != 0 { // RGN_AND
			var batch pickerIconBatch
			defer batch.close()
			drawToolGlyph(p, &batch, configuredToolIconID(c, id), slot.x, slot.y, slot.size, comicPaper)
		}
	}
}
func drawConfiguredToolIcon(p *Canvas, c state.Config, id string, cx, cy, size int, fg uintptr) {
	drawToolIcon(p, configuredToolIconID(c, id), cx, cy, size, fg)
}

func configuredToolIconID(c state.Config, id string) string {
	if state.IsWebID(id) {
		if site := c.Website(id); state.ValidWebIcon(site.Icon) {
			id = site.Icon
		} else {
			id = "web"
		}
	}
	return id
}
