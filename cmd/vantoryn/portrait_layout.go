package main

func studioPhotoButton(r pickerRect) pickerRect {
	if r.W < 8 || r.H < 20 {
		return pickerRect{}
	}
	h := min(28, max(23, r.H/5))
	return pickerRect{r.X, r.Y + r.H - h, r.W, h}
}

// The portrait shares the same horizontal centerline as the panel and CTA.
func mimiCardArtwork(card pickerRect, messageTop int) pickerRect {
	shadow := 0
	inner := pickerRect{card.X + 7, card.Y + 26, card.W - shadow - 14, max(0, messageTop-card.Y-34)}
	x, y, w, h := fitImageContain(1, 1, inner.W, inner.H)
	return pickerRect{inner.X + x, inner.Y + y, w, h}
}
