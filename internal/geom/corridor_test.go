package geom

import "testing"

func TestBuildCorridorTurn(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 30}
	c, err := BuildCorridor(in, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Slices) != 9 {
		t.Fatalf("slices=%d", len(c.Slices))
	}
	if c.MinW <= 0 || c.MaxW <= 0 {
		t.Fatalf("width min=%v max=%v", c.MinW, c.MaxW)
	}
}

func TestClearanceAt(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 20}
	c, err := BuildCorridor(in, 4)
	if err != nil {
		t.Fatal(err)
	}
	cl := ClearanceAt(c, 0, 0, 0)
	if cl == 0 {
		t.Fatal("zero clearance")
	}
}

func TestFitsInWidth(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 10}
	if !FitsInWidth(in, 0.5) {
		t.Fatal("expected fit")
	}
}

func TestTightestPoint(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 35}
	c, err := BuildCorridor(in, 12)
	if err != nil {
		t.Fatal(err)
	}
	tp, ok := TightestPoint(c)
	if !ok {
		t.Fatal("no tightest")
	}
	if tp.Width != c.MinW {
		t.Fatalf("width=%v min=%v", tp.Width, c.MinW)
	}
}

func TestCorridorEnvelope(t *testing.T) {
	in := Input{L: 2.7, W: 1.5, DeltaI: 25}
	c, err := BuildCorridor(in, 6)
	if err != nil {
		t.Fatal(err)
	}
	minX, maxX, minY, maxY := CorridorEnvelope(c)
	if maxX <= minX || maxY <= minY {
		t.Fatalf("bad envelope x=[%v,%v] y=[%v,%v]", minX, maxX, minY, maxY)
	}
}
