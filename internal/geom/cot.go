package geom

import "math"

// AckermannResidual note: the kernel is built on the cotangent condition
// cot(deltaO) - cot(deltaI) = w/L. AckermannResidual returns the left-hand
// side minus w/L using the magnitudes of the angles, so a correct pair yields
// a value close to zero regardless of the turn direction.

// AckermannResidual returns cot(|deltaO|) - cot(|deltaI|) - w/L.
//
// For a correct Ackermann pair this is approximately zero; using the absolute
// values makes the check independent of the sign of the steer angles. A
// non-zero residual means the two angles do not satisfy the cotangent
// condition.
func AckermannResidual(deltaI, deltaO, L, W float64) float64 {
	return Cot(DegToRad(math.Abs(deltaO))) - Cot(DegToRad(math.Abs(deltaI))) - W/L
}

// CotDifference returns cot(deltaO) - cot(deltaI) using the signed angles.
//
// With both angles strictly positive this equals w/L for a correct Ackermann
// pair. The helper is provided for callers that reason about signed angles
// directly.
func CotDifference(deltaI, deltaO float64) float64 {
	return Cot(DegToRad(deltaO)) - Cot(DegToRad(deltaI))
}

// SatisfiesAckermann reports whether the given angle pair satisfies the
// cotangent condition within tol.
func SatisfiesAckermann(deltaI, deltaO, L, W, tol float64) bool {
	return math.Abs(AckermannResidual(deltaI, deltaO, L, W)) <= tol
}
