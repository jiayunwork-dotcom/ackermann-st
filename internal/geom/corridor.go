package geom

import (
	"math"
)

type CorridorSlice struct {
	S         float64
	InnerR    float64
	OuterR    float64
	Width     float64
	CentreX   float64
	CentreY   float64
}

type SweptCorridor struct {
	Slices []CorridorSlice
	MinW   float64
	MaxW   float64
}

func BuildCorridor(in Input, steps int) (SweptCorridor, error) {
	out, err := Compute(in)
	if err != nil {
		return SweptCorridor{}, err
	}
	if steps < 2 {
		steps = 16
	}
	if out.Infinite {
		return SweptCorridor{
			Slices: []CorridorSlice{{S: 0, InnerR: 0, OuterR: in.W, Width: in.W}},
			MinW:   in.W,
			MaxW:   in.W,
		}, nil
	}
	sign := 1.0
	if in.DeltaI < 0 {
		sign = -1.0
	}
	R := out.R
	turnRad := DegToRad(math.Abs(in.DeltaI)) * 2
	if turnRad <= 0 {
		turnRad = math.Pi / 4
	}
	slices := make([]CorridorSlice, 0, steps+1)
	minW := math.MaxFloat64
	maxW := 0.0
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		psi := sign * turnRad * t
		inner := R - in.W/2.0
		outer := R + in.W/2.0
		if inner < 0 {
			inner = 0
		}
		w := outer - inner
		cx := R * math.Sin(psi)
		cy := R * (1 - math.Cos(psi))
		if sign < 0 {
			cx = -cx
		}
		s := turnRad * R * t
		slices = append(slices, CorridorSlice{
			S: s, InnerR: inner, OuterR: outer, Width: w,
			CentreX: cx, CentreY: cy,
		})
		if w < minW {
			minW = w
		}
		if w > maxW {
			maxW = w
		}
	}
	return SweptCorridor{Slices: slices, MinW: minW, MaxW: maxW}, nil
}

func ClearanceAt(c SweptCorridor, s, obstacleX, obstacleY float64) float64 {
	if len(c.Slices) == 0 {
		return 0
	}
	slice := c.Slices[0]
	for i := 1; i < len(c.Slices); i++ {
		if c.Slices[i].S >= s {
			break
		}
		slice = c.Slices[i]
	}
	dx := obstacleX - slice.CentreX
	dy := obstacleY - slice.CentreY
	dist := math.Hypot(dx, dy)
	mid := (slice.InnerR + slice.OuterR) / 2
	return math.Abs(dist - mid) - slice.Width/2
}

func MinClearance(c SweptCorridor, obstacles [][2]float64) float64 {
	if len(obstacles) == 0 {
		return math.MaxFloat64
	}
	min := math.MaxFloat64
	for _, obs := range obstacles {
		for _, sl := range c.Slices {
			dx := obs[0] - sl.CentreX
			dy := obs[1] - sl.CentreY
			dist := math.Hypot(dx, dy)
			mid := (sl.InnerR + sl.OuterR) / 2
			cl := math.Abs(dist-mid) - sl.Width/2
			if cl < min {
				min = cl
			}
		}
	}
	return min
}

func CorridorEnvelope(c SweptCorridor) (minX, maxX, minY, maxY float64) {
	if len(c.Slices) == 0 {
		return 0, 0, 0, 0
	}
	minX = math.MaxFloat64
	maxX = -math.MaxFloat64
	minY = math.MaxFloat64
	maxY = -math.MaxFloat64
	for _, sl := range c.Slices {
		for _, r := range []float64{sl.InnerR, sl.OuterR} {
			x := sl.CentreX + r
			y := sl.CentreY + r
			if sl.CentreX-r < minX {
				minX = sl.CentreX - r
			}
			if x > maxX {
				maxX = x
			}
			if sl.CentreY-r < minY {
				minY = sl.CentreY - r
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return minX, maxX, minY, maxY
}

func FitsInWidth(in Input, requiredWidth float64) bool {
	c, err := BuildCorridor(in, 8)
	if err != nil {
		return false
	}
	return c.MinW >= requiredWidth
}

func TightestPoint(c SweptCorridor) (CorridorSlice, bool) {
	if len(c.Slices) == 0 {
		return CorridorSlice{}, false
	}
	best := c.Slices[0]
	for _, sl := range c.Slices[1:] {
		if sl.Width < best.Width {
			best = sl
		}
	}
	return best, true
}
