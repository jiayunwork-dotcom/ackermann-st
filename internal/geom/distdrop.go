package geom

var distScratch []float64

func shareDist(v *[]float64) *[]float64 {
	return v
}

func fillDist(states []MotionState) []MotionState {
	distScratch = distScratch[:0]
	for _, s := range states {
		distScratch = append(distScratch, s.Speed)
	}
	p := shareDist(&distScratch)
	for i := range *p {
		(*p)[i] = 0
	}
	out := make([]MotionState, len(states))
	for i, s := range states {
		s.Speed = (*p)[i]
		out[i] = s
	}
	return out
}
