package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Only a large foreground app, or a windowed app in a known game library,
// qualifies automatically. Any other windowed game remains selectable by PID.
func autoGameCandidate(exe string, windowW, windowH, areaW, areaH int) bool {
	return autoGameCandidatePath(exe, "", windowW, windowH, areaW, areaH)
}

func autoGameCandidatePath(exe, path string, windowW, windowH, areaW, areaH int) bool {
	return autoGameWindow(exe, path, "", windowW, windowH, areaW, areaH)
}
func autoGameWindow(exe, path, title string, windowW, windowH, areaW, areaH int) bool {
	if areaW <= 0 || areaH <= 0 || windowW < 320 || windowH < 200 {
		return false
	}
	exe = strings.ToLower(strings.TrimSpace(exe))
	if exe == "" {
		return false
	}
	blocked := map[string]bool{
		"chrome.exe": true, "msedge.exe": true, "firefox.exe": true, "brave.exe": true, "opera.exe": true, "vivaldi.exe": true, "operagx.exe": true,
		"explorer.exe": true, "applicationframehost.exe": true, "code.exe": true, "cursor.exe": true, "codex.exe": true,
		"discord.exe": true, "steam.exe": true, "steamwebhelper.exe": true, "epicgameslauncher.exe": true, "minecraftlauncher.exe": true, "prismlauncher.exe": true, "curseforge.exe": true, "overwolfbrowser.exe": true, "chatgpt.exe": true, "taskmgr.exe": true, "photoshop.exe": true, "winword.exe": true,
		"excel.exe": true, "powerpnt.exe": true, "notepad.exe": true, "notepad++.exe": true,
		"textinputhost.exe": true, "searchhost.exe": true, "shellexperiencehost.exe": true,
		"startmenuexperiencehost.exe": true, "runtimebroker.exe": true, "systemsettings.exe": true,
		"lockapp.exe": true, "widgets.exe": true, "dwm.exe": true,
		"dungeons.exe": true, "crashreportclient.exe": true, "epicwebhelper.exe": true, "gamingrepair.exe": true, "easyanticheat_eos.exe": true, "start_protected_game.exe": true,
	}
	if blocked[exe] {
		return false
	}
	knownLibrary := strongGameWindow(exe, path, title)
	if knownLibrary {
		return true // DPI and monitor size do not disqualify a known game
	}
	return windowW*100 >= areaW*84 && windowH*100 >= areaH*84
}

func strongGameWindow(exe, path, title string) bool {
	exe, title = strings.ToLower(strings.TrimSpace(exe)), strings.ToLower(strings.TrimSpace(title))
	minecraftJava := (exe == "javaw.exe" || exe == "java.exe") &&
		(title == "minecraft" || strings.HasPrefix(title, "minecraft ") || strings.HasPrefix(title, "minecraft*") || strings.Contains(title, " - minecraft ") || strings.HasSuffix(title, " - minecraft"))
	switch exe {
	case "genshinimpact.exe", "yuanshen.exe", "starrail.exe", "zenlesszonezero.exe", "league of legends.exe", "valorant-win64-shipping.exe", "robloxplayerbeta.exe", "fortniteclient-win64-shipping.exe", "gta5.exe", "gta5_enhanced.exe", "minecraft.windows.exe", "helldivers2.exe", "cs2.exe", "dota2.exe", "r5apex.exe", "tslgame.exe", "wuthering waves.exe":
		return true
	}
	return renderProcessGameTitle(exe) != "" || minecraftJava || knownGameLibrary(path) || engineGameWindow(exe, path, title)
}
func knownGameLibrary(path string) bool {
	path = strings.ToLower(strings.ReplaceAll(path, "/", `\`))
	return strings.Contains(path, `\steamapps\common\`) || strings.Contains(path, `\ea games\`) || strings.Contains(path, `\ubisoft game launcher\games\`) || strings.Contains(path, `\battle.net\games\`) || strings.Contains(path, `\epic games\`) || strings.Contains(path, `\gog games\`) || strings.Contains(path, `\riot games\`) || strings.Contains(path, `\xboxgames\`) || strings.Contains(path, `\curseforge\minecraft\`)
}

func safeAutoGameWindow(exe, path, title string, w, h, areaW, areaH int) bool {
	return strongGameWindow(exe, path, title) && autoGameWindow(exe, path, title, w, h, areaW, areaH)
}
func shouldAutoCaptureGame(pid, attempted, paused uint32, denied bool) bool {
	return pid != 0 && !denied && pid != attempted && pid != paused
}

// Only known rendering binaries qualify before a game HWND is available.
func renderProcessGameTitle(exe string) string {
	switch strings.ToLower(strings.TrimSpace(exe)) {
	case "dungeons-win64-shipping.exe", "dungeons-wingdk-shipping.exe", "dungeons-win64-shipping-gdk.exe":
		return "Minecraft Dungeons II"
	case "musedash.exe":
		return "Muse Dash"
	case "r5apex.exe", "r5apex_dx12.exe":
		return "Apex Legends"
	}
	return ""
}

// Engine evidence covers standalone titles outside storefronts without
// treating every browser, video, editor or full-screen tool as a game.
func engineGameWindow(exe, path, title string) bool {
	if title == "" || !strings.HasSuffix(exe, ".exe") || strings.Contains(exe, "launcher") || strings.Contains(exe, "crashreport") ||
		strings.Contains(exe, "unrealeditor") || strings.Contains(exe, "unityhub") || strings.Contains(exe, "anticheat") {
		return false
	}
	if strings.HasSuffix(exe, "-win64-shipping.exe") || strings.HasSuffix(exe, "-wingdk-shipping.exe") {
		return true
	}
	if !filepath.IsAbs(path) || strings.HasPrefix(path, "\\\\") {
		return false
	}
	// Recognize standalone Godot games when their shipped data archive is present.
	if strings.TrimSpace(title) != "" {
		base := strings.TrimSuffix(path, filepath.Ext(path))
		if pack, e := os.Stat(base + ".pck"); e == nil && pack.Mode().IsRegular() && pack.Size() >= 64 {
			return true
		}
	}
	unity, e := os.Stat(filepath.Join(filepath.Dir(path), "UnityPlayer.dll"))
	if e != nil || !unity.Mode().IsRegular() {
		return false
	}
	data, e := os.Stat(filepath.Join(filepath.Dir(path), strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+"_Data"))
	return e == nil && data.IsDir()
}
