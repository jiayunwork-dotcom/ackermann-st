package geom

import (
	"math"
	"testing"
)

func TestComputeStraight(t *testing.T) {
	out, err := Compute(Input{L: 2.7, W: 1.5, DeltaI: 0})
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if !out.Infinite || out.DeltaO != 0 {
		t.Errorf("straight line should be infinite radius, got %+v", out)
	}
}

func TestComputeKnown(t *testing.T) {
	// L=2.7, W=1.5, deltaI=30°.
	// cotA = cot(30°) = 1.73205; cotB = 1.73205 + 1.5/2.7 = 2.28761
	// deltaO = arccot(2.28761) ≈ 23.612°; R = 2.7*1.73205 + 0.75 = 5.42655
	out, err := Compute(Input{L: 2.7, W: 1.5, DeltaI: 30})
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if math.Abs(out.DeltaO-23.612) > 1e-2 {
		t.Errorf("DeltaO = %g, want ~23.612", out.DeltaO)
	}
	if math.Abs(out.R-5.42655) > 1e-2 {
		t.Errorf("R = %g, want ~5.42655", out.R)
	}
	if out.DeltaO >= out.DeltaI {
		t.Errorf("outer angle should be smaller in magnitude than inner")
	}
}

func TestSatisfiesAckermann(t *testing.T) {
	// The cotangent identity must hold for the angles the kernel itself returns.
	out, err := Compute(Input{L: 2.7, W: 1.5, DeltaI: 30})
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	if !SatisfiesAckermann(30, out.DeltaO, 2.7, 1.5, 1e-2) {
		t.Errorf("Ackermann condition should hold for computed angles")
	}
}
