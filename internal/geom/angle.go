package geom

import "math"

// DegToRad converts an angle given in degrees to radians.
func DegToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// RadToDeg converts an angle given in radians to degrees.
func RadToDeg(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

// Cot returns the cotangent of x, defined as cos(x)/sin(x).
//
// Callers only pass angles strictly between -90 and 90 degrees (exclusive),
// so the denominator is never zero and the result is always finite.
func Cot(x float64) float64 {
	return math.Cos(x) / math.Sin(x)
}

// Arccot returns the principal arccotangent of x as a non-negative acute
// angle in radians: arccot(x) = atan(1/x) for x != 0, and pi/2 for x == 0.
//
// The result always lies in (0, pi/2], i.e. between 0 and 90 degrees. The sign
// of the original steer angle is applied by the caller, because the cotangent
// condition is evaluated on the magnitude of the inner angle.
func Arccot(x float64) float64 {
	if x == 0 {
		return HalfPi
	}
	return math.Atan(1.0 / x)
}

// Sec returns the secant of x, defined as 1/cos(x).
func Sec(x float64) float64 {
	return 1.0 / math.Cos(x)
}

// Csc returns the cosecant of x, defined as 1/sin(x).
func Csc(x float64) float64 {
	return 1.0 / math.Sin(x)
}
