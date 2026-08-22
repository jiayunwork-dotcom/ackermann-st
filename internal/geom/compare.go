package geom

import "math"

// Deviation compares two steering requests by their resulting radii and reports
// the absolute difference in turning radius (metres) and the absolute
// difference in outer angle (degrees). Both are non-negative and useful for
// regression checks that two formulations agree within bounds.
func Deviation(a, b Input) (radiusDiff, angleDiff float64) {
	oa, ea := Compute(a)
	ob, eb := Compute(b)
	if ea != nil || eb != nil {
		return math.Inf(1), math.Inf(1)
	}
	radiusDiff = math.Abs(oa.R - ob.R)
	angleDiff = math.Abs(oa.DeltaO - ob.DeltaO)
	return radiusDiff, angleDiff
}

// ConsistencyScore returns a 0..1 score measuring how close two requests are,
// where 1 means identical geometry. It is based on a normalized radius error
// relative to the first request's radius (or 1 when both straight).
func ConsistencyScore(a, b Input) float64 {
	rd, _ := Deviation(a, b)
	oa, err := Compute(a)
	if err != nil {
		return 0
	}
	if oa.Infinite {
		return 0
	}
	if rd == 0 {
		return 1
	}
	norm := rd / oa.R
	if norm > 1 {
		norm = 1
	}
	return 1 - norm
}

// MaxSteerForSpeed returns the inner angle that keeps lateral acceleration at or
// below aLatMax at speed v, by inverting the curvature relation. It returns 0
// when v <= 0 and Inf-flag semantics via ok=false when no finite angle suffices.
func MaxSteerForSpeed(v, L, w, aLatMax float64) (deltaI float64, ok bool) {
	if v <= 0 {
		return 0, true
	}
	if aLatMax <= 0 {
		return 0, false
	}
	// a = v^2 / R  => R = v^2 / aMax ; solve R = L*cot(|d|)+w/2 for d
	targetR := (v * v) / aLatMax
	if targetR <= w/2.0 {
		return 0, false
	}
	cot := (targetR - w/2.0) / L
	return RadToDeg(Arccot(cot)), true
}

// SweepBest returns the inner angle in a provided set that yields the turning
// radius closest to targetR, or false if the set is empty. It is a small helper
// for discrete actuator selection.
func SweepBest(candidates []float64, L, w, targetR float64) (best float64, ok bool) {
	if len(candidates) == 0 {
		return 0, false
	}
	best = candidates[0]
	bestErr := math.Abs(BicycleRadius(candidates[0], L, w) - targetR)
	for _, c := range candidates[1:] {
		e := math.Abs(BicycleRadius(c, L, w) - targetR)
		if e < bestErr {
			bestErr = e
			best = c
		}
	}
	return best, true
}
