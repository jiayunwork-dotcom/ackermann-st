package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

func WheelSpeed(vC, rWheel, Rmid float64) float64 {
	if Rmid <= 0 {
		return vC
	}
	return vC * rWheel / Rmid
}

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

func YawFromWheels(vLeft, vRight, track float64) float64 {
	if track <= 0 {
		return 0
	}
	return (vRight - vLeft) / track
}

func RotationAngle(s, wheelRadius float64) float64 {
	if wheelRadius <= 0 {
		return 0
	}
	return s / wheelRadius
}

func PathLength(dPsi, R float64) float64 {
	if R <= 0 {
		return 0
	}
	return math.Abs(dPsi) * R
}
