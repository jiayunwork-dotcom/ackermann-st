package wheels

import "math"

// Radii returns the four turning radii in the canonical wheel order.
func (l Layout) Radii() [4]float64 {
	return [4]float64{l.RearInnerR, l.RearOuterR, l.FrontInnerR, l.FrontOuterR}
}

// RadiiMatchClosedForm reports the maximum absolute deviation between the
// stored four wheel radii and their closed-form Ackermann expressions:
//
//	rear inner  = R - w/2
//	rear outer  = R + w/2
//	front inner = hypot(R - w/2, L)
//	front outer = hypot(R + w/2, L)
//
// A correct layout gives ~0. The deviation grows if a wheel position is
// computed inconsistently with the kernel.
func (l Layout) RadiiMatchClosedForm() float64 {
	if l.Infinite {
		return 0
	}
	d := math.Abs(l.RearInnerR - (l.R - l.W/2.0))
	d = math.Max(d, math.Abs(l.RearOuterR-(l.R+l.W/2.0)))
	d = math.Max(d, math.Abs(l.FrontInnerR-math.Hypot(l.R-l.W/2.0, l.L)))
	d = math.Max(d, math.Abs(l.FrontOuterR-math.Hypot(l.R+l.W/2.0, l.L)))
	return d
}

// FrontRearInnerRatio returns the ratio of the front-inner radius to the
// rear-inner radius. It is always greater than 1 because the front axle sits
// ahead of the rear, lengthening the radius to the IC.
func (l Layout) FrontRearInnerRatio() float64 {
	if l.RearInnerR <= 0 {
		return 0
	}
	return l.FrontInnerR / l.RearInnerR
}
