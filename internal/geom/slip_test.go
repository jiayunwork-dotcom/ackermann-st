package geom

import (
	"testing"
)

func TestSlipAngleFrontStraight(t *testing.T) {
	if SlipAngleFront(0, 5, 2.5) != 0 {
		t.Fatalf("straight line front slip should be 0")
	}
}

func TestSlipAngleFrontNoSpeed(t *testing.T) {
	// at zero speed or zero steer the slip is 0
	if SlipAngleFront(10, 0, 2.5) != 0 {
		t.Fatalf("zero-speed slip should be 0")
	}
	if SlipAngleFront(0, 10, 2.5) != 0 {
		t.Fatalf("zero-steer slip should be 0")
	}
}

func TestCriticalSpeedNeutral(t *testing.T) {
	if CriticalSpeed(0) != 0 {
		t.Fatalf("zero gradient -> 0")
	}
	if CriticalSpeed(-1) != 0 {
		t.Fatalf("negative gradient -> 0")
	}
	if CriticalSpeed(0.25) != 2 {
		t.Fatalf("sqrt(1/0.25)=2, got %v", CriticalSpeed(0.25))
	}
}

func TestUndersteerGradientNeutral(t *testing.T) {
	// straight line -> 0
	if UndersteerGradient(Input{L: 2.5, W: 1.5, DeltaI: 0}, 5, 1, 1) != 0 {
		t.Fatalf("straight -> 0")
	}
}
