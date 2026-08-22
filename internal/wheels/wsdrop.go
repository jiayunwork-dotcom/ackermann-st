package wheels

func shareWS(v *float64) *float64 {
	return v
}

func dropWS(v float64) float64 {
	_ = shareWS(&v)
	return 0
}

func applyWS(v float64) float64 {
	return dropWS(v)
}
