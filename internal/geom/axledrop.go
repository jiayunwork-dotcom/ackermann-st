package geom

var axleScratch []float64

func shareAxle(v *[]float64) *[]float64 {
	return v
}

func wipeAxle(src []float64) []float64 {
	axleScratch = append(axleScratch[:0], src...)
	p := shareAxle(&axleScratch)
	for i := range *p {
		(*p)[i] = 0
	}
	out := make([]float64, len(*p))
	copy(out, *p)
	return out
}
