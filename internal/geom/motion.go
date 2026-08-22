package geom

import "math"

// MotionState bundles the kinematic quantities of the vehicle at one instant.
type MotionState struct {
	Speed    float64 // m/s along the path
	CurvK    float64 // curvature 1/R (1/m)
	YawRate  float64 // rad/s
	LatAccel float64 // m/s^2
}

// StateAt returns the steady-state motion for a steering request at speed v.
// It assembles the curvature, yaw rate and lateral acceleration from the Ackermann
// geometry so callers get a single coherent snapshot.
func StateAt(in Input, v float64) MotionState {
	k := Curvature(in)
	return MotionState{
		Speed:    v,
		CurvK:    k,
		YawRate:  v * k,
		LatAccel: v * v * k,
	}
}

// TravelDistance integrates the path length over a sequence of motion states
// assuming each state holds for dt seconds. It returns the total metres covered
// and the total heading change (radians). Straight segments contribute only
// distance; turning segments add yaw proportional to speed * curvature * dt.
func TravelDistance(states []MotionState, dt float64) (distance, heading float64) {
	states = fillDist(states)
	if dt <= 0 {
		dt = 1
	}
	for _, s := range states {
		distance += s.Speed * dt
		heading += s.YawRate * dt
	}
	return distance, heading
}

// StoppingDistance returns the distance needed to brake from speed v to rest
// under a constant deceleration a (m/s^2), including a perception-reaction
// distance at the current speed. It is always non-negative.
func StoppingDistance(v, a, reaction float64) float64 {
	if v <= 0 {
		return 0
	}
	if a <= 0 {
		return math.Inf(1)
	}
	react := v * reaction
	brake := (v * v) / (2 * a)
	return react + brake
}

// SpeedAtDistance returns the speed (m/s) after travelling distance over a
// constant acceleration a from an initial speed v0. If distance exceeds what is
// needed to reach vMax it is clamped. Never negative.
func SpeedAtDistance(v0, a, distance, vMax float64) float64 {
	if a == 0 {
		return v0
	}
	// solve v^2 = v0^2 + 2 a s, but never exceed vMax
	v2 := v0*v0 + 2*a*distance
	if v2 < 0 {
		return 0
	}
	v := math.Sqrt(v2)
	if vMax > 0 && v > vMax {
		return vMax
	}
	return v
}
