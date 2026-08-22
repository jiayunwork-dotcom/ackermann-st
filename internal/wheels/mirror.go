package wheels

// MirrorX returns a copy of the layout with every x coordinate multiplied by
// sign. Passing the layout's TurnSign leaves it unchanged; passing -TurnSign
// flips the geometry to the opposite turn direction while preserving all radii
// (distances from the instantaneous centre are unaffected by the mirror).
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

// WithTurnDirection returns the layout mirrored to the actual turn direction
// encoded by dir: +1 keeps the positive-x geometry (left turn), -1 mirrors it
// (right turn). It is a convenience wrapper around MirrorX.
func (l Layout) WithTurnDirection(dir float64) Layout {
	if dir >= 0 {
		return l.MirrorX(1)
	}
	return l.MirrorX(-1)
}
