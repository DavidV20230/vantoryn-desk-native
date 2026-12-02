package main

import (
	"embed"
	"encoding/json"
)

//go:embed locales/*.json
var bundledUILanguages embed.FS

func loadBundledUILanguages() {
	for i, lang := range []string{"zh-CN", "en", "ja"} {
		b, e := bundledUILanguages.ReadFile("locales/" + lang + ".json")
		if e != nil {
			continue
		}
		labels := make(map[string]string)
		if json.Unmarshal(b, &labels) != nil {
			continue
		}
		for k, label := range labels {
			if label == "" {
				continue
			}
			tr := uiLookup[k]
			tr[i] = label
			uiLookup[k] = tr
		}
	}
}
