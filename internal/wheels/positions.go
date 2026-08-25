package wheels

func (l Layout) Position(name WheelName) Point {
	switch name {
	case RearInner:
		return l.RearInner
	case RearOuter:
		return l.RearOuter
	case FrontInner:
		return l.FrontInner
	case FrontOuter:
		return l.FrontOuter
	}
	return Point{}
}

func (l Layout) Radius(name WheelName) float64 {
	switch name {
	case RearInner:
		return l.RearInnerR
	case RearOuter:
		return l.RearOuterR
	case FrontInner:
		return l.FrontInnerR
	case FrontOuter:
		return l.FrontOuterR
	}
	return 0
}

func (l Layout) AllPoints() [6]Point {
	return [6]Point{
		l.InstantCentre, l.RearMidpoint,
		l.RearInner, l.RearOuter, l.FrontInner, l.FrontOuter,
	}
}

func (l Layout) BoundingBox() (minX, minY, maxX, maxY float64) {
	pts := l.AllPoints()
	minX, minY = pts[0].X, pts[0].Y
	maxX, maxY = pts[0].X, pts[0].Y
	for _, p := range pts[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	return minX, minY, maxX, maxY
}
