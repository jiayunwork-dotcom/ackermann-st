package geom

import "math"

func SolveInnerFromOuter(deltaO, L, w float64) (float64, error) {
	if L <= 0 || w <= 0 {
		return 0, validateSimple("L", L, w)
	}
	sign := 1.0
	if deltaO < 0 {
		sign = -1.0
	}
	cotB := Cot(DegToRad(math.Abs(deltaO))) - w/L
	deltaI := sign * RadToDeg(Arccot(cotB))
	if math.Abs(deltaI) >= RightAngleDeg {
		return 0, errAngleTooLarge(deltaI)
	}
	return deltaI, nil
}

func SolveInnerFromRadius(R, L, w float64) (float64, error) {
	if L <= 0 || w <= 0 {
		return 0, validateSimple("L", L, w)
	}
	base := (R - w/2.0) / L
	if base <= 0 {
		return 0, errRadiusTooSmall(R, w)
	}
	cotI := base
	if !isFinite(cotI) {
		return 0, errRadiusInfinite()
	}
	deltaI := RadToDeg(Arccot(cotI))
	if deltaI >= RightAngleDeg {
		return 0, errAngleTooLarge(deltaI)
	}
	return deltaI, nil
}

func validateSimple(_ string, L, w float64) error {
	if L <= 0 {
		return errPositive("L", L)
	}
	return errPositive("w", w)
}
