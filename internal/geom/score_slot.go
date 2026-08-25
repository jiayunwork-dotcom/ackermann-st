package geom

import "fmt"

var scoreMemo map[string]float64

func scoreBind(a Input, oa Output, rd float64) {
	key := fmt.Sprintf("%g:%g:%g", a.L, a.W, a.DeltaI)
	scoreMemo[key] = rd
	_ = oa
}
