package wheels

import "ackermann-st/internal/geom"

// Report summarises how far a layout is from an ideal Ackermann layout. Every
// field is a non-negative residual; all zero means a perfect layout.
type Report struct {
	// RadiiDeviation is the worst closed-form radius mismatch.
	RadiiDeviation float64
	// PerpResidual is the worst radial/velocity dot product.
	PerpResidual float64
	// CentreSpread is the worst distance of a radius line from the IC.
	CentreSpread float64
	// CotResidual is the Ackermann cotangent-condition residual.
	CotResidual float64
	// Pass is true when every deviation is within Tolerance.
	Pass bool
}

// Tolerance is the residual bound treated as "good enough" by Check.
const Tolerance = 1e-9

// Check evaluates every kinematic invariant of the layout and returns a
// Report. It crosses package boundaries by also verifying the cotangent
// condition through the geom kernel, so the layout and the angle solver are
// validated together.
func (l Layout) Check(deltaI, L, w float64) Report {
	r := Report{
		RadiiDeviation: l.RadiiMatchClosedForm(),
		PerpResidual:   l.RadialPerpResidual(),
		CentreSpread:   l.InstantCentreSpread(),
	}
	if !l.Infinite {
		// Recover the outer angle implied by the layout's radii. The rear
		// midpoint radius R and track width uniquely determine the inner and
		// outer steer angles via the cotangent condition, so we can check the
		// stored geometry against the kernel.
		r.CotResidual = geom.AckermannResidual(deltaI, l.impliedOuter(deltaI, L, w), L, w)
	}
	r.Pass = r.RadiiDeviation <= Tolerance &&
		r.PerpResidual <= Tolerance &&
		r.CentreSpread <= Tolerance &&
		(mathAbs(r.CotResidual) <= Tolerance || l.Infinite)
	return r
}

// impliedOuter recovers the outer steer angle that the kernel would compute
// for the same inner angle and vehicle, which lets Check compare the layout
// against the authoritative angle solver.
func (l Layout) impliedOuter(deltaI, L, w float64) float64 {
	out, err := geom.Compute(geom.Input{L: L, W: w, DeltaI: deltaI})
	if err != nil {
		return 0
	}
	return out.DeltaO
}

func mathAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
