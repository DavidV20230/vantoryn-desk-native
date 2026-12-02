//go:build windows

package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/DavidV20230/vantoryn-desk-native-recovery/internal/state"
)

func (a *Application) personalBackgroundDirectory() string {
	return filepath.Join(filepath.Dir(a.store.Path), "backgrounds")
}

// Save a complete batch in one atomic configuration write. Invalid files
// never displace the existing wallpaper; identical managed images reuse a slot.
func (a *Application) importPersonalBackgrounds(paths []string) (int, int, error) {
	next := a.store.Snapshot()
	folder := a.personalBackgroundDirectory()
	first := ""
	accepted, skipped := 0, 0
	for _, source := range paths {
		if len(next.PersonalBackgrounds) >= state.MaxPersonalBackgrounds {
			skipped++
			continue
		}
		if !state.IsPersonalBackgroundPath(source) {
			skipped++
			continue
		}
		saved, err := importBackgroundCopy(source, folder, func(data []byte, dst string) error {
			if next.PersonalBackgroundIndex(dst) >= 0 {
				return fmt.Errorf("duplicate background")
			}
			return savePersonalPreview(bytes.NewReader(data), managedPersonalPreview(folder, dst))
		})
		if err != nil {
			skipped++
			continue
		}
		if _, err = importBackgroundCopy(saved, filepath.Join(folder, "recovery")); err != nil {
			skipped++
			continue
		}
		if _, err = next.AddPersonalBackground(state.PersonalBackground{Path: saved, Name: filepath.Base(source)}); err != nil {
			skipped++
			continue
		}
		if first == "" {
			first = saved
		}
		accepted++
	}
	if first == "" {
		return 0, skipped, nil
	}
	next.SelectPersonalBackground(first)
	return accepted, skipped, a.commitPersonalAppearance(next)
}

func (a *Application) changePersonalBackground(path string, remove bool) error {
	next := a.store.Snapshot()
	if remove {
		if !next.RemovePersonalBackground(path) {
			return fmt.Errorf("background not found")
		}
	} else {
		if !next.SelectPersonalBackground(path) {
			return fmt.Errorf("background not found")
		}
		if _, ok := getWallpaper(next.BackgroundPath); !ok {
			return fmt.Errorf("image unavailable")
		}
	}
	return a.commitPersonalAppearance(next)
}

func (a *Application) commitPersonalAppearance(next state.Config) error {
	if err := a.store.ReplaceConfig(next); err != nil {
		return err
	}
	pruneWallpapers(a.store.Snapshot())
	invalidate(a.hwnd)
	for hwnd := range a.windows {
		invalidate(hwnd)
	}
	for _, hwnd := range a.handles {
		invalidate(hwnd)
	}
	return nil
}

func personalGalleryLabel(item state.PersonalBackground, index int) string {
	if name := strings.TrimSpace(item.Name); name != "" {
		return name
	}
	return fmt.Sprintf(uiPick("自選圖片 %d", "自选图片 %d", "Personal image %d", "マイ画像 %d"), index+1)
}

var galleryPreviewRecency = map[string]uint64{}
var galleryPreviewClock uint64

func releasePersonalGalleryPreviews() {
	for k := range galleryPreviewRecency {
		delete(cachedWall, k)
		delete(galleryPreviewRecency, k)
	}
}

func drawPersonalGalleryPreview(a *Application, p *Canvas, art pickerRect, path string, base uintptr) bool {
	if !state.IsPersonalBackgroundPath(path) {
		return false
	}
	preview := managedPersonalPreview(a.personalBackgroundDirectory(), path)
	if err := ensurePersonalPreview(path, preview); err != nil {
		return false
	}
	if _, ok := getWallpaper(preview); !ok {
		return false
	}
	var plate studioBuffer
	if !plate.open(p.HDC, art.W, art.H) {
		return false
	}
	defer plate.clear()
	thumb := &Canvas{HDC: plate.dc, W: art.W, H: art.H}
	thumb.fill(0, 0, art.W, art.H, base)
	drawWallpaperWithAlpha(thumb, preview, 255)
	pBitBlt.Call(p.HDC, signed(art.X), signed(art.Y), uintptr(art.W), uintptr(art.H), plate.dc, 0, 0, SRCCOPY)
	galleryPreviewClock++
	galleryPreviewRecency[preview] = galleryPreviewClock
	if len(galleryPreviewRecency) > 10 {
		oldest := preview
		for k, n := range galleryPreviewRecency {
			if n < galleryPreviewRecency[oldest] {
				oldest = k
			}
		}
		delete(cachedWall, oldest)
		delete(galleryPreviewRecency, oldest)
	}
	return true
}

func galleryPersonalActivate(hwnd uintptr, index int) {
	if index >= galleryRemoveFirst {
		i := index - galleryRemoveFirst
		if i < 0 || i >= len(gallery.items) {
			return
		}
		item := gallery.items[i]
		if gallery.removeArmed != item.Path {
			gallery.removeArmed = item.Path
			gallery.notice = uiPick("再點一次確認移除；不會刪除原始檔。", "再次点击确认移除；不会删除原文件。", "Click again to remove. The original file is kept.", "もう一度クリックで削除します。元の画像は残します。")
			invalidate(hwnd)
			return
		}
		gallery.removeArmed = ""
		if err := app.changePersonalBackground(item.Path, true); err != nil {
			gallery.notice = uiPick("無法移除圖片，清單未變更。", "无法移除图片，列表未变更。", "Could not remove the image; the list was not changed.", "画像を削除できませんでした。一覧は変更していません。")
		} else {
			gallery.items = app.store.Snapshot().PersonalBackgrounds
			gallery.notice = uiPick("已從清單移除，原始檔不受影響。", "已从列表移除，原文件不受影响。", "Removed from the gallery. The original file is unchanged.", "一覧から削除しました。元の画像は変更していません。")
			gallery.focus = -1
			gallerySetScroll(hwnd, gallery.scroll)
		}
		invalidate(hwnd)
		return
	}
	gallery.removeArmed = ""
	i := index - galleryFirst
	if i < 0 || i > len(gallery.items) {
		return
	}
	if i == len(gallery.items) {
		paths := openImagePickerPaths(hwnd, true)
		if len(paths) == 0 {
			invalidate(hwnd)
			return
		}
		accepted, skipped, err := app.importPersonalBackgrounds(paths)
		switch {
		case err != nil || accepted == 0:
			gallery.notice = uiPick("沒有新增圖片。請檢查檔案格式、大小或清單容量。", "没有添加图片。请检查文件格式、大小或列表容量。", "No images added. Check file format, size or gallery capacity.", "画像を追加できませんでした。形式、サイズ、一覧の空きを確認してください。")
		default:
			c := app.store.Snapshot()
			gallery.items = c.PersonalBackgrounds
			gallery.notice = fmt.Sprintf(uiPick("已匯入 %d 張・略過 %d 張", "已导入 %d 张・跳过 %d 张", "Imported %d · skipped %d", "%d 枚を追加・%d 枚をスキップ"), accepted, skipped)
			w, h := getClient(hwnd)
			chosen := galleryFirst + c.PersonalBackgroundIndex(c.BackgroundPath)
			gallery.scroll = galleryRevealTile(w, h, true, chosen, gallery.scroll, galleryPersonalCount()...)
		}
		invalidate(hwnd)
		return
	}
	if err := app.changePersonalBackground(gallery.items[i].Path, false); err != nil {
		gallery.notice = uiPick("這張圖片目前無法開啟，原背景已保留。", "这张图片目前无法打开，原背景已保留。", "This image is unavailable; the current wallpaper was kept.", "この画像を開けません。現在の背景は変更していません。")
	} else {
		gallery.notice = uiPick("已套用這張圖片。", "已套用这张图片。", "Wallpaper applied.", "背景を適用しました。")
	}
	invalidate(hwnd)
}

func paintPersonalGalleryCard(p *Canvas, r pickerRect, cfg state.Config, k, i int) {
	if k < 0 || k >= len(gallery.items) {
		return
	}
	item := gallery.items[k]
	selected := cfg.ComicBackdrop == "" && state.EqualPersonalBackground(cfg.BackgroundPath, item.Path)
	drawFrame, base := border, comicBase
	if selected {
		drawFrame = comicGold
	}
	if i == gallery.hot || i == gallery.focus {
		base = comicBlue
	}
	if i == gallery.press {
		base = comicBlueHi
	}
	cardSilhouette(p, r, studioStyle, drawFrame)
	cardSilhouette(p, pickerRect{r.X + 2, r.Y + 2, r.W - 4, r.H - 4}, studioStyle, base)
	art := pickerRect{r.X + 10, r.Y + 6, r.W - 20, r.H - 45}
	p.fill(art.X, art.Y, art.W, art.H, mixComic(base, comicInk, 110))
	if !drawPersonalGalleryPreview(app, p, art, item.Path, base) {
		p.fitLabel(uiPick("圖片暫不可用", "图片暂不可用", "Image unavailable", "画像を利用できません"), pickerRect{art.X + 4, art.Y + 4, art.W - 8, art.H - 8}, 15, 10, comicPaper, true, DT_CENTER)
	}
	rm := galleryPersonalRemoveRect(r)
	x := r.X + 13
	if selected {
		const badgeW = 23
		p.rounded(x, rm.Y+2, badgeW, rm.H-4, 5, comicGold)
		p.text("✓", x, rm.Y+1, badgeW, rm.H-2, 15, comicInk, true, DT_CENTER|DT_VCENTER|DT_SINGLELINE)
		x += badgeW + 6
	}
	p.fitLabel(personalGalleryLabel(item, k), pickerRect{x, rm.Y, rm.X - x - 8, rm.H}, 15, 10, comicPaper, true, DT_LEFT)
	removeBase := cardAlt
	removeLabel := uiPick("移除", "移除", "Remove", "削除")
	if gallery.removeArmed == item.Path {
		removeBase = comicBlue
		removeLabel = uiPick("確認移除", "确认移除", "Confirm", "削除確認")
	}
	if gallery.hot == galleryRemoveFirst+k || gallery.press == galleryRemoveFirst+k {
		removeBase = comicBlueHi
	}
	p.rounded(rm.X, rm.Y, rm.W, rm.H, 6, removeBase)
	p.fitLabel(removeLabel, pickerRect{rm.X + 4, rm.Y, rm.W - 8, rm.H}, 14, 9, comicPaper, true, DT_CENTER)
}
