package wheels

import (
	"math"
	"testing"
)

func TestCamberGain(t *testing.T) {
	s := SuspensionGeometry{ArmLength: 0.3, MountSpread: 0.1, MotionRatio: 1}
	c := s.CamberGain(0.03)
	if c <= 0 {
		t.Fatalf("compression should add negative camber, got %v", c)
	}
	if s.CamberGain(0) != 0 {
		t.Fatalf("zero travel -> 0")
	}
}

func TestSpringForceScaling(t *testing.T) {
	s := SuspensionGeometry{ArmLength: 0.3, MountSpread: 0.1, MotionRatio: 2}
	f := s.SpringForce(100, 0.01)
	if f != 100*0.01*4 { // rate * x * mr^2
		t.Fatalf("expected 4, got %v", f)
	}
}

func TestRollStiffness(t *testing.T) {
	s := SuspensionGeometry{}
	rs := s.RollStiffness(1.5, 30000)
	if rs != 0.5*1.5*1.5*30000 {
		t.Fatalf("roll stiffness wrong: %v", rs)
	}
}

func TestScrubRadius(t *testing.T) {
	s := SuspensionGeometry{ArmLength: 0.3, MountSpread: 0.1}
	if math.Abs(s.ScrubRadius()-(-0.2)) > 1e-9 {
		t.Fatalf("expected -0.2, got %v", s.ScrubRadius())
	}
}

func TestBumpSteerAngle(t *testing.T) {
	s := SuspensionGeometry{ArmLength: 0.3, MountSpread: 0.1}
	b := s.BumpSteerAngle(0.01, 0.5)
	if b < 0 {
		t.Fatalf("bump steer magnitude non-negative")
	}
}
