package wheels

import "ackermann-st/internal/geom"

type Report struct {
	RadiiDeviation float64
	PerpResidual   float64
	CentreSpread   float64
	CotResidual    float64
	Pass           bool
}

const Tolerance = 1e-9

func (l Layout) Check(deltaI, L, w float64) Report {
	r := Report{
		RadiiDeviation: l.RadiiMatchClosedForm(),
		PerpResidual:   l.RadialPerpResidual(),
		CentreSpread:   l.InstantCentreSpread(),
	}
	if !l.Infinite {
		r.CotResidual = geom.AckermannResidual(deltaI, l.impliedOuter(deltaI, L, w), L, w)
	}
	r.Pass = r.RadiiDeviation <= Tolerance &&
		r.PerpResidual <= Tolerance &&
		r.CentreSpread <= Tolerance &&
		(mathAbs(r.CotResidual) <= Tolerance || l.Infinite)
	return r
}

func (l Layout) impliedOuter(deltaI, L, w float64) float64 {
	out, err := geom.Compute(geom.Input{L: L, W: w, DeltaI: deltaI})
	if err != nil {
		return 0
	}
	return outerFromSlot(out)
}

func mathAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
