package geom

import "math"

// FitResult summarizes a least-error match between measured outer angles and the
// Ackermann prediction over a sweep of inner angles.
type FitResult struct {
	MaxAbsError   float64
	MeanAbsError  float64
	BestInner     float64
	BestOuter     float64
}

// FitOuterError returns how far a measured outer angle is from the Ackermann
// prediction for a given inner angle, in degrees (absolute). A zero return means
// the measurement follows perfect Ackermann geometry.
func FitOuterError(in Input, measuredOuter float64) float64 {
	out, err := Compute(in)
	if err != nil {
		return math.Inf(1)
	}
	return math.Abs(out.DeltaO - measuredOuter)
}

// FitSweep scans inner angles from 1..maxDeg by step and reports the worst-case
// and average deviation of the predicted outer angle from a linear "parallel
// steer" reference (deltaO == deltaI). This quantifies how much the correct
// Ackermann correction departs from the naive equal-angle design.
func FitSweep(in Input, maxDeg, step float64) FitResult {
	res := FitResult{}
	count := 0
	for d := step; d <= maxDeg+1e-9; d += step {
		estimate := d // naive parallel-steer reference
		err := math.Abs(estimate - mustOuter(in, d))
		if err > res.MaxAbsError {
			res.MaxAbsError = err
		}
		res.MeanAbsError += err
		count++
		if res.BestInner == 0 {
			res.BestInner = d
			res.BestOuter = mustOuter(in, d)
		}
	}
	if count > 0 {
		res.MeanAbsError /= float64(count)
	}
	return res
}

func mustOuter(in Input, d float64) float64 {
	out, err := Compute(Input{L: in.L, W: in.W, DeltaI: d})
	if err != nil {
		return 0
	}
	return out.DeltaO
}

// AngularSpeedOfCentre returns the angular velocity (rad/s) of the instantaneous
// centre as seen from the rear axle midpoint when the vehicle advances ds metres
// at speed v. It is yaw rate scaled by the radius ratio and is positive for a
// left turn.
func AngularSpeedOfCentre(in Input, v, ds float64) float64 {
	k := Curvature(in)
	if k == 0 || ds == 0 {
		return 0
	}
	return v * k * ds
}

// RadiusFromWheelSpeeds inverts the wheel-speed ratio to recover the turning
// radius from the measured front-left and front-right ground speeds at a track
// width w. It assumes the ratio equals (R + w/2)/(R - w/2). Returns 0 when the
// ratio is degenerate.
func RadiusFromWheelSpeeds(vLeft, vRight, w float64) float64 {
	if vLeft <= 0 || vRight <= 0 {
		return 0
	}
	// vRight/vLeft = (R + w/2)/(R - w/2)
	// => R = w*(vR+vL)/(2*(vR-vL))
	denom := vRight - vLeft
	if math.Abs(denom) < 1e-9 {
		return 0
	}
	return w * (vRight + vLeft) / (2 * denom)
}
