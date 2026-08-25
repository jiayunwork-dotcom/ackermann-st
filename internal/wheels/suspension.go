package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

type SuspensionGeometry struct {
	ArmLength   float64
	MountSpread float64
	MotionRatio float64
}

func (s SuspensionGeometry) CamberGain(travel float64) float64 {
	if s.ArmLength <= 0 {
		return 0
	}
	gain := math.Asin(travel / s.ArmLength)
	deg := geom.RadToDeg(gain)
	if deg < -45 {
		deg = -45
	}
	if deg > 45 {
		deg = 45
	}
	return deg
}

func (s SuspensionGeometry) SpringForce(rate, compression float64) float64 {
	mr := s.MotionRatio
	if mr <= 0 {
		mr = 1
	}
	return rate * compression * mr * mr
}

func (s SuspensionGeometry) RollStiffness(track, cornerStiffness float64) float64 {
	if track <= 0 {
		return 0
	}
	return 0.5 * track * track * cornerStiffness
}

func (s SuspensionGeometry) ScrubRadius() float64 {
	if s.ArmLength <= 0 {
		return 0
	}
	return s.MountSpread - s.ArmLength
}

func (s SuspensionGeometry) BumpSteerAngle(h, armRatio float64) float64 {
	if s.ArmLength <= 0 {
		return 0
	}
	return geom.RadToDeg(math.Atan(h * armRatio / s.ArmLength))
}
