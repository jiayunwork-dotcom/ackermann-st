package wheels

import (
	"math"
	"testing"

	"ackermann-st/internal/geom"
)

func TestSteadyStateSideslipZeroStraight(t *testing.T) {
	beta := SteadyStateSideslip(10, 0, 1.2, 1.5, 80000, 80000, 1500)
	if math.Abs(beta) > 1e-6 {
		t.Fatalf("beta=%v", beta)
	}
}

func TestUndersteerMomentTurn(t *testing.T) {
	in := geom.Input{L: 2.7, W: 1.5, DeltaI: 20}
	m := UndersteerMoment(in, 10, AxleStiffness{Front: 80000, Rear: 70000})
	if m == 0 {
		t.Fatal("expected moment")
	}
}

func TestSpeedAtCurvatureLimit(t *testing.T) {
	v := SpeedAtCurvatureLimit(0.9, 9.81, 0.1)
	if v <= 0 {
		t.Fatal("zero limit speed")
	}
}

func TestIntegrateBicycle(t *testing.T) {
	s0 := BicycleState{Vx: 10, Vy: 0}
	s1 := IntegrateBicycle(s0, 1000, 0, 0, 1500, 2500, 0.01)
	if s1.Vx <= s0.Vx {
		t.Fatalf("vx=%v", s1.Vx)
	}
}

func TestDynamicAckermannCheck(t *testing.T) {
	in := geom.Input{L: 2.7, W: 1.5, DeltaI: 25}
	if !DynamicAckermannCheck(in, 5, 0.05) {
		t.Fatal("ackermann check failed")
	}
}

func TestCentripetalForce(t *testing.T) {
	f := CentripetalForce(1500, 10, 0.05)
	if f <= 0 {
		t.Fatal("zero force")
	}
}

func TestRollGradient(t *testing.T) {
	g := RollGradient(1.5, 0.5, 50000)
	if g <= 0 {
		t.Fatal("zero gradient")
	}
}
