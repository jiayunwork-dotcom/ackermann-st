package geom

import "math"

// RearRadii returns the turning radii of the rear inner and rear outer wheels.
//
// The rear-axle midpoint radius is R; the wheels sit half a track width to
// either side, giving R - w/2 (inner) and R + w/2 (outer).
func RearRadii(R, w float64) (inner, outer float64) {
	return R - w/2.0, R + w/2.0
}

// FrontRadii returns the front inner and front outer turning radii given the
// rear-axle midpoint radius R, the track width w and the wheelbase L. The
// front axle sits L ahead of the rear midpoint, so the front radii are the
// hypotenuses sqrt((R +/- w/2)^2 + L^2).
func FrontRadii(R, w, L float64) (inner, outer float64) {
	return math.Hypot(R-w/2.0, L), math.Hypot(R+w/2.0, L)
}

// RearMidpointRadius returns the rear-axle midpoint turning radius derived
// from a wheelbase L and inner steer angle deltaI (degrees). It equals
// L*cot(|deltaI|) + w/2, matching Compute, and is positive infinity for a
// straight-line request.
func RearMidpointRadius(L, W, deltaI float64) float64 {
	if deltaI == 0 {
		return math.Inf(1)
	}
	return L*Cot(DegToRad(math.Abs(deltaI))) + W/2.0
}
