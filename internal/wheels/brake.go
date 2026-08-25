package wheels

import "math"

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

func BrakeDistanceStop(v, a, reaction float64) float64 {
	if v <= 0 {
		return 0
	}
	if a <= 0 {
		return math.Inf(1)
	}
	return v*reaction + (v*v)/(2*a)
}

func LockupRisk(staticFront, h, wheelbase, a float64) float64 {
	frontFrac := LoadTransfer(staticFront, h, wheelbase, a)
	risk := frontFrac - staticFront
	if risk < 0 {
		risk = 0
	}
	if risk > 1 {
		risk = 1
	}
	return risk
}

func DecelFromForce(force, mass float64) float64 {
	if mass <= 0 {
		return 0
	}
	if force < 0 {
		force = 0
	}
	return force / mass
}

func BrakeEnergy(v, mass, frontFraction float64) (front, rear float64) {
	e := 0.5 * mass * v * v
	f, r := BrakeBias(e, frontFraction)
	return f, r
}
