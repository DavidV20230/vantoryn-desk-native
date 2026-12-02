//go:build windows && mimipreview

package main

import "os"

// Opt-in QA build captures exactly the premultiplied bytes accepted by Windows.
func init() {
	path := os.Getenv("MIMI_QA_FRAME")
	if path == "" {
		return
	}
	mimiPetPreviewFrame = func(data []byte) {
		if os.WriteFile(path+".next", data, 0600) == nil {
			_ = os.Rename(path+".next", path)
		}
	}
}
