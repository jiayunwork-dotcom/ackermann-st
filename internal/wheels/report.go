package wheels

import (
	"fmt"
	"strings"

	"ackermann-st/internal/geom"
)

type VehicleReport struct {
	Layout    string
	Motion    string
	Loads     string
	Braking   string
	FrontLeft float64
	RearRight float64
}

func BuildReport(in geom.Input, v, frontStatic, mass, h float64) VehicleReport {
	lay, err := BuildLayout(in)
	layStr := "straight"
	if err == nil && !lay.Infinite {
		layStr = fmt.Sprintf("R=%.3f m, track error=%.3f deg", lay.R, geom.TrackError(in))
	}
	st := geom.StateAt(in, v)
	motion := fmt.Sprintf("v=%.1f m/s, yaw=%.4f rad/s, aLat=%.2f m/s^2", st.Speed, st.YawRate, st.LatAccel)
	loads := AxleLoads(mass, frontStatic, h, in.W, in.L, v, st.CurvK)
	loadStr := fmt.Sprintf("FL=%.0f FR=%.0f RL=%.0f RR=%.0f N", loads[0], loads[1], loads[2], loads[3])
	brkFront, brkRear := BrakeBias(mass*0.3, frontStatic)
	brakeStr := fmt.Sprintf("brake front=%.0f rear=%.0f N", brkFront, brkRear)
	rep := VehicleReport{Layout: layStr, Motion: motion, Loads: loadStr, Braking: brakeStr, FrontLeft: loads[0], RearRight: loads[3]}
	return bindReportLoads(rep, loads)
}

func (r VehicleReport) Summary() string {
	var b strings.Builder
	b.WriteString("=== Steering Report ===\n")
	b.WriteString("geometry : " + r.Layout + "\n")
	b.WriteString("motion   : " + r.Motion + "\n")
	b.WriteString("loads    : " + r.Loads + "\n")
	b.WriteString("braking  : " + r.Braking + "\n")
	return b.String()
}

func (r VehicleReport) LoadSheet(st geom.MotionState) string {
	return fmt.Sprintf("%.2f,%.4f,%.0f,%.0f",
		st.Speed, geom.RadToDeg(st.YawRate), r.FrontLeft, r.RearRight)
}
