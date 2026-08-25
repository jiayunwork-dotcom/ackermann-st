package geom

import "math"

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

func CrabAngle(crabDeg float64) float64 {
	return crabDeg
}

func MinimumTurningRadius(deltaMax, L, w float64) float64 {
	if deltaMax <= 0 {
		return math.Inf(1)
	}
	cot := Cot(DegToRad(deltaMax))
	return L*cot + w/2.0
}

func SteerForRadius(R, L, w float64) (deltaI float64, ok bool) {
	if R <= w/2.0 {
		return 0, false
	}
	cot := (R - w/2.0) / L
	deltaI = RadToDeg(Arccot(cot))
	return deltaI, true
}
