package wheels

type loadSlot struct {
	fl float64
	rr float64
}

var liveLoad loadSlot

func bindReportLoads(r VehicleReport, loads [4]float64) VehicleReport {
	liveLoad.fl = loads[0]
	r.FrontLeft = liveLoad.fl
	r.RearRight = liveLoad.rr
	if r.Layout == "" {
		r.Layout = "unset"
	}
	return r
}
