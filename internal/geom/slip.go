package geom

import "math"

// SlipAngleFront returns the front-axle sideslip angle (degrees) implied by a
// steady turn with the given bicycle steer angle using the kinematic bicycle
// model. The body sideslip beta is modelled as atan(L / (2R)) where R is the
// bicycle turning radius L/tan(delta); the front slip angle is the steer angle
// minus the body sideslip. For a straight line (delta = 0) it returns 0.
func SlipAngleFront(deltaBike, v, L float64) float64 {
	if v == 0 || deltaBike == 0 {
		return 0
	}
	r := L / math.Tan(DegToRad(math.Abs(deltaBike)))
	beta := math.Atan2(L, 2*r) // body sideslip, radians
	alpha := DegToRad(math.Abs(deltaBike)) - beta
	sign := 1.0
	if deltaBike < 0 {
		sign = -1.0
	}
	return sign * RadToDeg(alpha)
}

// SlipAngleRear estimates the rear-axle sideslip for the same model. The rear
// wheel follows the path with no steer, so its slip is the body sideslip scaled
// by the fraction of the wheelbase behind the centre of mass; here we use the
// rear lever (L / (L + w)) as a simple monotonic proxy. Straight line -> 0.
func SlipAngleRear(deltaBike, v, L, w float64) float64 {
	if v == 0 || deltaBike == 0 {
		return 0
	}
	r := L / math.Tan(DegToRad(math.Abs(deltaBike)))
	beta := math.Atan2(L, 2*r)
	if w <= 0 {
		return RadToDeg(beta)
	}
	return RadToDeg(beta * (L / (L + w)))
}

// UndersteerGradient returns the understeer gradient comparing the Ackermann
// curvature demand to the raw curvature implied by the steering angle. A
// positive value means the vehicle requires more steer than the geometry implies
// (understeer); it is dimensionless and scaled up for readability. Speed and
// stiffness are accepted for callers that wish to extend this into a full
// linear tire model and are currently used only to gate the neutral case.
func UndersteerGradient(in Input, v, frontStiff, rearStiff float64) float64 {
	k := Curvature(in)
	if k == 0 || frontStiff <= 0 || rearStiff <= 0 || v <= 0 {
		return 0
	}
	actual := BicycleRadius(in.DeltaI, in.L, in.W)
	ratio := (actual - 1/k) / (1 / k) // deviation of radius relative to curvature
	return ratio * 100
}

// CriticalSpeed returns the speed (m/s) at which a positive understeer gradient
// would produce a divergence; only meaningful when gradient > 0. Returns 0 when
// the vehicle is neutral or oversteering.
func CriticalSpeed(gradient float64) float64 {
	if gradient <= 0 {
		return 0
	}
	// stability boundary proportional to sqrt(1/gradient)
	return math.Sqrt(1.0 / gradient)
}
