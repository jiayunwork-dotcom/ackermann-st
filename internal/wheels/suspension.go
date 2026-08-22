package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

// SuspensionGeometry captures a simple double-wishbone-style geometry used to
// estimate camber and scrub radius effects. ArmLength is the effective control
// arm length (m), and MountSpread is the lateral distance between the chassis
// mount points (m).
type SuspensionGeometry struct {
	ArmLength    float64
	MountSpread  float64
	MotionRatio  float64 // wheel travel per unit spring compression
}

// CamberGain returns the static camber (degrees) induced by jounce of amount
// travel (m) using the small-angle relation camber = asin(travel / armLength),
// signed so compression (positive travel) adds negative camber (tyre leans in).
// The result is clamped to [-45, 45] degrees.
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

// SpringForce returns the force (N) from a linear spring of rate k (N/m) after
// compression x (m), scaled by the motion ratio squared (because wheel force is
// amplified by the linkage). Always non-negative in magnitude.
func (s SuspensionGeometry) SpringForce(rate, compression float64) float64 {
	mr := s.MotionRatio
	if mr <= 0 {
		mr = 1
	}
	return rate * compression * mr * mr
}

// RollStiffness returns the effective roll stiffness (N·m per degree of body
// roll) from the track width and the per-wheel vertical stiffness at each corner.
// It multiplies the sum of corner stiffness by half the track squared.
func (s SuspensionGeometry) RollStiffness(track, cornerStiffness float64) float64 {
	if track <= 0 {
		return 0
	}
	return 0.5 * track * track * cornerStiffness
}

// ScrubRadius returns the distance (m) from the steering axis to the contact
// patch, derived from the mount spread and arm length; a positive value means
// the contact point is outboard of the steering axis (positive scrub radius).
func (s SuspensionGeometry) ScrubRadius() float64 {
	if s.ArmLength <= 0 {
		return 0
	}
	return s.MountSpread - s.ArmLength
}

// BumpSteerAngle returns the toe change (degrees) caused by a bump of height h
// (m) via a steer arm with armRatio relating bump to steer. Always non-negative
// in magnitude.
func (s SuspensionGeometry) BumpSteerAngle(h, armRatio float64) float64 {
	if s.ArmLength <= 0 {
		return 0
	}
	return geom.RadToDeg(math.Atan(h * armRatio / s.ArmLength))
}
