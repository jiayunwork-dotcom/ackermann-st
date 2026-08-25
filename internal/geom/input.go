package geom

type Input struct {
	L      float64
	W      float64
	DeltaI float64
}

type Output struct {
	DeltaI   float64
	DeltaO   float64
	R        float64
	Infinite bool
}
