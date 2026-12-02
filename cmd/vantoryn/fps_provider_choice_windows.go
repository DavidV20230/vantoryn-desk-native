//go:build windows

package main

func (a *Application) fpsActivationNeeded() bool {
	return !a.fpsServiceReady && a.presentMonPermissionDenied() && !a.liveGameFPS()
}

func (a *Application) offerFPSProvider(hwnd uintptr) {
	if a.fpsConsentResult != nil {
		return
	}
	if a.fpsServiceReady || pmRunServiceExists() || a.liveGameFPS() || a.fpsSetup == fpsPermitted {
		message(hwnd, "FPS", uiPick("FPS 已可使用。開啟遊戲或選擇量測目標即可。", "FPS 已可使用。打开游戏或选择采集目标。", "FPS capture is ready. Open a game or select a target.", "FPS 計測は利用できます。ゲームを起動するか、対象を選択してください。"))
		return
	}
	if a.fpsActivationNeeded() {
		a.chooseFPSConsent(hwnd)
		return
	}
	a.beginFPSSetup(true)
}

func (a *Application) maybeOfferBundledFPS() {
	h := a.handles["gaming"]
	if h == 0 || a.gameTargetPID == 0 || a.fpsConsentOffered || a.fpsConsentPromptOpen || a.fpsConsentResult != nil || !a.fpsActivationNeeded() {
		return
	}
	fg, _, _ := getForegroundWindow.Call()
	if fg != h {
		return
	} // keep any foreground game undisturbed
	if pmRunServiceExists() {
		a.fpsServiceReady = true
		return
	}
	a.chooseFPSConsent(h)
}
