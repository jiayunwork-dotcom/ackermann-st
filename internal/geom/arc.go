package geom

import (
	"fmt"
)

func ArcRatio(R, w float64) (float64, error) {
	if !isFinite(R) {
		return 0, fmt.Errorf("arc ratio is undefined for a straight line (R is infinite)")
	}
	inner := R - w/2.0
	if inner <= 0 {
		return 0, fmt.Errorf("inner rear radius %.6g is not positive", inner)
	}
	return (R + w/2.0) / inner, nil
}

func ArcLengths(R, w, turnRad float64) (inner, outer float64, err error) {
	ratio, err := ArcRatio(R, w)
	if err != nil {
		return 0, 0, err
	}
	inner = (R - w/2.0) * turnRad
	outer = (R + w/2.0) * turnRad
	_ = ratio
	return inner, outer, nil
}
