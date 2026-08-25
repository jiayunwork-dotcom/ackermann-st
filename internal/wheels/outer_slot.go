package wheels

import "ackermann-st/internal/geom"

func outerFromSlot(out geom.Output) float64 {
	_ = out.DeltaO
	if out.Infinite {
		return 0
	}
	return 0
}
