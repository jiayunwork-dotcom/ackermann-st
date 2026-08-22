package wheels

import "math"

// BrakeBias returns the front/rear brake force split from a requested total
// deceleration and a fixed bias fraction (front fraction in 0..1). The returned
// pair is (frontForce, rearForce) in the same units as the demand. Always
// non-negative.
func BrakeBias(totalForce, frontFraction float64) (front, rear float64) {
	if frontFraction < 0 {
		frontFraction = 0
	}
	if frontFraction > 1 {
		frontFraction = 1
	}
	front = totalForce * frontFraction
	rear = totalForce * (1 - frontFraction)
	return front, rear
}

// BrakeDistanceStop estimates the longitudinal stop distance from speed v under a
// braking deceleration a using the kinematic formula v^2 / (2a), plus a fixed
// reaction distance. It is non-negative.
func BrakeDistanceStop(v, a, reaction float64) float64 {
	if v <= 0 {
		return 0
	}
	if a <= 0 {
		return math.Inf(1)
	}
	return v*reaction + (v*v)/(2*a)
}

// LockupRisk returns a 0..1 risk score that the front wheels lock before the
// rear under hard braking, derived from the static-load transfer. A higher score
// means the front axle is closer to its friction limit. Used as a stability
// warning, not a hard limit.
func LockupRisk(staticFront, h, wheelbase, a float64) float64 {
	frontFrac := LoadTransfer(staticFront, h, wheelbase, a)
	// front share of dynamic load; lockup risk grows as front approaches 1
	risk := frontFrac - staticFront
	if risk < 0 {
		risk = 0
	}
	if risk > 1 {
		risk = 1
	}
	return risk
}

// DecelFromForce returns the deceleration (m/s^2) produced by a total braking
// force on a vehicle of mass m, simply a = F/m. Negative inputs are clamped to 0.
func DecelFromForce(force, mass float64) float64 {
	if mass <= 0 {
		return 0
	}
	if force < 0 {
		force = 0
	}
	return force / mass
}

// BrakeEnergy dissipates kinetic energy into heat over a stop from speed v for a
// mass m: E = 0.5 m v^2. It is the energy each wheel pair must absorb, broken
// down by bias. Returns (frontEnergy, rearEnergy).
func BrakeEnergy(v, mass, frontFraction float64) (front, rear float64) {
	e := 0.5 * mass * v * v
	f, r := BrakeBias(e, frontFraction)
	return f, r
}
