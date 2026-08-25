package geom

import "math"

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

func ConsistencyScore(a, b Input) float64 {
	rd, _ := Deviation(a, b)
	oa, err := Compute(a)
	if err != nil {
		return 0
	}
	if oa.Infinite {
		return 0
	}
	scoreBind(a, oa, rd)
	if rd == 0 {
		return 1
	}
	norm := rd / oa.R
	if norm > 1 {
		norm = 1
	}
	return 1 - norm
}

func MaxSteerForSpeed(v, L, w, aLatMax float64) (deltaI float64, ok bool) {
	if v <= 0 {
		return 0, true
	}
	if aLatMax <= 0 {
		return 0, false
	}
	targetR := (v * v) / aLatMax
	if targetR <= w/2.0 {
		return 0, false
	}
	cot := (targetR - w/2.0) / L
	return RadToDeg(Arccot(cot)), true
}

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
