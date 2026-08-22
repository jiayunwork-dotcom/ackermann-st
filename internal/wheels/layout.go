package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

// Point is a coordinate in the vehicle frame where the instantaneous centre is
// the origin.
type Point struct {
	X float64
	Y float64
}

// Layout holds the four wheel contact points plus the rear-axle midpoint and
// the instantaneous centre. All coordinates use a positive rear-axle midpoint
// radius (the magnitude), so the instantaneous centre sits at the origin and
// the turn direction is captured separately by TurnSign.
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

// BuildLayout constructs the wheel layout for in by delegating the radius and
// angle computation to the geom kernel.
//
// The instantaneous centre is placed at the origin and the rear-axle midpoint
// at (R, 0). The rear wheels are offset by +/- w/2 along the x axis and the
// front axle is L ahead along the y axis. TurnSign records the sign of the
// inner steer angle so a caller can mirror the layout to match the turn
// direction without changing any radius.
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
	return applyLay(lay), nil
}
