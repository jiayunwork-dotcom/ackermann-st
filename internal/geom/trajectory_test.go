package geom

import (
	"math"
	"testing"
)

func TestSampleArcTurnStraight(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 0}
	tr, err := SampleArcTurn(in, 10, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Points) != 9 {
		t.Fatalf("points=%d", len(tr.Points))
	}
}

func TestSampleArcTurnKnown(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 30}
	tr, err := SampleArcTurn(in, 5, 16)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Length <= 0 {
		t.Fatal("zero length")
	}
	last := tr.Points[len(tr.Points)-1]
	if math.Abs(last.Y) < 0.01 {
		t.Fatalf("expected lateral displacement, y=%v", last.Y)
	}
}

func TestInterpolatePose(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 20}
	tr, err := SampleArcTurn(in, 5, 10)
	if err != nil {
		t.Fatal(err)
	}
	mid, ok := InterpolatePose(tr, tr.Length/2)
	if !ok {
		t.Fatal("interpolate failed")
	}
	if mid.S <= 0 || mid.S >= tr.Length {
		t.Fatalf("bad s=%v", mid.S)
	}
}

func TestMaxLateralOffset(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 25}
	tr, err := SampleArcTurn(in, 5, 12)
	if err != nil {
		t.Fatal(err)
	}
	off := MaxLateralOffset(tr)
	if off <= 0 {
		t.Fatalf("offset=%v", off)
	}
}

func TestResampleTrajectory(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 15}
	tr, err := SampleArcTurn(in, 5, 8)
	if err != nil {
		t.Fatal(err)
	}
	rs := ResampleTrajectory(tr, 20)
	if len(rs.Points) != 21 {
		t.Fatalf("points=%d", len(rs.Points))
	}
}

func TestCombineSegments(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 10}
	a, err := SampleArcTurn(in, 5, 4)
	if err != nil {
		t.Fatal(err)
	}
	combined := CombineSegments([]Trajectory{a, a})
	if len(combined.Points) != len(a.Points)*2 {
		t.Fatalf("points=%d want=%d", len(combined.Points), len(a.Points)*2)
	}
}
