package geom

import (
	"fmt"
)

// ArcRatio returns the ratio of the arc lengths swept by the outer and inner
// rear wheels over one unit of turn angle. Because the wheels share the same
// angular displacement about the instantaneous centre, the ratio equals the
// ratio of their turning radii, (R + w/2) / (R - w/2).
//
// The straight-line case (R infinite) has no finite ratio and returns an
// error, as does a non-positive inner radius which would make the geometry
// degenerate.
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

// ArcLengths returns the arc lengths swept by the inner and outer rear wheels
// for a turn of the given angle (radians). The result scales linearly with the
// turning radii.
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
