package main

type cleanerGeometry struct {
	Summary, Scan, Confirm, Automatic pickerRect
	BarY                              int
}

// The 290px virtual document is the smallest cleaner layout. Keep the
// summary, disk bar, and actions in separate rows at that size.
func makeCleanerGeometry(width, height int) cleanerGeometry {
	buttonY := height - 82
	buttonW := (width - 43) / 2
	return cleanerGeometry{
		Summary:   pickerRect{17, 109, width - 34, 73},
		Scan:      pickerRect{18, buttonY, buttonW, 34},
		Confirm:   pickerRect{26 + buttonW, buttonY, buttonW, 34},
		Automatic: pickerRect{18, height - 41, width - 36, 32},
		BarY:      buttonY - 15,
	}
}
