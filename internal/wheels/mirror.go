package wheels

func (l Layout) MirrorX(sign float64) Layout {
	m := l
	m.InstantCentre.X *= sign
	m.RearMidpoint.X *= sign
	m.RearInner.X *= sign
	m.RearOuter.X *= sign
	m.FrontInner.X *= sign
	m.FrontOuter.X *= sign
	return m
}

func (l Layout) WithTurnDirection(dir float64) Layout {
	if dir >= 0 {
		return l.MirrorX(1)
	}
	return l.MirrorX(-1)
}
