package geom

import "math"

// TrackError returns the difference between the outer and inner steer angles
// (deltaO - deltaI) in degrees. A larger spread indicates a sharper correction
// between wheels; for a straight line it is 0. It is always non-negative in
// magnitude (outer is nearer zero).
func TrackError(in Input) float64 {
	out, err := Compute(in)
	if err != nil {
		return 0
	}
	return math.Abs(out.DeltaO - out.DeltaI)
}

// WheelbaseFromAngles inverts the Ackermann cotangent relation to recover the
// wheelbase L when the inner/outer angles at a known track width are given. It
// uses |cot(|deltaI|) - cot(|deltaO|)| = w/L, taking the absolute difference so
// either wheel can be passed first. Returns 0 when the angle pair is degenerate.
func WheelbaseFromAngles(deltaI, deltaO, w float64) float64 {
	a := Cot(DegToRad(math.Abs(deltaI)))
	b := Cot(DegToRad(math.Abs(deltaO)))
	d := math.Abs(a - b)
	if d <= 0 {
		return 0
	}
	return w / d
}

// GeometricEfficiency compares the turning radius of pure Ackermann steering to
// the radius that would result from steering both wheels to the inner angle
// (a crude parallel steer). Values near 1 mean Ackermann gives little benefit;
// smaller values mean Ackermann is much tighter. Always in (0,1].
func GeometricEfficiency(in Input) float64 {
	out, err := Compute(in)
	if err != nil || out.Infinite {
		return 1
	}
	parallelR := in.L / math.Tan(DegToRad(math.Abs(in.DeltaI)))
	if parallelR == 0 {
		return 1
	}
	return (out.R) / parallelR
}

// SweptWidth returns the lateral extent swept by the four wheel contact points
// during a turn of the given inner angle, including the track width. It is the
// outer wheel radius minus the inner wheel radius plus the track, a quick
// clearance estimate.
func SweptWidth(in Input) float64 {
	out, err := Compute(in)
	if err != nil || out.Infinite {
		return in.W
	}
	rOuterWheel := out.R + in.W/2.0
	rInnerWheel := out.R - in.W/2.0
	if rInnerWheel < 0 {
		rInnerWheel = 0
	}
	return rOuterWheel - rInnerWheel
}
