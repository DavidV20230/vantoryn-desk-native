//go:build windows

package main

import (
	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func getWallpaper(path string) (wallBitmap, bool) {
	if path == "" {
		return wallBitmap{}, false
	}
	if strings.ToLower(filepath.Ext(path)) != ".jpg" && strings.ToLower(filepath.Ext(path)) != ".jpeg" && strings.ToLower(filepath.Ext(path)) != ".png" {
		return wallBitmap{}, false
	}
	info, e := os.Stat(path)
	if e != nil || info.IsDir() || info.Size() > 64<<20 {
		return wallBitmap{}, false
	}
	if b, ok := cachedWall[path]; ok && b.mod == info.ModTime().UnixNano() {
		return b, true
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		return wallBitmap{}, false
	}
	b, e := imagePixels(raw, true)
	if e != nil {
		return wallBitmap{}, false
	}
	b.mod = info.ModTime().UnixNano()
	cachedWall[path] = b
	return b, true
}

// Cache the high-quality, aspect-correct *rendered* bitmap for each widget
// size. Rendering a 4K wallpaper with HALFTONE on every 1-second tick caused
// large stalls while moving/resizing a collection of native GDI windows.
type wallpaperRenderKey struct {
	Path     string
	W, H     int
	Modified int64
}
type wallpaperRenderEntry struct {
	Bitmap uintptr
	Last   uint64
}

var pWallpaperDIB = gdi32.NewProc("CreateDIBSection")
var pWallpaperAlphaBlend = syscall.NewLazyDLL("msimg32.dll").NewProc("AlphaBlend")

var renderedWallpapers = map[wallpaperRenderKey]wallpaperRenderEntry{}
var wallpaperSequence uint64

const maxWallpaperRenders = 24

// During a live border drag, stretch the last cached frame cheaply instead
// of re-sampling the original 4K image for every one-pixel size increment.
// The next paint after WM_EXITSIZEMOVE refreshes the exact native-size image.
func drawWallpaperDuringResize(p *Canvas, path string, alpha uint8) {
	if alpha == 0 || path == "" {
		return
	}
	b, valid := cachedWall[path]
	if !valid {
		b, valid = getWallpaper(path)
	}
	if !valid {
		return
	}
	var selected wallpaperRenderKey
	best := int(^uint(0) >> 1)
	found := false
	for key, entry := range renderedWallpapers {
		if key.Path != path || key.Modified != b.mod || entry.Bitmap == 0 {
			continue
		}
		difference := absInt(key.W-p.W) + absInt(key.H-p.H)
		if difference < best {
			selected = key
			best = difference
			found = true
		}
	}
	if !found || (selected.W == p.W && selected.H == p.H) {
		// At the exact size blit the full cached frame, including its
		// neutral margins. Otherwise the first resize paint and subsequent
		// paints at the same size can alternate between different colors.
		drawWallpaperWithAlpha(p, path, alpha)
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(p.HDC)
	if mem == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(mem, renderedWallpapers[selected].Bitmap)
	srcX, srcY, srcW, srcH := fitImageContain(b.W, b.H, selected.W, selected.H)
	dstX, dstY, dstW, dstH := fitImageContain(b.W, b.H, p.W, p.H)
	if alpha == 255 {
		pSetStretchBltMode.Call(p.HDC, 3)
		pStretchBlt.Call(p.HDC, signed(dstX), signed(dstY), uintptr(dstW), uintptr(dstH), mem, signed(srcX), signed(srcY), uintptr(srcW), uintptr(srcH), SRCCOPY)
	} else {
		pWallpaperAlphaBlend.Call(p.HDC, signed(dstX), signed(dstY), uintptr(dstW), uintptr(dstH), mem, signed(srcX), signed(srcY), uintptr(srcW), uintptr(srcH), uintptr(uint32(alpha)<<16))
	}
	pSelectObject.Call(mem, old)
	pDeleteDC.Call(mem)
}
func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func drawWallpaperWithAlpha(p *Canvas, path string, alpha uint8) {
	if alpha == 0 {
		return
	}
	b, ok := getWallpaper(path)
	if !ok || len(b.Pixels) == 0 || p.W <= 0 || p.H <= 0 {
		return
	}
	key := wallpaperRenderKey{Path: path, W: p.W, H: p.H, Modified: b.mod}
	entry, exists := renderedWallpapers[key]
	if !exists {
		pixels := renderWallpaperPixels(b, p.W, p.H)
		if len(pixels) == 0 {
			return
		}
		// Create the backing bitmap from the actual pixels. Uploading a large
		// wallpaper via StretchDIBits into a compatible DC can yield no scanlines
		// on a newly shown window even while the small thumbnail succeeds.
		bmi := bitmapInfo{Size: 40, Width: int32(p.W), Height: -int32(p.H), Planes: 1, BitCount: 32}
		var bits unsafe.Pointer
		bitmap, _, _ := pWallpaperDIB.Call(p.HDC, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		if bitmap == 0 || bits == nil {
			if bitmap != 0 {
				pDeleteObject.Call(bitmap)
			}
			return
		}
		copy(unsafe.Slice((*byte)(bits), len(pixels)), pixels)
		entry = wallpaperRenderEntry{Bitmap: bitmap}
		renderedWallpapers[key] = entry
		if len(renderedWallpapers) > maxWallpaperRenders {
			var oldest wallpaperRenderKey
			var oldSeq uint64 = ^uint64(0)
			for k, v := range renderedWallpapers {
				if k != key && v.Last < oldSeq {
					oldest = k
					oldSeq = v.Last
				}
			}
			if oldSeq != ^uint64(0) {
				pDeleteObject.Call(renderedWallpapers[oldest].Bitmap)
				delete(renderedWallpapers, oldest)
			}
		}
	}
	wallpaperSequence++
	entry.Last = wallpaperSequence
	renderedWallpapers[key] = entry
	dc, _, _ := pCreateCompatibleDC.Call(p.HDC)
	if dc == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(dc, entry.Bitmap)
	if alpha == 255 {
		pBitBlt.Call(p.HDC, 0, 0, uintptr(p.W), uintptr(p.H), dc, 0, 0, SRCCOPY)
	} else {
		// BLENDFUNCTION: AC_SRC_OVER, 0, SourceConstantAlpha, 0.
		// Unlike WS_EX_LAYERED alpha, this only blends image pixels.
		pWallpaperAlphaBlend.Call(p.HDC, 0, 0, uintptr(p.W), uintptr(p.H),
			dc, 0, 0, uintptr(p.W), uintptr(p.H), uintptr(uint32(alpha)<<16))
	}
	pSelectObject.Call(dc, old)
	pDeleteDC.Call(dc)
}

func releaseWallpaperRenderCache() {
	for k, v := range renderedWallpapers {
		if v.Bitmap != 0 {
			pDeleteObject.Call(v.Bitmap)
		}
		delete(renderedWallpapers, k)
	}
}

type OPENFILENAMEW struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, FileExtension    uint16
	DefaultExt                   *uint16
	CustData, Hook               uintptr
	TemplateName                 *uint16
	Reserved                     uintptr
	ReservedFlags, FlagsEx       uint32
}

var comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
var pGetOpenFileName = comdlg32.NewProc("GetOpenFileNameW")

func nativeImagePickerPaths(buf []uint16) []string {
	var parts []string
	for len(buf) > 0 {
		end := 0
		for end < len(buf) && buf[end] != 0 {
			end++
		}
		if end == 0 {
			break
		}
		parts = append(parts, string(utf16.Decode(buf[:end])))
		if end == len(buf) {
			break
		}
		buf = buf[end+1:]
	}
	if len(parts) <= 1 {
		return parts
	}
	var result []string
	for _, name := range parts[1:] {
		if filepath.Base(name) == name && name != "." && name != ".." {
			result = append(result, filepath.Join(parts[0], name))
		}
	}
	return result
}

func openImagePickerPaths(owner uintptr, multiple bool) []string {
	label := uiPick("圖片", "图片", "Images", "画像")
	all := uiPick("所有檔案", "所有文件", "All files", "すべてのファイル")
	filter := utf16.Encode([]rune(label + " (*.png;*.jpg;*.jpeg)\x00*.png;*.jpg;*.jpeg\x00" + all + " (*.*)\x00*.*\x00\x00"))
	buf := make([]uint16, 32768)
	flags := uint32(0x00001000 | 0x00000800 | 0x00080000 | 0x00000008)
	if multiple {
		flags |= 0x00000200
	}
	title := uiPick("選擇 Vantoryn Desk 背景圖片", "选择 Vantoryn Desk 背景图片", "Choose Vantoryn Desk wallpapers", "Vantoryn Desk の背景画像を選択")
	dialog := OPENFILENAMEW{Size: uint32(unsafe.Sizeof(OPENFILENAMEW{})), Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &buf[0], MaxFile: uint32(len(buf)), Flags: flags, Title: str(title)}
	ok, _, _ := pGetOpenFileName.Call(uintptr(unsafe.Pointer(&dialog)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(buf)
	if ok == 0 {
		return nil
	}
	return nativeImagePickerPaths(buf)
}

func openImagePicker(owner uintptr) string {
	paths := openImagePickerPaths(owner, false)
	if len(paths) == 0 {
		return ""
	}
	path := paths[0]
	// Only check the header here; decoding the full photo before importing it
	// made the native file-picker appear frozen and decoded the photo twice.
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() && info.Size() > 0 && info.Size() <= 64<<20 {
		if input, e := os.Open(path); e == nil {
			meta, _, parseErr := image.DecodeConfig(input)
			input.Close()
			if parseErr == nil && meta.Width > 0 && meta.Height > 0 && int64(meta.Width)*int64(meta.Height) <= 48000000 {
				return path
			}
		}
	}
	message(owner, "背景圖片", "圖片無法讀取，請選擇 64 MB 以下、4800 萬像素內的 JPG 或 PNG。")
	return ""
}

func (a *Application) setBackground(id string) {
	owner := a.hwnd
	if id != "" && a.handles[id] != 0 {
		owner = a.handles[id]
	}
	a.setBackgroundFrom(id, owner)
}

func (a *Application) setBackgroundFrom(id string, owner uintptr) {
	if id == "" {
		paths := openImagePickerPaths(owner, true)
		if len(paths) == 0 {
			return
		}
		accepted, _, err := a.importPersonalBackgrounds(paths)
		if err != nil || accepted == 0 {
			message(owner, uiPick("背景圖片", "背景图片", "Wallpaper", "背景画像"), uiPick("無法新增圖片，原背景已保留。", "无法添加图片，原背景已保留。", "No images could be added. Your existing wallpaper was kept.", "画像を追加できませんでした。現在の背景は変更していません。"))
		}
		return
	}
	selected := openImagePicker(owner)
	if selected == "" {
		return
	}
	settingsPath := a.store.Path
	imported, err := importBackgroundCopy(selected, filepath.Join(filepath.Dir(settingsPath), "backgrounds"))
	if err != nil {
		message(a.hwnd, "背景圖片", "無法匯入背景："+err.Error())
		return
	}
	selected = imported
	if _, valid := getWallpaper(selected); !valid {
		message(owner, "背景圖片", "匯入的圖片無法解碼，原背景已保留。")
		return
	}
	if err := a.store.Update(func(c *state.Config) { c.ApplyWidgetBackground(id, selected) }); err != nil {
		message(owner, "背景圖片", "無法儲存背景："+err.Error())
		return
	}
	pruneWallpapers(a.store.Snapshot())
	// Paint the updated photo before returning to the widget.
	if hwnd := a.handles[id]; hwnd != 0 {
		invalidate(hwnd)
		pUpdateWindow.Call(hwnd)
	}
	invalidate(a.hwnd)
	pUpdateWindow.Call(a.hwnd)
}

func pruneWallpapers(c state.Config) {
	keep := map[string]bool{c.BackgroundPath: true}
	for _, w := range c.Widgets {
		if w.BackgroundPath != "" {
			keep[w.BackgroundPath] = true
		}
	}
	for path := range cachedWall {
		if !keep[path] {
			delete(cachedWall, path)
		}
	}
	for key, entry := range renderedWallpapers {
		if !keep[key.Path] {
			pDeleteObject.Call(entry.Bitmap)
			delete(renderedWallpapers, key)
		}
	}
}
