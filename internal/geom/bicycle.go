package geom

import "math"

// EquivalentAngle returns the bicycle-model steer angle delta (degrees) that
// reproduces the same rear-axle midpoint radius as the Ackermann pair:
//
//	cot(delta) = cot(|deltaI|) + w/(2L)
//
// delta has the same sign as deltaI. For deltaI == 0 the equivalent angle is 0.
// The bicycle model collapses the two front wheels onto a single virtual wheel
// whose steering angle is the mean of the inner and outer angles in cotangent.
func EquivalentAngle(deltaI, L, w float64) float64 {
	if deltaI == 0 {
		return 0
	}
	sign := 1.0
	if deltaI < 0 {
		sign = -1.0
	}
	cot := Cot(DegToRad(math.Abs(deltaI))) + w/(2.0*L)
	return sign * RadToDeg(Arccot(cot))
}

// BicycleRadius returns the rear-axle midpoint turning radius derived from the
// equivalent bicycle angle: R = L / tan(delta). It equals L*cot(|deltaI|) +
// w/2 and is positive infinity for a straight-line request.
func BicycleRadius(deltaI, L, w float64) float64 {
	if deltaI == 0 {
		return math.Inf(1)
	}
	cot := Cot(DegToRad(math.Abs(deltaI))) + w/(2.0*L)
	return L * cot
}

// BicycleConsistent reports whether the equivalent bicycle radius matches the
// Ackermann rear-axle midpoint radius within tol. It is a self-consistency
// guard used by tests and diagnostics.
func BicycleConsistent(deltaI, L, w, tol float64) bool {
	rb := BicycleRadius(deltaI, L, w)
	if !isFinite(rb) {
		return deltaI == 0
	}
	out, err := Compute(Input{L: L, W: w, DeltaI: deltaI})
	if err != nil {
		return false
	}
	return math.Abs(rb-out.R) <= tol
}
