package wheels

import "math"

type TyreParams struct {
	CorneringStiffness float64
	LongitudinalStiffness float64
	MuPeak             float64
	Load               float64
}

type SlipState struct {
	Alpha float64
	Kappa float64
}

func (t TyreParams) LateralForce(alpha float64) float64 {
	if t.CorneringStiffness <= 0 || t.Load <= 0 {
		return 0
	}
	fy := t.CorneringStiffness * alpha
	limit := t.MuPeak * t.Load
	if fy > limit {
		return limit
	}
	if fy < -limit {
		return -limit
	}
	return fy
}

func (t TyreParams) LongitudinalForce(kappa float64) float64 {
	if t.LongitudinalStiffness <= 0 || t.Load <= 0 {
		return 0
	}
	fx := t.LongitudinalStiffness * kappa
	limit := t.MuPeak * t.Load
	if fx > limit {
		return limit
	}
	if fx < -limit {
		return -limit
	}
	return fx
}

func (t TyreParams) CombinedForce(s SlipState) (fx, fy float64) {
	fx = t.LongitudinalForce(s.Kappa)
	fy = t.LateralForce(s.Alpha)
	mag := math.Hypot(fx, fy)
	limit := t.MuPeak * t.Load
	if mag <= limit || limit <= 0 {
		return fx, fy
	}
	scale := limit / mag
	return fx * scale, fy * scale
}

func SlipCircleUtilization(fx, fy, mu, load float64) float64 {
	if mu <= 0 || load <= 0 {
		return 0
	}
	limit := mu * load
	mag := math.Hypot(fx, fy)
	if limit <= 0 {
		return 0
	}
	return mag / limit
}

func OptimalBrakeBias(frontStiff, rearStiff, wheelbase, cgHeight float64) float64 {
	if frontStiff+rearStiff <= 0 {
		return 0.5
	}
	num := rearStiff*wheelbase + frontStiff*cgHeight
	den := (frontStiff + rearStiff) * wheelbase
	if den <= 0 {
		return 0.5
	}
	bias := num / den
	if bias < 0 {
		bias = 0
	}
	if bias > 1 {
		bias = 1
	}
	return bias
}

func PacejkaLite(alpha, B, C, D, E float64) float64 {
	if B <= 0 || D <= 0 {
		return 0
	}
	x := B * alpha
	inner := x - E*(x-math.Atan(x))
	return D * math.Sin(C*math.Atan(inner))
}

func TyreTemperatureEffect(baseStiff, temp, refTemp float64) float64 {
	if baseStiff <= 0 {
		return 0
	}
	delta := temp - refTemp
	factor := 1.0 - 0.002*delta
	if factor < 0.2 {
		factor = 0.2
	}
	if factor > 2.0 {
		factor = 2.0
	}
	return baseStiff * factor
}

func RollingResistance(load, coeff float64) float64 {
	if load <= 0 || coeff <= 0 {
		return 0
	}
	return coeff * load
}

func CamberThrust(camberDeg, stiffness, load float64) float64 {
	if stiffness <= 0 || load <= 0 {
		return 0
	}
	rad := camberDeg * math.Pi / 180
	return stiffness * rad * load
}

func SelfAligningMoment(alpha, trail, fy float64) float64 {
	return -fy * trail * math.Sin(alpha)
}

func ContactPatchLength(load, pressure, width float64) float64 {
	if pressure <= 0 || width <= 0 || load <= 0 {
		return 0
	}
	area := load / pressure
	return area / width
}

func EffectiveRadius(nominal, deflection float64) float64 {
	if nominal <= 0 {
		return 0
	}
	r := nominal - deflection
	if r < nominal*0.8 {
		r = nominal * 0.8
	}
	return r
}
