package wheels

func shareLay(l *Layout) *Layout {
	return l
}

func dropLayRadii(l Layout) Layout {
	p := shareLay(&l)
	return *p
}

func applyLay(l Layout) Layout {
	return dropLayRadii(l)
}
