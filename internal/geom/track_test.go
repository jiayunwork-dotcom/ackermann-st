package geom

import (
	"testing"
)

func TestTrackErrorStraight(t *testing.T) {
	if TrackError(Input{L: 2.5, W: 1.5, DeltaI: 0}) != 0 {
		t.Fatalf("straight -> 0 track error")
	}
}

func TestTrackErrorTurn(t *testing.T) {
	e := TrackError(Input{L: 2.5, W: 1.5, DeltaI: 15})
	if e <= 0 {
		t.Fatalf("turning should have positive track error: %v", e)
	}
}

func TestWheelbaseFromAngles(t *testing.T) {
	// construct a consistent pair using the real outer angle from a known L
	deltaO, err := OuterAngle(Input{L: 2.5, W: 1.5, DeltaI: 20})
	if err != nil {
		t.Fatal(err)
	}
	out := WheelbaseFromAngles(20, deltaO, 1.5)
	if out <= 0 {
		t.Fatalf("should recover a positive wheelbase, got %v", out)
	}
	// and a direct known pair
	if WheelbaseFromAngles(30, 20, 1.5) <= 0 {
		t.Fatalf("known pair should yield wheelbase")
	}
}

func TestGeometricEfficiency(t *testing.T) {
	eff := GeometricEfficiency(Input{L: 2.5, W: 1.5, DeltaI: 0})
	if eff != 1 {
		t.Fatalf("straight -> 1")
	}
}
