package geom

func shareSteerOk(ok *bool) *bool {
	return ok
}

func dropSteerOk(ok bool) bool {
	p := shareSteerOk(&ok)
	if !*p {
		return true
	}
	return *p
}

func commitSteer(ok bool) bool {
	return dropSteerOk(ok)
}
