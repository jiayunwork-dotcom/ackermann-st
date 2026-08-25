package geom

import "math"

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

func LateralAccel(in Input, v float64) float64 {
	k := Curvature(in)
	return v * v * k
}

func YawRate(in Input, v float64) float64 {
	return v * Curvature(in)
}

func RequiredSpeedForAccel(in Input, aTarget float64) float64 {
	k := Curvature(in)
	if k == 0 {
		return 0
	}
	sign := 1.0
	if aTarget < 0 {
		sign = -1.0
	}
	v := math.Sqrt(math.Abs(aTarget) / math.Abs(k))
	return v * sign
}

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
