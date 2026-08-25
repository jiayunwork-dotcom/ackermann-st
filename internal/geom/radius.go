package geom

import "math"

func RearRadii(R, w float64) (inner, outer float64) {
	return R - w/2.0, R + w/2.0
}

func FrontRadii(R, w, L float64) (inner, outer float64) {
	return math.Hypot(R-w/2.0, L), math.Hypot(R+w/2.0, L)
}

func RearMidpointRadius(L, W, deltaI float64) float64 {
	if deltaI == 0 {
		return math.Inf(1)
	}
	return L*Cot(DegToRad(math.Abs(deltaI))) + W/2.0
}
