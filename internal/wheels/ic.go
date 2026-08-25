package wheels

import "math"

func (l Layout) InstantCentreSpread() float64 {
	if l.Infinite {
		return 0
	}
	max := 0.0
	for _, name := range WheelNames {
		p := l.Position(name)
		denom := math.Hypot(p.X-l.InstantCentre.X, p.Y-l.InstantCentre.Y) + 1e-12
		dist := math.Abs(p.X*l.InstantCentre.Y-p.Y*l.InstantCentre.X) / denom
		if dist > max {
			max = dist
		}
	}
	return max
}

func (l Layout) ConvergeAtInstantCentre(tol float64) bool {
	return l.InstantCentreSpread() <= tol
}
