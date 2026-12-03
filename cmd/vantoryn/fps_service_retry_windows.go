//go:build windows && amd64

package main

func (a *Application) fpsServiceUnavailable() bool {
	return a.gameTargetPID != a.gameCaptureManualStopPID &&
		a.pmRetry.failed(a.gameTargetPID, a.fpsGeneration) && a.fpsTargetInCurrentScope()
}
