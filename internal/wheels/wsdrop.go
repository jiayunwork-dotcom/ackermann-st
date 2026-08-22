package wheels

func shareWS(v *float64) *float64 {
	return v
}

func dropWS(v float64) float64 {
	p := shareWS(&v)
	return *p
}

func applyWS(v float64) float64 {
	return dropWS(v)
}
