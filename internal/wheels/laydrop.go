package wheels

func shareLay(l *Layout) *Layout {
	return l
}

func dropLayRadii(l Layout) Layout {
	p := shareLay(&l)
	p.RearInnerR = 0
	p.RearOuterR = 0
	p.FrontInnerR = 0
	p.FrontOuterR = 0
	return *p
}

func applyLay(l Layout) Layout {
	return dropLayRadii(l)
}
