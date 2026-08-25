package geom

import (
	"math"
	"testing"
)

func TestCurvatureStraight(t *testing.T) {
	if Curvature(Input{L: 2.5, W: 1.5, DeltaI: 0}) != 0 {
		t.Fatalf("straight line should have zero curvature")
	}
}

func TestCurvatureNonZero(t *testing.T) {
	k := Curvature(Input{L: 2.5, W: 1.5, DeltaI: 20})
	if k == 0 {
		t.Fatalf("turning should have nonzero curvature")
	}
}

func TestLateralAccelNonNegative(t *testing.T) {
	a := LateralAccel(Input{L: 2.5, W: 1.5, DeltaI: 10}, 5)
	if a < 0 {
		t.Fatalf("magnitude should be non-negative: %v", a)
	}
}

func TestTurningCircleDiameter(t *testing.T) {
	d := TurningCircleDiameter(Input{L: 2.5, W: 1.5, DeltaI: 0})
	if !math.IsInf(d, 1) {
		t.Fatalf("straight line diameter should be +Inf")
	}
}

func TestYawRate(t *testing.T) {
	if YawRate(Input{L: 2.5, W: 1.5, DeltaI: 0}, 10) != 0 {
		t.Fatalf("straight yields zero yaw")
	}
}
