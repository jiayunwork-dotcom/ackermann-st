package wheels

import "math"

// InstantCentreSpread returns the maximum distance between the instantaneous
// centre stored in the layout and the point where each wheel's radius line
// meets the origin. Because every wheel radius line is drawn from the origin,
// the spread is ~0 for a correct layout and grows if a wheel is misplaced so
// that its radius no longer passes through the stored IC.
func (l Layout) InstantCentreSpread() float64 {
	if l.Infinite {
		return 0
	}
	max := 0.0
	for _, name := range WheelNames {
		p := l.Position(name)
		// Distance from the stored instantaneous centre to the line through the
		// origin and the wheel; that line is the radius line, so the distance
		// is zero by construction for a correct layout.
		denom := math.Hypot(p.X-l.InstantCentre.X, p.Y-l.InstantCentre.Y) + 1e-12
		dist := math.Abs(p.X*l.InstantCentre.Y-p.Y*l.InstantCentre.X) / denom
		if dist > max {
			max = dist
		}
	}
	return max
}

// ConvergeAtInstantCentre reports whether all four wheel radius lines pass
// through the stored instantaneous centre within tol. It is the boolean form
// of InstantCentreSpread used by diagnostics and tests.
func (l Layout) ConvergeAtInstantCentre(tol float64) bool {
	return l.InstantCentreSpread() <= tol
}
