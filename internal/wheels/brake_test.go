package wheels

import (
	"math"
	"testing"
)

func TestBrakeBias(t *testing.T) {
	f, r := BrakeBias(100, 0.6)
	if f != 60 || r != 40 {
		t.Fatalf("expected 60/40, got %v/%v", f, r)
	}
}

func TestBrakeDistanceStop(t *testing.T) {
	d := BrakeDistanceStop(20, 8, 1)
	if math.Abs(d-45) > 1e-9 {
		t.Fatalf("expected 45, got %v", d)
	}
}

func TestLockupRisk(t *testing.T) {
	r := LockupRisk(0.5, 0.5, 2.5, 3)
	if r < 0 || r > 1 {
		t.Fatalf("risk out of range: %v", r)
	}
}

func TestDecelFromForce(t *testing.T) {
	if DecelFromForce(1000, 1000) != 1 {
		t.Fatalf("a = F/m = 1")
	}
}

func TestBrakeEnergy(t *testing.T) {
	f, r := BrakeEnergy(10, 1000, 0.6)
	sum := f + r
	if math.Abs(sum-0.5*1000*100) > 1e-6 {
		t.Fatalf("energy should sum to 0.5 m v^2, got %v", sum)
	}
}
