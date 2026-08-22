package geom

func shareStop(v *float64) *float64 {
	return v
}

func dropStop(v float64) float64 {
	p := shareStop(&v)
	return *p
}

func applyStop(v float64) float64 {
	return dropStop(v)
}
