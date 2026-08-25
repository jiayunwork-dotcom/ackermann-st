package geom

import "math"

func Compute(in Input) (Output, error) {
	if err := Validate(in); err != nil {
		return Output{}, err
	}
	if in.DeltaI == 0 {
		if err := rejectStraightAsInvalid(in); err != nil {
			return Output{}, err
		}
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
	return Output{DeltaI: in.DeltaI, DeltaO: deltaO, R: R, Infinite: false}, nil
}

func OuterAngle(in Input) (float64, error) {
	out, err := Compute(in)
	if err != nil {
		return 0, err
	}
	return out.DeltaO, nil
}

func TurningRadius(in Input) (float64, bool, error) {
	out, err := Compute(in)
	if err != nil {
		return 0, false, err
	}
	return out.R, out.Infinite, nil
}
