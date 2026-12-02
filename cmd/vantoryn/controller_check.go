package main

type controllerCheck struct {
	active              bool
	baseline            [4]int16
	left, right, button bool
	lastButtons         uint32
}

func beginControllerCheck(axes [4]int16, buttons uint32) controllerCheck {
	return controllerCheck{active: true, baseline: axes, lastButtons: buttons}
}

func (c *controllerCheck) observe(axes [4]int16, buttons uint32) {
	if !c.active {
		return
	}
	// Compare to the user's starting position. A stationary, drifting or
	// off-centre stick should not count as an intentional movement.
	for i, value := range axes {
		delta := int(value) - int(c.baseline[i])
		if delta > 6500 || delta < -6500 {
			if i < 2 {
				c.left = true
			} else {
				c.right = true
			}
		}
	}
	if buttons&^c.lastButtons != 0 {
		c.button = true
	}
	c.lastButtons = buttons
}
