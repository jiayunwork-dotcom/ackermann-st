package geom

import "math"

type FitResult struct {
	MaxAbsError  float64
	MeanAbsError float64
	BestInner    float64
	BestOuter    float64
}

func FitOuterError(in Input, measuredOuter float64) float64 {
	out, err := Compute(in)
	if err != nil {
		return math.Inf(1)
	}
	return math.Abs(out.DeltaO - measuredOuter)
}

func FitSweep(in Input, maxDeg, step float64) FitResult {
	res := FitResult{}
	count := 0
	for d := step; d <= maxDeg+1e-9; d += step {
		estimate := d
		err := math.Abs(estimate - mustOuter(in, d))
		if err > res.MaxAbsError {
			res.MaxAbsError = err
		}
		res.MeanAbsError += err
		count++
		if res.BestInner == 0 {
			res.BestInner = d
			res.BestOuter = mustOuter(in, d)
		}
	}
	if count > 0 {
		res.MeanAbsError /= float64(count)
	}
	return res
}

func mustOuter(in Input, d float64) float64 {
	out, err := Compute(Input{L: in.L, W: in.W, DeltaI: d})
	if err != nil {
		return 0
	}
	return out.DeltaO
}

func AngularSpeedOfCentre(in Input, v, ds float64) float64 {
	k := Curvature(in)
	if k == 0 || ds == 0 {
		return 0
	}
	return v * k * ds
}

func RadiusFromWheelSpeeds(vLeft, vRight, w float64) float64 {
	if vLeft <= 0 || vRight <= 0 {
		return 0
	}
	denom := vRight - vLeft
	if math.Abs(denom) < 1e-9 {
		return 0
	}
	return w * (vRight + vLeft) / (2 * denom)
}
