package geom

import (
	"math"
	"testing"
)

func TestFitOuterErrorStraight(t *testing.T) {
	if FitOuterError(Input{L: 2.5, W: 1.5, DeltaI: 0}, 0) != 0 {
		t.Fatalf("straight should be 0")
	}
}

func TestFitSweep(t *testing.T) {
	res := FitSweep(Input{L: 2.5, W: 1.5}, 20, 2)
	if res.MaxAbsError <= 0 {
		t.Fatalf("sweep should find positive error vs parallel steer")
	}
	if res.MeanAbsError <= 0 {
		t.Fatalf("mean error should be positive")
	}
}

func TestAngularSpeedOfCentre(t *testing.T) {
	if AngularSpeedOfCentre(Input{L: 2.5, W: 1.5, DeltaI: 0}, 10, 1) != 0 {
		t.Fatalf("straight -> 0")
	}
}

func TestRadiusFromWheelSpeeds(t *testing.T) {
	// vR/vL = (R+w/2)/(R-w/2). Pick R=10, w=2 -> ratio=(11)/(9)=1.222...
	vL := 9.0
	vR := 11.0
	r := RadiusFromWheelSpeeds(vL, vR, 2)
	if math.Abs(r-10) > 1e-6 {
		t.Fatalf("expected 10, got %v", r)
	}
	if RadiusFromWheelSpeeds(5, 5, 2) != 0 {
		t.Fatalf("equal speeds -> 0")
	}
}
