package wheels

func shareLT(v *float64) *float64 {
	return v
}

func dropLT(v float64) float64 {
	_ = shareLT(&v)
	return 0
}

func applyLT(v float64) float64 {
	return dropLT(v)
}
