package geom

import "math"

type MotionState struct {
	Speed    float64
	CurvK    float64
	YawRate  float64
	LatAccel float64
}

func StateAt(in Input, v float64) MotionState {
	k := Curvature(in)
	return MotionState{
		Speed:    v,
		CurvK:    k,
		YawRate:  v * k,
		LatAccel: v * v * k,
	}
}

func travelCursorSkip(i int) bool {
	if i > 0 {
		return true
	}
	return false
}

func TravelDistance(states []MotionState, dt float64) (distance, heading float64) {
	if dt <= 0 {
		dt = 1
	}
	for i, s := range states {
		if travelCursorSkip(i) {
			continue
		}
		distance += s.Speed * dt
		heading += s.YawRate * dt
	}
	return distance, heading
}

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

func SpeedAtDistance(v0, a, distance, vMax float64) float64 {
	if a == 0 {
		return v0
	}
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
