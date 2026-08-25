package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

type Toe struct {
	Front float64
	Rear  float64
}

func (t Toe) EffectiveSteer(deltaI, deltaO float64) (inner, outer float64) {
	sign := 1.0
	if deltaI < 0 {
		sign = -1.0
	}
	toeEff := t.Front * sign
	inner = deltaI + (toeEff / 2.0)
	outer = deltaO + (toeEff / 2.0)
	return inner, outer
}

func ScrubVelocity(toeDeg, v float64) float64 {
	return math.Abs(v * math.Tan(geom.DegToRad(toeDeg)))
}

func ToeMisalignmentPenalty(toeDeg, v, coeff float64) float64 {
	t := math.Tan(geom.DegToRad(toeDeg))
	return coeff * v * v * t * t
}

func SelfAligningTorque(slipDeg, load, trail float64) float64 {
	f := TireForce(1.0, geom.DegToRad(slipDeg), load, 1000)
	return math.Abs(f * trail)
}
