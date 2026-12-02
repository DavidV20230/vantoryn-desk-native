//go:build windows

package main

const sceneCacheLimit = 24

type sceneCacheKey struct {
	name        string
	w, h, alpha int
	bg          uintptr
}
type sceneCacheItem struct {
	key sceneCacheKey
	art studioBuffer
}

var studioScenes []sceneCacheItem
var setSceneBrushOrigin = gdi32.NewProc("SetBrushOrgEx")

func clearStudioSceneCache() {
	for i := range studioScenes {
		studioScenes[i].art.clear()
	}
	studioScenes = nil
}

func drawStudioScene(p *Canvas, r pickerRect, key string, alpha int) {
	if sceneFor(key).label == "" || r.W < 22 || r.H < 16 || alpha <= 0 {
		return
	}
	// Large compositions are cached at native resolution. Don't allocate
	// unbounded buffers when the user stretches across multiple displays.
	if int64(r.W)*int64(r.H) > 1250000 {
		renderStudioScene(p, r, key, alpha, 1)
		return
	}
	id := sceneCacheKey{key, r.W, r.H, alpha, backdrop}
	for i := range studioScenes {
		if studioScenes[i].key == id {
			pBitBlt.Call(p.HDC, signed(r.X), signed(r.Y), uintptr(r.W), uintptr(r.H), studioScenes[i].art.dc, 0, 0, SRCCOPY)
			return
		}
	}
	var lo studioBuffer
	if !lo.open(p.HDC, r.W, r.H) {
		renderStudioScene(p, r, key, alpha, 1)
		return
	}
	defer func() { lo.clear() }()
	canvas := &Canvas{HDC: lo.dc, W: r.W, H: r.H}
	renderStudioScene(canvas, pickerRect{0, 0, r.W, r.H}, key, alpha, 1)
	pixels := r.W * r.H
	for _, v := range studioScenes {
		pixels += v.key.w * v.key.h
	}
	for len(studioScenes) > 0 && (len(studioScenes) >= sceneCacheLimit || pixels > 4500000) {
		v := &studioScenes[0]
		pixels -= v.key.w * v.key.h
		v.art.clear()
		copy(studioScenes, studioScenes[1:])
		studioScenes = studioScenes[:len(studioScenes)-1]
	}
	pBitBlt.Call(p.HDC, signed(r.X), signed(r.Y), uintptr(r.W), uintptr(r.H), lo.dc, 0, 0, SRCCOPY)
	studioScenes = append(studioScenes, sceneCacheItem{id, lo})
	lo = studioBuffer{}
}
