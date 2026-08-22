package geom

import (
	"testing"
)

func TestDeviationSymmetric(t *testing.T) {
	a := Input{L: 2.5, W: 1.5, DeltaI: 10}
	b := Input{L: 2.5, W: 1.5, DeltaI: 10}
	rd, ad := Deviation(a, b)
	if rd != 0 || ad != 0 {
		t.Fatalf("identical should be 0: %v %v", rd, ad)
	}
}

func TestConsistencyScore(t *testing.T) {
	a := Input{L: 2.5, W: 1.5, DeltaI: 10}
	b := Input{L: 2.5, W: 1.5, DeltaI: 11}
	s := ConsistencyScore(a, b)
	if s < 0 || s > 1 {
		t.Fatalf("score out of range: %v", s)
	}
}

func TestMaxSteerForSpeed(t *testing.T) {
	d, ok := MaxSteerForSpeed(10, 2.5, 1.5, 3)
	if !ok {
		t.Fatalf("should be reachable")
	}
	if d <= 0 {
		t.Fatalf("expected positive steer, got %v", d)
	}
	if _, ok := MaxSteerForSpeed(10, 2.5, 1.5, 0); ok {
		t.Fatalf("zero aLatMax should be unreachable")
	}
}

func TestSweepBest(t *testing.T) {
	cands := []float64{5, 10, 15, 20}
	// targetR=20 is closest to the radius produced by delta=10 (R≈14.9)
	best, ok := SweepBest(cands, 2.5, 1.5, 20)
	if !ok {
		t.Fatalf("expected a best")
	}
	if best != 10 {
		t.Fatalf("expected 10 closest, got %v", best)
	}
	if _, ok := SweepBest(nil, 2.5, 1.5, 20); ok {
		t.Fatalf("empty should be false")
	}
}
