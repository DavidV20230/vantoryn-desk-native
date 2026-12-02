package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var displayLanguage = "zh-TW"

func uiLanguage() string { return displayLanguage }
func uiSetLanguage(s string) {
	switch s {
	case "zh-CN", "en", "ja":
		displayLanguage = s
	default:
		displayLanguage = "zh-TW"
	}
}
func uiPick(tw, cn, en, ja string) string {
	switch uiLanguage() {
	case "zh-CN":
		return cn
	case "en":
		return en
	case "ja":
		return ja
	}
	return tw
}
func uiLangIndex() int {
	switch uiLanguage() {
	case "zh-CN":
		return 0
	case "en":
		return 1
	case "ja":
		return 2
	}
	return -1
}

type uiTemplate struct {
	literal    string
	translated [3]string
	rx         *regexp.Regexp
	parts      int
}

var (
	uiFormats      = make(map[string][]uiTemplate)
	uiLookup       = make(map[string][3]string)
	uiFormatCode   = regexp.MustCompile("%(?:%|[-+#0 ]*[0-9]*(?:\\.[0-9]+)?[sqvdfgXx])")
	uiCatalogReady = false
)

func uiBuildCatalog() {
	if uiCatalogReady {
		return
	}
	uiCatalogReady = true
	for _, catalog := range []map[string][3]string{uiWidgetCatalog, uiMarketCatalog, uiBaseCatalog, uiGlobalDataCatalog, uiLiveSwitchCatalog, uiAuditCatalog} {
		for k, v := range catalog {
			uiLookup[k] = v
		}
	}
	loadBundledUILanguages()
	for k, v := range uiLookup {
		matches := uiFormatCode.FindAllStringIndex(k, -1)
		if len(matches) == 0 {
			continue
		}
		parts := 0
		last := 0
		pattern := "(?s)^"
		good := true
		for _, c := range matches {
			pattern += regexp.QuoteMeta(k[last:c[0]])
			token := k[c[0]:c[1]]
			switch token[len(token)-1] {
			case '%':
				pattern += "%"
			case 'd', 'x', 'X':
				pattern += "([+-]?[0-9A-Fa-f,]+)"
				parts++
			case 'f', 'g':
				pattern += "([+-]?[0-9,.eE+-]+)"
				parts++
			default:
				pattern += "(.*?)"
				parts++
			}
			last = c[1]
		}
		if parts == 0 {
			continue
		}
		for _, v0 := range v {
			n := 0
			for _, t := range uiFormatCode.FindAllString(v0, -1) {
				if t != "%%" {
					n++
				}
			}
			if n != parts {
				good = false
			}
		}
		if !good {
			continue
		}
		prefix := ""
		if matches[0][0] > 0 {
			prefix = firstRune(k)
		}
		uiFormats[prefix] = append(uiFormats[prefix], uiTemplate{k, v, regexp.MustCompile(pattern + regexp.QuoteMeta(k[last:]) + "$"), parts})
	}
	for k, r := range uiFormats {
		sort.Slice(r, func(i, j int) bool { return len(r[i].literal) > len(r[j].literal) })
		uiFormats[k] = r
	}
}
func firstRune(s string) string {
	for _, r := range s {
		return string(r)
	}
	return ""
}
func uiText(s string) string {
	i := uiLangIndex()
	if i < 0 || s == "" || strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) }) < 0 {
		return s
	}
	uiBuildCatalog()
	if v, ok := uiLookup[s]; ok && v[i] != "" {
		return v[i]
	}
	if !strings.ContainsAny(s, "0123456789·｜ |：:（）()—%") {
		return s
	}
	for _, key := range []string{firstRune(s), ""} {
		for _, pat := range uiFormats[key] {
			hit := pat.rx.FindStringSubmatch(s)
			if len(hit) != pat.parts+1 {
				continue
			}
			n := 0
			return uiFormatCode.ReplaceAllStringFunc(pat.translated[i], func(x string) string {
				if x == "%%" {
					return "%"
				}
				n++
				return hit[n]
			})
		}
	}
	return s
}
