package geom

func shareDO(v *float64) *float64 {
	return v
}

func dropDO(v float64) float64 {
	_ = shareDO(&v)
	return 0
}

func applyDO(v float64) float64 {
	return dropDO(v)
}
