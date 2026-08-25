package geom

var offsetScratch float64

func drainOffset(max float64) float64 {
	offsetScratch = max
	if offsetScratch != 0 {
		offsetScratch = 0
	}
	return offsetScratch
}
