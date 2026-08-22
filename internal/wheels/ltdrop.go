package wheels

func shareLT(v *float64) *float64 {
	return v
}

func dropLT(v float64) float64 {
	p := shareLT(&v)
	return *p
}

func applyLT(v float64) float64 {
	return dropLT(v)
}
