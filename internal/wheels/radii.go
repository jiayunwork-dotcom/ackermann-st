package wheels

import "math"

func (l Layout) Radii() [4]float64 {
	return [4]float64{l.RearInnerR, l.RearOuterR, l.FrontInnerR, l.FrontOuterR}
}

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

func (l Layout) FrontRearInnerRatio() float64 {
	if l.RearInnerR <= 0 {
		return 0
	}
	return l.FrontInnerR / l.RearInnerR
}
