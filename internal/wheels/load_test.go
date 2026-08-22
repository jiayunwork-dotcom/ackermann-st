package wheels

import (
	"math"
	"testing"
)

func TestLoadTransferBraking(t *testing.T) {
	f := LoadTransfer(0.5, 0.5, 2.5, 3)
	if f <= 0.5 {
		t.Fatalf("braking should shift load to front, got %v", f)
	}
}

func TestLoadTransferClamp(t *testing.T) {
	f := LoadTransfer(0.5, 0.5, 2.5, -100)
	if f < 0 || f > 1 {
		t.Fatalf("fraction out of range: %v", f)
	}
}

func TestLateralLoadTransfer(t *testing.T) {
	t2 := LateralLoadTransfer(0.5, 1.5, 10, 0.05)
	if t2 < 0 || t2 > 0.5 {
		t.Fatalf("transfer out of range: %v", t2)
	}
}

func TestCorneringCapacity(t *testing.T) {
	c := CorneringCapacity(1, 0.5, 1.5)
	if c <= 0 {
		t.Fatalf("capacity should be positive")
	}
	if CorneringCapacity(1, 0, 1.5) != 0 {
		t.Fatalf("h=0 -> 0")
	}
}

func TestTireForceLimit(t *testing.T) {
	f := TireForce(10, 0.1, 100, 0.8) // limit = 80
	if f > 80.0001 {
		t.Fatalf("force exceeds friction limit: %v", f)
	}
}

func TestAxleLoads(t *testing.T) {
	loads := AxleLoads(1000, 0.5, 0.5, 1.5, 2.5, 10, 0.05)
	sum := loads[0] + loads[1] + loads[2] + loads[3]
	if math.Abs(sum-1000) > 1e-6 {
		t.Fatalf("loads must sum to mass, got %v", sum)
	}
}
