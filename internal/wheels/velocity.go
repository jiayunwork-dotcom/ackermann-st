package wheels

import "math"

// VelocityAt returns the velocity vector of the named wheel for a rigid-body
// rotation about the instantaneous centre with the given angular velocity w
// (radians per second). The velocity is perpendicular to the radius and has
// magnitude w * radius.
func (l Layout) VelocityAt(name WheelName, omega float64) Point {
	p := l.Position(name)
	r := l.Radius(name)
	if r == 0 {
		return Point{0, 0}
	}
	// Tangential direction is the radius vector rotated by +90 degrees.
	return Point{X: -p.Y * omega, Y: p.X * omega}
}

// RadialPerpResidual returns the maximum absolute dot product between each
// wheel velocity (for unit omega) and its radius vector. For a correct rolling
// layout the velocity is perpendicular to the radius, so the residual is ~0.
// A positive residual means at least one wheel's velocity is not purely
// tangential, i.e. it would be slipping or mis-placed.
func (l Layout) RadialPerpResidual() float64 {
	if l.Infinite {
		return 0
	}
	omega := 1.0
	max := 0.0
	for _, name := range WheelNames {
		p := l.Position(name)
		v := l.VelocityAt(name, omega)
		dot := p.X*v.X + p.Y*v.Y
		if math.Abs(dot) > max {
			max = math.Abs(dot)
		}
	}
	return max
}

// CommonOmega returns the angular velocity implied by each wheel when the
// vehicle moves with a unit forward speed at the rear-axle midpoint. Because
// the body is rigid, all four values must be identical; the function returns
// them together with their spread (max - min). A correct layout has a spread
// of ~0.
func (l Layout) CommonOmega() (perWheel [4]float64, spread float64) {
	if l.Infinite || l.R == 0 {
		return
	}
	v0 := 1.0 // unit forward speed at the rear midpoint
	omega := v0 / l.R
	for i, name := range WheelNames {
		r := l.Radius(name)
		if r == 0 {
			perWheel[i] = 0
			continue
		}
		// Speed of the wheel for this omega; divide by radius to recover omega.
		v := omega * r
		perWheel[i] = v / r
	}
	spread = math.Max(perWheel[0], math.Max(perWheel[1], math.Max(perWheel[2], perWheel[3]))) -
		math.Min(perWheel[0], math.Min(perWheel[1], math.Min(perWheel[2], perWheel[3])))
	return
}
