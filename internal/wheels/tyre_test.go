package wheels

import (
	"math"
	"testing"
)

func TestLateralForceSaturation(t *testing.T) {
	tp := TyreParams{CorneringStiffness: 80000, MuPeak: 1.0, Load: 4000}
	fy := tp.LateralForce(1.0)
	limit := tp.MuPeak * tp.Load
	if fy != limit {
		t.Fatalf("expected saturation fy=%v limit=%v", fy, limit)
	}
}

func TestCombinedForceCircle(t *testing.T) {
	tp := TyreParams{CorneringStiffness: 50000, LongitudinalStiffness: 50000, MuPeak: 1.0, Load: 3000}
	fx, fy := tp.CombinedForce(SlipState{Alpha: 0.3, Kappa: 0.3})
	util := SlipCircleUtilization(fx, fy, tp.MuPeak, tp.Load)
	if util > 1.01 {
		t.Fatalf("util=%v", util)
	}
}

func TestPacejkaLitePeak(t *testing.T) {
	B, C, D, E := 10.0, 1.9, 1.0, 0.97
	peak := 0.0
	for i := -100; i <= 100; i++ {
		a := float64(i) * 0.01
		f := PacejkaLite(a, B, C, D, E)
		if f > peak {
			peak = f
		}
	}
	if peak < 0.5 {
		t.Fatalf("peak=%v", peak)
	}
}

func TestOptimalBrakeBias(t *testing.T) {
	bias := OptimalBrakeBias(80000, 60000, 2.7, 0.5)
	if bias < 0 || bias > 1 {
		t.Fatalf("bias=%v", bias)
	}
}

func TestRollingResistance(t *testing.T) {
	f := RollingResistance(5000, 0.015)
	if f <= 0 {
		t.Fatal("zero rolling resistance")
	}
}

func TestSelfAligningMomentSign(t *testing.T) {
	m := SelfAligningMoment(0.1, 0.05, 1000)
	if m >= 0 {
		t.Fatalf("expected negative moment m=%v", m)
	}
}

func TestEffectiveRadius(t *testing.T) {
	r := EffectiveRadius(0.32, 0.01)
	if r >= 0.32 || r < 0.32*0.8 {
		t.Fatalf("r=%v", r)
	}
}

func TestTyreTemperatureEffect(t *testing.T) {
	stiff := TyreTemperatureEffect(50000, 80, 20)
	if stiff <= 0 || stiff > 50000 {
		t.Fatalf("stiff=%v", stiff)
	}
	if math.Abs(stiff-50000) < 1 {
		t.Fatal("expected temperature effect")
	}
}
