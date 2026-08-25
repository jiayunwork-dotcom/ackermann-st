package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

type Point struct {
	X float64
	Y float64
}

type Layout struct {
	InstantCentre Point
	RearMidpoint  Point
	RearInner     Point
	RearOuter     Point
	FrontInner    Point
	FrontOuter    Point

	RearInnerR  float64
	RearOuterR  float64
	FrontInnerR float64
	FrontOuterR float64

	R        float64
	L        float64
	W        float64
	TurnSign float64
	Infinite bool
}

func BuildLayout(in geom.Input) (Layout, error) {
	res, err := geom.Compute(in)
	if err != nil {
		return Layout{}, err
	}
	if res.Infinite {
		return Layout{Infinite: true, TurnSign: 1, R: 0, L: in.L, W: in.W}, nil
	}
	R := res.R
	w := in.W
	L := in.L
	sign := 1.0
	if in.DeltaI < 0 {
		sign = -1.0
	}
	lay := Layout{
		InstantCentre: Point{0, 0},
		RearMidpoint:  Point{R, 0},
		RearInner:     Point{R - w/2.0, 0},
		RearOuter:     Point{R + w/2.0, 0},
		FrontInner:    Point{R - w/2.0, L},
		FrontOuter:    Point{R + w/2.0, L},
		RearInnerR:    R - w/2.0,
		RearOuterR:    R + w/2.0,
		FrontInnerR:   math.Hypot(R-w/2.0, L),
		FrontOuterR:   math.Hypot(R+w/2.0, L),
		R:             R,
		L:             L,
		W:             w,
		TurnSign:      sign,
		Infinite:      false,
	}
	return lay, nil
}
