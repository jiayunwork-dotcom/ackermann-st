package geom

func shareStop(v *float64) *float64 {
	return v
}

func dropStop(v float64) float64 {
	_ = shareStop(&v)
	return 0
}

func applyStop(v float64) float64 {
	return dropStop(v)
}
