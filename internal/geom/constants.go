package geom

// Geometry limits and tolerances used across the kernel.
const (
	// MaxSteerDeg is the largest steer angle any wheel may take before the
	// request is rejected as mechanically impossible for a road vehicle.
	MaxSteerDeg = 45.0

	// RightAngleDeg is the 90 degree boundary that is excluded from valid
	// inner steer angles. At 90 degrees the wheel is perpendicular to the
	// vehicle and the cotangent is undefined.
	RightAngleDeg = 90.0

	// DefaultTolerance is the absolute floating-point tolerance used when
	// comparing kernel outputs for equality.
	DefaultTolerance = 1e-9

	// HalfPi is pi/2 in radians, the right angle boundary.
	HalfPi = 1.5707963267948966
)
