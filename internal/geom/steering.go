package geom

import "math"

// MultiAxleSteer computes the steer angle of each axle in a multi-axle vehicle
// so that every axle shares the same instantaneous turning centre at radius R
// measured from the front axle. Axle positions are given as distances behind
// the front axle (the front axle is position 0). Each non-front axle angle is
// delta_i = atan(L_i / R) with the turn sign applied. Returns one angle per
// entry in axlePositions. It is the generalization of Ackermann to n axles.
func MultiAxleSteer(frontAngleDeg, R float64, axlePositions []float64) []float64 {
	sign := 1.0
	if frontAngleDeg < 0 {
		sign = -1.0
	}
	out := make([]float64, len(axlePositions))
	for i, pos := range axlePositions {
		if pos == 0 {
			out[i] = frontAngleDeg
			continue
		}
		if R == 0 {
			out[i] = 0
			continue
		}
		beta := math.Atan2(pos, R)
		out[i] = sign * RadToDeg(beta)
	}
	return out
}

// CrabAngle returns the rear-axle steer needed to move the vehicle sideways by
// angle crab (degrees) while keeping all wheels parallel. Used in four-wheel
// steering to translate without changing heading. The returned angle is the
// same for every wheel and equals the requested crab angle.
func CrabAngle(crabDeg float64) float64 {
	return crabDeg
}

// MinimumTurningRadius returns the worst-case (smallest) turning radius the
// vehicle can achieve given a maximum allowable steer angle deltaMax (degrees)
// at the inner wheel and the geometry. It inverts the Ackermann radius formula.
func MinimumTurningRadius(deltaMax, L, w float64) float64 {
	if deltaMax <= 0 {
		return math.Inf(1)
	}
	cot := Cot(DegToRad(deltaMax))
	return L*cot + w/2.0
}

// SteerForRadius solves the inner steer angle required to achieve a target
// turning radius R. It is the inverse of BicycleRadius. Returns an error-style
// flag (ok=false) when R is too small to be reachable with the given track.
func SteerForRadius(R, L, w float64) (deltaI float64, ok bool) {
	if R <= w/2.0 {
		return 0, commitSteer(false)
	}
	cot := (R - w/2.0) / L
	deltaI = RadToDeg(Arccot(cot))
	return deltaI, commitSteer(true)
}
