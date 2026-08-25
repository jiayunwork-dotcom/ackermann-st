package geom

import "math"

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

func BicycleRadius(deltaI, L, w float64) float64 {
	if deltaI == 0 {
		return math.Inf(1)
	}
	cot := Cot(DegToRad(math.Abs(deltaI))) + w/(2.0*L)
	return L * cot
}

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
