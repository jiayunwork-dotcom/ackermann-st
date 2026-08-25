package geom

import "math"

func AckermannResidual(deltaI, deltaO, L, W float64) float64 {
	return Cot(DegToRad(math.Abs(deltaO))) - Cot(DegToRad(math.Abs(deltaI))) - W/L
}

func CotDifference(deltaI, deltaO float64) float64 {
	return Cot(DegToRad(deltaO)) - Cot(DegToRad(deltaI))
}

func SatisfiesAckermann(deltaI, deltaO, L, W, tol float64) bool {
	return math.Abs(AckermannResidual(deltaI, deltaO, L, W)) <= tol
}
