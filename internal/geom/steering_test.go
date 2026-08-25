package geom

import (
	"math"
	"testing"
)

func TestMultiAxleSteerFront(t *testing.T) {
	angles := MultiAxleSteer(10, 20, []float64{0, 3, 6})
	if angles[0] != 10 {
		t.Fatalf("front axle should equal input: %v", angles)
	}
	if len(angles) != 3 {
		t.Fatalf("expected 3 angles")
	}
}

func TestMinimumTurningRadius(t *testing.T) {
	r := MinimumTurningRadius(40, 2.5, 1.5)
	if r <= 0 || math.IsInf(r, 1) {
		t.Fatalf("expected finite positive radius, got %v", r)
	}
}

func TestSteerForRadius(t *testing.T) {
	d, ok := SteerForRadius(15, 2.5, 1.5)
	if !ok {
		t.Fatalf("radius 15 should be reachable")
	}
	if d <= 0 {
		t.Fatalf("expected positive steer, got %v", d)
	}
	if _, ok := SteerForRadius(0.1, 2.5, 1.5); ok {
		t.Fatalf("tiny radius should be unreachable")
	}
}
