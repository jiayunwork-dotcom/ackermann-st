package geom

import "math"

// SolveInnerFromOuter returns the inner steer angle (degrees, same sign as
// deltaO) that satisfies the cotangent condition together with the given outer
// angle deltaO, wheelbase L and track width w:
//
//	cot(deltaI) = cot(deltaO) - w/L
//
// The magnitude of deltaO must be smaller than the resulting deltaI, matching
// the Ackermann rule that the inner wheel turns more.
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

// SolveInnerFromRadius returns the inner steer angle (degrees) whose
// rear-axle midpoint turning radius equals R for the given L and w:
//
//	R = L*cot(|deltaI|) + w/2   =>   cot(|deltaI|) = (R - w/2)/L
//
// A non-positive (R - w/2) means the radius is too small for the geometry and
// an error is returned.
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
