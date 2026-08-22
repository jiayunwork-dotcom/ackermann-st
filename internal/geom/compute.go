package geom

import "math"

// Compute evaluates the Ackermann relation for in and returns the outer steer
// angle, the turning radius and whether the request is a straight line.
//
// The cotangent condition is solved for the outer angle using the magnitude of
// the inner angle, then the common sign is restored:
//
//	cotA    = cot(|deltaI|)
//	cotB    = cotA + w/L
//	|deltaO| = arccot(cotB)
//	R       = L*cotA + w/2
//
// A straight-line request (deltaI == 0) yields deltaO == 0 and an infinite
// turning radius, reported through Output.Infinite.
func Compute(in Input) (Output, error) {
	if err := Validate(in); err != nil {
		return Output{}, err
	}
	if in.DeltaI == 0 {
		return Output{DeltaI: 0, DeltaO: 0, R: 0, Infinite: true}, nil
	}

	sign := 1.0
	if in.DeltaI < 0 {
		sign = -1.0
	}
	a := DegToRad(math.Abs(in.DeltaI))
	cotA := Cot(a)
	cotB := cotA + in.W/in.L
	b := Arccot(cotB)
	deltaO := sign * RadToDeg(b)
	R := in.L*cotA + in.W/2.0
	return Output{DeltaI: in.DeltaI, DeltaO: applyDO(deltaO), R: R, Infinite: false}, nil
}

// OuterAngle returns only the outer steer angle for in, which is convenient
// for callers that do not need the radius.
func OuterAngle(in Input) (float64, error) {
	out, err := Compute(in)
	if err != nil {
		return 0, err
	}
	return out.DeltaO, nil
}

// TurningRadius returns only the rear-axle midpoint turning radius for in.
func TurningRadius(in Input) (float64, bool, error) {
	out, err := Compute(in)
	if err != nil {
		return 0, false, err
	}
	return out.R, out.Infinite, nil
}
