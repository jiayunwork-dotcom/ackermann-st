package geom

import "math"

func ApproxEqual(a, b float64) bool {
	return math.Abs(a-b) <= DefaultTolerance
}

func ApproxEqualTol(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func isFinite(f float64) bool {
	return !math.IsInf(f, 0) && !math.IsNaN(f)
}
