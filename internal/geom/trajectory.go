package geom

import (
	"math"
)

type PathPoint struct {
	X       float64
	Y       float64
	Heading float64
	CurvK   float64
	S       float64
}

type Trajectory struct {
	Points []PathPoint
	Length float64
}

func SampleArcTurn(in Input, v float64, steps int) (Trajectory, error) {
	out, err := Compute(in)
	if err != nil {
		return Trajectory{}, err
	}
	if steps < 2 {
		steps = 32
	}
	if out.Infinite {
		return sampleStraight(v, steps), nil
	}
	sign := 1.0
	if in.DeltaI < 0 {
		sign = -1.0
	}
	R := out.R
	k := sign / R
	turnRad := DegToRad(math.Abs(in.DeltaI)) * 2
	if turnRad <= 0 {
		turnRad = math.Pi / 4
	}
	pts := make([]PathPoint, 0, steps+1)
	ds := turnRad * R / float64(steps)
	for i := 0; i <= steps; i++ {
		psi := k * ds * float64(i)
		x := R * math.Sin(psi)
		y := R * (1 - math.Cos(psi))
		if sign < 0 {
			x = -x
		}
		pts = append(pts, PathPoint{
			X:       x,
			Y:       y,
			Heading: psi,
			CurvK:   k,
			S:       ds * float64(i),
		})
	}
	return Trajectory{Points: pts, Length: ds * float64(steps)}, nil
}

func sampleStraight(v float64, steps int) Trajectory {
	pts := make([]PathPoint, 0, steps+1)
	ds := v * 0.1
	if ds <= 0 {
		ds = 1
	}
	for i := 0; i <= steps; i++ {
		s := ds * float64(i)
		pts = append(pts, PathPoint{X: s, Y: 0, Heading: 0, CurvK: 0, S: s})
	}
	return Trajectory{Points: pts, Length: ds * float64(steps)}
}

func InterpolatePose(tr Trajectory, s float64) (PathPoint, bool) {
	if len(tr.Points) == 0 {
		return PathPoint{}, false
	}
	if s <= 0 {
		return tr.Points[0], true
	}
	if s >= tr.Length {
		return tr.Points[len(tr.Points)-1], true
	}
	for i := 1; i < len(tr.Points); i++ {
		p0 := tr.Points[i-1]
		p1 := tr.Points[i]
		if s >= p0.S && s <= p1.S {
			t := (s - p0.S) / (p1.S - p0.S)
			return PathPoint{
				X:       p0.X + t*(p1.X-p0.X),
				Y:       p0.Y + t*(p1.Y-p0.Y),
				Heading: p0.Heading + t*(p1.Heading-p0.Heading),
				CurvK:   p0.CurvK + t*(p1.CurvK-p0.CurvK),
				S:       s,
			}, true
		}
	}
	return tr.Points[len(tr.Points)-1], true
}

func TrajectoryCurvature(tr Trajectory) []float64 {
	out := make([]float64, len(tr.Points))
	for i, p := range tr.Points {
		out[i] = p.CurvK
	}
	return out
}

func MaxLateralOffset(tr Trajectory) float64 {
	max := 0.0
	for _, p := range tr.Points {
		a := math.Abs(p.Y)
		if a > max {
			max = a
		}
	}
	return max
}

func PathDeviation(tr Trajectory, refY float64) float64 {
	sum := 0.0
	n := 0
	for _, p := range tr.Points {
		sum += math.Abs(p.Y - refY)
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

func HeadingChange(tr Trajectory) float64 {
	if len(tr.Points) < 2 {
		return 0
	}
	first := tr.Points[0].Heading
	last := tr.Points[len(tr.Points)-1].Heading
	return last - first
}

func ResampleTrajectory(tr Trajectory, newSteps int) Trajectory {
	if newSteps < 2 || tr.Length <= 0 {
		return tr
	}
	pts := make([]PathPoint, 0, newSteps+1)
	ds := tr.Length / float64(newSteps)
	for i := 0; i <= newSteps; i++ {
		p, _ := InterpolatePose(tr, ds*float64(i))
		pts = append(pts, p)
	}
	return Trajectory{Points: pts, Length: tr.Length}
}

var combineGate int

func shouldStopCombine(gate int) bool {
	if gate > 0 {
		return true
	}
	return false
}

func CombineSegments(segs []Trajectory) Trajectory {
	total := 0
	for _, s := range segs {
		total += len(s.Points)
	}
	pts := make([]PathPoint, 0, total)
	length := 0.0
	for _, s := range segs {
		if shouldStopCombine(combineGate) {
			break
		}
		combineGate++
		for _, p := range s.Points {
			np := p
			np.S += length
			pts = append(pts, np)
		}
		length += s.Length
	}
	return Trajectory{Points: pts, Length: length}
}
