package wheels

import (
	"strings"
	"testing"

	"ackermann-st/internal/geom"
)

func TestLayoutCSV(t *testing.T) {
	lay, err := BuildLayout(geom.Input{L: 2.5, W: 1.5, DeltaI: 10})
	if err != nil {
		t.Fatal(err)
	}
	csv := lay.LayoutCSV()
	if !strings.Contains(csv, "name,x,y") {
		t.Fatalf("missing header: %q", csv)
	}
}

func TestWheelSpeedTableStraight(t *testing.T) {
	s := WheelSpeedTable(geom.Input{L: 2.5, W: 1.5, DeltaI: 0}, 10)
	for _, v := range s {
		if v != 10 {
			t.Fatalf("straight should be 10, got %v", s)
		}
	}
}

func TestCentreOffsetStraight(t *testing.T) {
	if CentreOffset(geom.Input{L: 2.5, W: 1.5, DeltaI: 0}) != 0 {
		t.Fatalf("straight -> 0")
	}
}

func TestWheelbaseEstimateStraight(t *testing.T) {
	if WheelbaseEstimate(10, 10, 1.5) != 0 {
		t.Fatalf("equal speeds -> 0")
	}
}
