package geom

import (
	"fmt"
	"strings"
)

// Describe returns a one-line human-readable summary of a steering request and
// its result. It is handy for logs and the web console output.
func Describe(in Input) string {
	out, err := Compute(in)
	if err != nil {
		return fmt.Sprintf("invalid: %v", err)
	}
	if out.Infinite {
		return fmt.Sprintf("straight (L=%.2f, W=%.2f): R=inf", in.L, in.W)
	}
	return fmt.Sprintf("L=%.2f W=%.2f deltaI=%.2f deg deltaO=%.2f deg R=%.3f m",
		in.L, in.W, out.DeltaI, out.DeltaO, out.R)
}

// CSV writes the columns deltaI, deltaO, R for a sweep of inner angles from 1 to
// maxDeg in steps of step, one row each. Straight line (0) is omitted. Returns
// the full CSV text including a header.
func CSV(in Input, maxDeg, step float64) string {
	var b strings.Builder
	b.WriteString("deltaI,deltaO,R\n")
	for d := step; d <= maxDeg+1e-9; d += step {
		out, err := Compute(Input{L: in.L, W: in.W, DeltaI: d})
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "%.3f,%.3f,%.4f\n", out.DeltaI, out.DeltaO, out.R)
	}
	return b.String()
}

// AngleDeviations returns the signed per-wheel deviation (inner minus outer) for
// a set of inner angles, useful for plotting the Ackermann correction curve.
func AngleDeviations(in Input, angles []float64) []float64 {
	out := make([]float64, len(angles))
	for i, a := range angles {
		res, err := Compute(Input{L: in.L, W: in.W, DeltaI: a})
		if err != nil {
			out[i] = 0
			continue
		}
		out[i] = res.DeltaI - res.DeltaO
	}
	return out
}

// MaxDeviation returns the largest absolute inner-outer deviation across the
// sweep, giving a worst-case error bound for a simplified parallel-steer design.
func MaxDeviation(in Input, maxDeg, step float64) float64 {
	angles := make([]float64, 0)
	for d := step; d <= maxDeg+1e-9; d += step {
		angles = append(angles, d)
	}
	dev := AngleDeviations(in, angles)
	best := 0.0
	for _, d := range dev {
		if d < 0 {
			d = -d
		}
		if d > best {
			best = d
		}
	}
	return best
}
