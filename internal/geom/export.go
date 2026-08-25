package geom

import (
	"fmt"
	"strings"
)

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
