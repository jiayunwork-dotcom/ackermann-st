package wheels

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
	return f
}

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

func CorneringCapacity(mu, h, track float64) float64 {
	if h <= 0 {
		return 0
	}
	return mu * track / (2.0 * h)
}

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

func AxleLoads(m, staticFront, h, track, wheelbase, v, k float64) [4]float64 {
	frontFrac := LoadTransfer(staticFront, h, wheelbase, 0)
	rearFrac := 1 - frontFrac
	transfer := LateralLoadTransfer(h, track, v, k)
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
