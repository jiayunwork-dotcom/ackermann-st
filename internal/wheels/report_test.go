package wheels

import (
	"math"
	"strings"
	"testing"

	"ackermann-st/internal/geom"
)

func TestBuildReport(t *testing.T) {
	r := BuildReport(geom.Input{L: 2.5, W: 1.5, DeltaI: 15}, 3, 0.5, 1000, 0.5)
	curv := geom.StateAt(geom.Input{L: 2.5, W: 1.5, DeltaI: 15}, 3).CurvK
	loads := AxleLoads(1000, 0.5, 0.5, 1.5, 2.5, 3, curv)
	total := loads[0] + loads[1] + loads[2] + loads[3]
	if math.Abs(total-1000) > 1e-6 {
		t.Fatalf("loads must sum to mass, got %v", total)
	}
	if r.RearRight <= 0 {
		t.Fatalf("outer wheel load should be positive: %+v", r)
	}
	if !strings.Contains(r.Summary(), "Steering Report") {
		t.Fatalf("summary missing header")
	}
}

func TestLoadSheet(t *testing.T) {
	r := BuildReport(geom.Input{L: 2.5, W: 1.5, DeltaI: 10}, 8, 0.5, 1000, 0.5)
	st := geom.StateAt(geom.Input{L: 2.5, W: 1.5, DeltaI: 10}, 8)
	row := r.LoadSheet(st)
	if !strings.Contains(row, ",") {
		t.Fatalf("load sheet should be comma-separated")
	}
}
