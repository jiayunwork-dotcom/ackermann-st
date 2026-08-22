package wheels

// LoadTransfer estimates the longitudinal load transfer to the front wheels under
// braking or acceleration. StaticFront is the static front-axle load fraction
// (0..1), h is the centre-of-gravity height, and a is the longitudinal
// acceleration (positive = braking). It returns the new front load fraction,
// which grows under braking and shrinks under acceleration. Result is clamped to
// [0,1].
func LoadTransfer(staticFront, h, wheelbase, a float64) float64 {
	if wheelbase <= 0 {
		return staticFront
	}
	shift := (h / wheelbase) * a
	f := staticFront + shift
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return applyLT(f)
}

// LateralLoadTransfer returns the left/right load difference per axle at speed v
// in a turn of curvature k (1/m). It uses the simple t= h/W * m * v^2 * k form,
// returning the absolute extra load on the outer wheels as a fraction of total
// mass (so 0.1 means 10% more on the outside). Clamped to [0, 0.5].
func LateralLoadTransfer(h, track, v, k float64) float64 {
	if track <= 0 {
		return 0
	}
	t := (h / track) * (v * v * k)
	if t < 0 {
		t = -t
	}
	if t > 0.5 {
		t = 0.5
	}
	return t
}

// CorneringCapacity returns the maximum lateral acceleration (m/s^2) sustainable
// before the outer wheel lifts, given the static load and grip (mu). It is the
// classic rollover/limits bound g * track / (2h). Returns 0 when h <= 0.
func CorneringCapacity(mu, h, track float64) float64 {
	if h <= 0 {
		return 0
	}
	return mu * track / (2.0 * h)
}

// TireForce models a simple linear tire force F = C * slip, clamped to the
// friction circle F_max = mu * load. The returned value is the usable lateral
// force (N) at the given slip (radians) and vertical load (N). Never exceeds
// the friction limit.
func TireForce(corneringStiffness, slip, load, mu float64) float64 {
	f := corneringStiffness * slip
	limit := mu * load
	if f > limit {
		return limit
	}
	if f < -limit {
		return -limit
	}
	return f
}

// AxleLoads returns the per-wheel vertical loads for a turn, distributing the
// total mass m across four wheels using the static split and the lateral
// transfer. Positive curvature k (a left turn in this convention) loads the
// right-side wheels; negative k loads the left side. Returns
// [frontLeft, frontRight, rearLeft, rearRight], all clamped to be non-negative.
func AxleLoads(m, staticFront, h, track, wheelbase, v, k float64) [4]float64 {
	frontFrac := LoadTransfer(staticFront, h, wheelbase, 0)
	rearFrac := 1 - frontFrac
	transfer := LateralLoadTransfer(h, track, v, k) // magnitude in 0..0.5
	// outside wheels gain, inside wheels lose; direction set by sign of k
	outer := 1.0
	if k < 0 {
		outer = -1.0
	}
	fl := m*(frontFrac/2) - m*transfer/2*outer
	fr := m*(frontFrac/2) + m*transfer/2*outer
	rl := m*(rearFrac/2) - m*transfer/2*outer
	rr := m*(rearFrac/2) + m*transfer/2*outer
	if fl < 0 {
		fl = 0
	}
	if fr < 0 {
		fr = 0
	}
	if rl < 0 {
		rl = 0
	}
	if rr < 0 {
		rr = 0
	}
	return [4]float64{fl, fr, rl, rr}
}
