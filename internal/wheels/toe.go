package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

// Toe describes a toe setting for one axle: positive toe-in means the wheels
// point toward the vehicle centreline at the front; negative means toe-out. It
// is expressed in degrees at the wheel.
type Toe struct {
	Front float64 // front axle toe (deg)
	Rear  float64 // rear axle toe (deg)
}

// EffectiveSteer applies the toe offset to a nominal Ackermann inner/outer pair,
// returning the actual angles the wheels present to the road. Toe-in reduces
// the effective steer slightly toward zero; toe-out increases it. The returned
// pair keeps the sign of the turn.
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

// Scrub describes the sideways scrub velocity (m/s) at a wheel given its toe
// angle (deg) and forward speed v. Even at zero steer, a toe angle creates a
// small lateral velocity that resists motion and warms the tire. Always
// non-negative in magnitude.
func ScrubVelocity(toeDeg, v float64) float64 {
	return math.Abs(v * math.Tan(geom.DegToRad(toeDeg)))
}

// ToeMisalignmentPenalty returns an estimate of extra rollingDrag per metre from
// a total toe angle, modeled as proportional to tan(toe)^2. It is a crude but
// monotonic cost used by alignment optimizers. Always non-negative.
func ToeMisalignmentPenalty(toeDeg, v, coeff float64) float64 {
	t := math.Tan(geom.DegToRad(toeDeg))
	return coeff * v * v * t * t
}

// SelfAligningTorque approximates the aligning torque (N·m) from a tire slip
// angle (deg) at a given load and pneumatic trail (m). Larger trail and load
// yield more steering feedback. Never negative in magnitude.
func SelfAligningTorque(slipDeg, load, trail float64) float64 {
	f := TireForce(1.0, geom.DegToRad(slipDeg), load, 1000)
	return math.Abs(f * trail)
}
