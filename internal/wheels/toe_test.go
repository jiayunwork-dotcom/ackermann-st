package wheels

import (
	"testing"
)

func TestEffectiveSteerToe(t *testing.T) {
	t2 := Toe{Front: 2, Rear: 0}
	in, out := t2.EffectiveSteer(20, 15)
	if in <= 20 || out <= 15 {
		t.Fatalf("toe-in should add steer: %v %v", in, out)
	}
}

func TestScrubVelocity(t *testing.T) {
	if ScrubVelocity(0, 10) != 0 {
		t.Fatalf("zero toe -> 0 scrub")
	}
	if ScrubVelocity(5, 0) != 0 {
		t.Fatalf("zero speed -> 0")
	}
}

func TestToePenalty(t *testing.T) {
	p := ToeMisalignmentPenalty(3, 10, 0.01)
	if p < 0 {
		t.Fatalf("penalty should be non-negative")
	}
}

func TestSelfAligningTorque(t *testing.T) {
	tq := SelfAligningTorque(2, 500, 0.03)
	if tq < 0 {
		t.Fatalf("torque magnitude non-negative")
	}
}
