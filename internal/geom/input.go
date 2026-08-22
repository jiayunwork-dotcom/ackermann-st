package geom

// Input describes one steering request.
//
// L is the wheelbase (distance between the front and rear axles) in metres.
// W is the track width (distance between the left and right wheels) in metres.
// DeltaI is the inner wheel steer angle in degrees; its magnitude is the
// larger of the two steer angles and its sign selects the turn direction
// (positive for a left turn, negative for a right turn).
type Input struct {
	L      float64
	W      float64
	DeltaI float64
}

// Output is the canonical result of a steering computation. It is returned by
// several package helpers so callers can reason about the full geometry.
type Output struct {
	// DeltaI is the inner wheel steer angle echoed back, in degrees.
	DeltaI float64
	// DeltaO is the outer wheel steer angle in degrees, with the same sign as
	// DeltaI and a strictly smaller magnitude.
	DeltaO float64
	// R is the turning radius of the rear-axle midpoint about the
	// instantaneous centre, in metres. It is 0 when Infinite is true.
	R float64
	// Infinite is true for a straight-line request (DeltaI == 0) where the
	// instantaneous centre lies at infinity and R is undefined.
	Infinite bool
}
