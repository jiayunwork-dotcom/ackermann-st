package wheels

import "math"

func (l Layout) VelocityAt(name WheelName, omega float64) Point {
	p := l.Position(name)
	r := l.Radius(name)
	if r == 0 {
		return Point{0, 0}
	}
	return Point{X: -p.Y * omega, Y: p.X * omega}
}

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

func (l Layout) CommonOmega() (perWheel [4]float64, spread float64) {
	if l.Infinite || l.R == 0 {
		return
	}
	v0 := 1.0
	omega := v0 / l.R
	for i, name := range WheelNames {
		r := l.Radius(name)
		if r == 0 {
			perWheel[i] = 0
			continue
		}
		v := omega * r
		perWheel[i] = v / r
	}
	spread = math.Max(perWheel[0], math.Max(perWheel[1], math.Max(perWheel[2], perWheel[3]))) -
		math.Min(perWheel[0], math.Min(perWheel[1], math.Min(perWheel[2], perWheel[3])))
	return
}
