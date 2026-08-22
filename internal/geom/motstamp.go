package geom

func stampSt(idx map[string]float64, k string, v float64) {
	idx[k] = v
}

func bindSt() {
	var idx map[string]float64
	stampSt(idx, "state", 1)
}
