package wheels

import (
	"testing"

	"ackermann-st/internal/geom"
)

func TestWheelSpeedStraight(t *testing.T) {
	if WheelSpeed(10, 5, 0) != 10 {
		t.Fatalf("straight -> vC")
	}
}

func TestWheelSpeedTurn(t *testing.T) {
	v := WheelSpeed(10, 15, 10)
	if v != 15 {
		t.Fatalf("expected 15, got %v", v)
	}
}

func TestOuterInnerSpeedRatio(t *testing.T) {
	r := OuterInnerSpeedRatio(geom.Input{L: 2.5, W: 1.5, DeltaI: 15})
	if r <= 1 {
		t.Fatalf("outer should be faster: %v", r)
	}
}

func TestYawFromWheels(t *testing.T) {
	y := YawFromWheels(10, 12, 1.5)
	if y <= 0 {
		t.Fatalf("expected positive yaw rate, got %v", y)
	}
}

func TestRotationAngle(t *testing.T) {
	if RotationAngle(10, 0) != 0 {
		t.Fatalf("radius 0 -> 0")
	}
	if RotationAngle(6.28, 0.314) != 20 {
		t.Fatalf("6.28/0.314=20, got %v", RotationAngle(6.28, 0.314))
	}
}

func TestPathLength(t *testing.T) {
	if PathLength(1.57, 0) != 0 {
		t.Fatalf("R=0 -> 0")
	}
	if PathLength(1, 10) != 10 {
		t.Fatalf("psi*R = 10, got %v", PathLength(1, 10))
	}
}
