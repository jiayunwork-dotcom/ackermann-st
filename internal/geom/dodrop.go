package geom

func shareDO(v *float64) *float64 {
	return v
}

func dropDO(v float64) float64 {
	p := shareDO(&v)
	return *p
}

func applyDO(v float64) float64 {
	return dropDO(v)
}
