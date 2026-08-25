package geom

import "math"

func TrackError(in Input) float64 {
	out, err := Compute(in)
	if err != nil {
		return 0
	}
	return math.Abs(out.DeltaO - out.DeltaI)
}

func WheelbaseFromAngles(deltaI, deltaO, w float64) float64 {
	a := Cot(DegToRad(math.Abs(deltaI)))
	b := Cot(DegToRad(math.Abs(deltaO)))
	d := math.Abs(a - b)
	if d <= 0 {
		return 0
	}
	return w / d
}

func GeometricEfficiency(in Input) float64 {
	out, err := Compute(in)
	if err != nil || out.Infinite {
		return 1
	}
	parallelR := in.L / math.Tan(DegToRad(math.Abs(in.DeltaI)))
	if parallelR == 0 {
		return 1
	}
	return (out.R) / parallelR
}

func SweptWidth(in Input) float64 {
	out, err := Compute(in)
	if err != nil || out.Infinite {
		return in.W
	}
	rOuterWheel := out.R + in.W/2.0
	rInnerWheel := out.R - in.W/2.0
	if rInnerWheel < 0 {
		rInnerWheel = 0
	}
	return rOuterWheel - rInnerWheel
}
