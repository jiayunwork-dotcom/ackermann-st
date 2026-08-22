package wheels

import (
	"math"
	"testing"

	"ackermann-st/internal/geom"
)

func TestBuildLayoutAndRadii(t *testing.T) {
	in := geom.Input{L: 2.7, W: 1.5, DeltaI: 30}
	layout, err := BuildLayout(in)
	if err != nil {
		t.Fatalf("BuildLayout error: %v", err)
	}
	r := layout.Radii()
	// Four wheels, each radius must be finite and positive for a real turn.
	for _, radius := range r {
		if math.IsInf(radius, 0) || radius <= 0 {
			t.Errorf("wheel radius not positive/finite: %g", radius)
		}
	}
}

func TestCheckReportsConsistency(t *testing.T) {
	in := geom.Input{L: 2.7, W: 1.5, DeltaI: 30}
	layout, err := BuildLayout(in)
	if err != nil {
		t.Fatalf("BuildLayout error: %v", err)
	}
	rep := layout.Check(30, 2.7, 1.5)
	if !rep.Pass {
		t.Errorf("layout should pass Ackermann check, report: %+v", rep)
	}
}
