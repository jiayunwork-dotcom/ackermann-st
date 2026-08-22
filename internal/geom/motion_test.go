package geom

import (
	"math"
	"testing"
)

func TestStateAtStraight(t *testing.T) {
	s := StateAt(Input{L: 2.5, W: 1.5, DeltaI: 0}, 10)
	if s.CurvK != 0 || s.YawRate != 0 || s.LatAccel != 0 {
		t.Fatalf("straight should be all zero: %+v", s)
	}
}

func TestStateAtTurn(t *testing.T) {
	s := StateAt(Input{L: 2.5, W: 1.5, DeltaI: 15}, 10)
	if s.CurvK == 0 || s.YawRate == 0 || s.LatAccel == 0 {
		t.Fatalf("turn should have motion: %+v", s)
	}
}

func TestTravelDistance(t *testing.T) {
	states := []MotionState{
		{Speed: 10, CurvK: 0, YawRate: 0, LatAccel: 0},
		{Speed: 5, CurvK: 0.1, YawRate: 0.5, LatAccel: 5},
	}
	d, h := TravelDistance(states, 1)
	if d != 15 {
		t.Fatalf("distance should be 15, got %v", d)
	}
	if h <= 0 {
		t.Fatalf("heading should be positive, got %v", h)
	}
}

func TestStoppingDistance(t *testing.T) {
	s := StoppingDistance(20, 8, 1)
	want := 20.0*1 + (20.0*20.0)/(2*8) // 20 + 25 = 45
	if math.Abs(s-want) > 1e-9 {
		t.Fatalf("expected %v, got %v", want, s)
	}
}

func TestSpeedAtDistance(t *testing.T) {
	v := SpeedAtDistance(0, 2, 8, 0)
	// sqrt(2*a*s) = sqrt(2*2*8) = sqrt(32) ≈ 5.65685
	if math.Abs(v-math.Sqrt(32)) > 1e-9 {
		t.Fatalf("expected %v, got %v", math.Sqrt(32), v)
	}
}
