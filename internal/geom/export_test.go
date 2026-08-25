package geom

import (
	"strings"
	"testing"
)

func TestDescribeStraight(t *testing.T) {
	s := Describe(Input{L: 2.5, W: 1.5, DeltaI: 0})
	if !strings.Contains(s, "straight") {
		t.Fatalf("expected straight description, got %q", s)
	}
}

func TestDescribeTurn(t *testing.T) {
	s := Describe(Input{L: 2.5, W: 1.5, DeltaI: 15})
	if !strings.Contains(s, "R=") {
		t.Fatalf("expected radius in description, got %q", s)
	}
}

func TestCSVHasHeader(t *testing.T) {
	csv := CSV(Input{L: 2.5, W: 1.5}, 10, 5)
	if !strings.Contains(csv, "deltaI,deltaO,R") {
		t.Fatalf("csv missing header: %q", csv)
	}
}

func TestMaxDeviationPositive(t *testing.T) {
	d := MaxDeviation(Input{L: 2.5, W: 1.5}, 20, 2)
	if d <= 0 {
		t.Fatalf("max deviation should be positive")
	}
}
