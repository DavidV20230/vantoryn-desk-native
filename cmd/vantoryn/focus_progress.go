package main

func focusProgress(remainingSeconds, phaseSeconds int) float64 {
	if phaseSeconds <= 0 {
		return 0
	}
	progress := float64(phaseSeconds-remainingSeconds) / float64(phaseSeconds)
	if progress < 0 {
		return 0
	}
	if progress > 1 {
		return 1
	}
	return progress
}

func focusBreakMinutes(completed, shortMinutes, longMinutes, every int) int {
	if every > 0 && completed > 0 && completed%every == 0 {
		return longMinutes
	}
	return shortMinutes
}
