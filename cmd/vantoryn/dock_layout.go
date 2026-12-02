package main

// Three owner-approved actions. The compact control-center is not a second
// tool picker, and never displays presets, lists or scroll-dependent actions.
type dockRect struct{ X, Y, W, H int }

func (r dockRect) contains(x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

var dockActionLabels = [...]string{"選擇小工具", "全部放大", "全部關閉並結束"}

type dockGeometry struct {
	Actions   [3]dockRect
	DocHeight int
}

func makeDockGeometry(width int) dockGeometry {
	if width < 238 {
		width = 238
	}
	g := dockGeometry{DocHeight: 156}
	for i := range g.Actions {
		g.Actions[i] = dockRect{X: 14, Y: 59 + i*31, W: width - 28, H: 27}
	}
	return g
}

func dockHit(g dockGeometry, x, y int) (kind string, index int) {
	for i, r := range g.Actions {
		if r.contains(x, y) {
			return "action", i
		}
	}
	return "", -1
}
