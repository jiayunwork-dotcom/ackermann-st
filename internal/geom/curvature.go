package geom

import "math"

// Curvature returns the path curvature (1/R) at the rear-axle midpoint for the
// given steering request, in 1/metres. For a straight-line request it returns
// 0 (no curvature). It is derived from the bicycle equivalent radius and is
// positive for left turns (positive deltaI) and negative for right turns.
func Curvature(in Input) float64 {
	if in.DeltaI == 0 {
		return 0
	}
	rb := BicycleRadius(in.DeltaI, in.L, in.W)
	if !isFinite(rb) || rb == 0 {
		return 0
	}
	sign := 1.0
	if in.DeltaI < 0 {
		sign = -1.0
	}
	return sign / rb
}

// LateralAccel estimates the steady-state lateral acceleration (m/s^2) of the
// vehicle at speed v (m/s) following the curvature implied by the steering
// request, using a = v^2 * curvature. It is non-negative in magnitude and the
// sign follows the turn direction (positive for a left turn).
func LateralAccel(in Input, v float64) float64 {
	k := Curvature(in)
	return v * v * k
}

// YawRate returns the body yaw rate (rad/s) for the given speed, using the
// kinematic relation psi_dot = v * curvature. It is positive for left turns.
func YawRate(in Input, v float64) float64 {
	return v * Curvature(in)
}

// RequiredSpeedForAccel inverts LateralAccel: given a target lateral
// acceleration and the steering request, it returns the speed (m/s) at which
// that acceleration is reached. For deltaI == 0 it returns 0 (no lateral accel
// regardless of speed).
func RequiredSpeedForAccel(in Input, aTarget float64) float64 {
	k := Curvature(in)
	if k == 0 {
		return 0
	}
	// aTarget could be negative if direction reversed; use magnitude
	sign := 1.0
	if aTarget < 0 {
		sign = -1.0
	}
	v := math.Sqrt(math.Abs(aTarget) / math.Abs(k))
	return v * sign
}

// TurningCircleDiameter returns the minimum distance between the two extremes of
// the turning circle (2R) for the given inner angle. When the request is a
// straight line it returns +Inf.
func TurningCircleDiameter(in Input) float64 {
	if in.DeltaI == 0 {
		return math.Inf(1)
	}
	out, err := Compute(in)
	if err != nil {
		return 0
	}
	return 2 * out.R
}
