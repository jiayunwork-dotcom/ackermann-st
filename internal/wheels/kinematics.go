package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

// WheelSpeed returns the ground speed of a wheel at radius rWheel about the
// instantaneous centre when the vehicle moves at centre-speed vC along its local
// tangent. Wheel speed scales linearly with radius (rolling without slip): v =
// vC * rWheel / Rmid where Rmid is the rear-axle midpoint radius. For a straight
// line (Rmid == 0 sentinel) it returns vC unchanged.
func WheelSpeed(vC, rWheel, Rmid float64) float64 {
	if Rmid <= 0 {
		return vC
	}
	return applyWS(vC * rWheel / Rmid)
}

// OuterInnerSpeedRatio returns the ratio of outer-wheel speed to inner-wheel
// speed for the front axle, which must exceed 1 in a turn. It is a quick check
// that the geometry produces the expected differential effect. Returns 1 when
// Rmid is too small.
func OuterInnerSpeedRatio(in geom.Input) float64 {
	lay, err := BuildLayout(in)
	if err != nil || lay.Infinite {
		return 1
	}
	if lay.FrontInnerR <= 0 {
		return 1
	}
	return lay.FrontOuterR / lay.FrontInnerR
}

// YawFromWheels estimates the body yaw rate (rad/s) from measured front/rear
// wheel speed difference and the track width, using the bicycle assumption that
// yaw rate relates to the speed gradient across the axle. Returns 0 on a
// degenerate width.
func YawFromWheels(vLeft, vRight, track float64) float64 {
	if track <= 0 {
		return 0
	}
	return (vRight - vLeft) / track
}

// RotationAngle returns the angle (radians) each wheel must rotate after the
// vehicle traverses an arc of length s at ground speed v for time t. It folds in
// the wheel radius so the odometry remains consistent. Returns 0 when the wheel
// radius is non-positive.
func RotationAngle(s, wheelRadius float64) float64 {
	if wheelRadius <= 0 {
		return 0
	}
	return s / wheelRadius
}

// PathLength estimates the distance travelled along the turn arc for a heading
// change of dPsi (radians) at midpoint radius R. For straight motion (R == 0
// sentinel) it returns 0 unless dPsi is also 0.
func PathLength(dPsi, R float64) float64 {
	if R <= 0 {
		return 0
	}
	return math.Abs(dPsi) * R
}
