package main

import "strings"

// Foreground capture measures a visible app's actual Present events. Unlike
// game mode, it does not use startup libraries, full-screen heuristics, or
// background-process searches.
func foregroundFPSCandidate(exe, title string, width, height int) bool {
	if width < 160 || height < 90 || strings.TrimSpace(title) == "" {
		return false
	}
	name := normalizedFPSExecutable(exe)
	if !strings.HasSuffix(name, ".exe") {
		return false
	}
	switch name {
	case "explorer.exe", "dwm.exe", "sihost.exe", "winlogon.exe",
		"lockapp.exe", "applicationframehost.exe", "textinputhost.exe", "searchhost.exe",
		"searchapp.exe", "shellexperiencehost.exe", "startmenuexperiencehost.exe",
		"runtimebroker.exe", "systemsettings.exe", "widgets.exe", "taskmgr.exe",
		"gamebar.exe", "gamebarftserver.exe", "gamebarpresencewriter.exe":
		return false
	}
	return true
}

func normalizedFPSExecutable(exe string) string {
	exe = strings.TrimSpace(exe)
	if i := strings.LastIndexAny(exe, `/\`); i >= 0 {
		exe = exe[i+1:]
	}
	return strings.ToLower(exe)
}

func chromiumFPSExecutable(exe string) bool {
	switch normalizedFPSExecutable(exe) {
	case "chrome.exe", "chromium.exe", "msedge.exe", "brave.exe", "opera.exe", "operagx.exe", "vivaldi.exe", "arc.exe":
		return true
	default:
		return false
	}
}

// App identity, not the tab/document/window caption, labels the readout.
// Retain an unknown app's executable spelling as a stable useful fallback.
func fpsAppLabel(exe string) string {
	switch normalizedFPSExecutable(exe) {
	case "chrome.exe":
		return "Google Chrome"
	case "chromium.exe":
		return "Chromium"
	case "msedge.exe":
		return "Microsoft Edge"
	case "firefox.exe":
		return "Mozilla Firefox"
	case "brave.exe":
		return "Brave"
	case "opera.exe":
		return "Opera"
	case "operagx.exe":
		return "Opera GX"
	case "vivaldi.exe":
		return "Vivaldi"
	case "arc.exe":
		return "Arc"
	case "excel.exe":
		return "Microsoft Excel"
	case "winword.exe":
		return "Microsoft Word"
	case "powerpnt.exe":
		return "Microsoft PowerPoint"
	case "code.exe":
		return "Visual Studio Code"
	case "notepad.exe":
		return "Notepad"
	case "discord.exe":
		return "Discord"
	case "chatgpt.exe":
		return "ChatGPT"
	case "steam.exe":
		return "Steam"
	case "genshinimpact.exe", "yuanshen.exe":
		return "Genshin Impact"
	case "starrail.exe":
		return "Honkai: Star Rail"
	case "zenlesszonezero.exe":
		return "Zenless Zone Zero"
	case "minecraft.windows.exe":
		return "Minecraft"
	}
	if known := renderProcessGameTitle(exe); known != "" {
		return known
	}
	original := strings.TrimSpace(exe)
	if i := strings.LastIndexAny(original, `/\`); i >= 0 {
		original = original[i+1:]
	}
	if strings.HasSuffix(strings.ToLower(original), ".exe") {
		original = original[:len(original)-4]
	}
	return original
}

// If several graphics children refer to the same PID they are the same
// collector. If they disagree about ownership, fall back to the exact HWND
// owner's PID, never sum or relabel an unrelated process.
func uniquelyOwnedFPSChild(root uint32, children []uint32) uint32 {
	var child uint32
	for _, candidate := range children {
		if candidate == 0 || candidate == root {
			continue
		}
		if child != 0 && child != candidate {
			return root
		}
		child = candidate
	}
	if child != 0 {
		return child
	}
	return root
}

func fpsKnownRendererFallback(pid uint32, lookup func(uint32) string) string {
	if pid == 0 || lookup == nil {
		return ""
	}
	exe := lookup(pid)
	if renderProcessGameTitle(exe) == "" {
		return ""
	}
	return exe
}
