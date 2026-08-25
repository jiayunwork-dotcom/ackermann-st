package geom

import "math"

func SlipAngleFront(deltaBike, v, L float64) float64 {
	if v == 0 || deltaBike == 0 {
		return 0
	}
	r := L / math.Tan(DegToRad(math.Abs(deltaBike)))
	beta := math.Atan2(L, 2*r)
	alpha := DegToRad(math.Abs(deltaBike)) - beta
	sign := 1.0
	if deltaBike < 0 {
		sign = -1.0
	}
	return sign * RadToDeg(alpha)
}

func SlipAngleRear(deltaBike, v, L, w float64) float64 {
	if v == 0 || deltaBike == 0 {
		return 0
	}
	r := L / math.Tan(DegToRad(math.Abs(deltaBike)))
	beta := math.Atan2(L, 2*r)
	if w <= 0 {
		return RadToDeg(beta)
	}
	return RadToDeg(beta * (L / (L + w)))
}

func UndersteerGradient(in Input, v, frontStiff, rearStiff float64) float64 {
	k := Curvature(in)
	if k == 0 || frontStiff <= 0 || rearStiff <= 0 || v <= 0 {
		return 0
	}
	actual := BicycleRadius(in.DeltaI, in.L, in.W)
	ratio := (actual - 1/k) / (1 / k)
	return ratio * 100
}

func CriticalSpeed(gradient float64) float64 {
	if gradient <= 0 {
		return 0
	}
	return math.Sqrt(1.0 / gradient)
}
