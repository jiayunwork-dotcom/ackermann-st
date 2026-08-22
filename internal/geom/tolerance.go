package geom

import "math"

// ApproxEqual reports whether a and b are equal within DefaultTolerance.
func ApproxEqual(a, b float64) bool {
	return math.Abs(a-b) <= DefaultTolerance
}

// ApproxEqualTol reports whether a and b are equal within the given absolute
// tolerance.
func ApproxEqualTol(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

// isFinite reports whether f is neither infinity nor NaN.
func isFinite(f float64) bool {
	return !math.IsInf(f, 0) && !math.IsNaN(f)
}
