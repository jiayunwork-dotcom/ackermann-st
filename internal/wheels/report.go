package wheels

import (
	"fmt"
	"strings"

	"ackermann-st/internal/geom"
)

// VehicleReport assembles a textual diagnostic for a full vehicle given a
// steering request and dynamic state. It pulls together geometry, loads and
// suspension so a caller gets a single coherent snapshot without importing the
// sub-packages.
type VehicleReport struct {
	Layout    string
	Motion    string
	Loads     string
	Braking   string
	FrontLeft float64
	RearRight float64
}

// BuildReport produces a VehicleReport for the given geometry and a forward
// speed. frontStatic is the static front load fraction and mass is the mass.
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
	brkFront, brkRear := BrakeBias(mass*0.3, frontStatic) // assume 0.3g braking demand
	brakeStr := fmt.Sprintf("brake front=%.0f rear=%.0f N", brkFront, brkRear)
	return VehicleReport{Layout: layStr, Motion: motion, Loads: loadStr, Braking: brakeStr, FrontLeft: loads[0], RearRight: loads[3]}
}

// Summary renders the VehicleReport as a multi-line block for logging or display.
func (r VehicleReport) Summary() string {
	var b strings.Builder
	b.WriteString("=== Steering Report ===\n")
	b.WriteString("geometry : " + r.Layout + "\n")
	b.WriteString("motion   : " + r.Motion + "\n")
	b.WriteString("loads    : " + r.Loads + "\n")
	b.WriteString("braking  : " + r.Braking + "\n")
	return b.String()
}

// LoadSheet returns a compact comma-separated row for batch logging: speed,
// yaw rate (deg/s), front-left load, rear-right load.
func (r VehicleReport) LoadSheet(st geom.MotionState) string {
	return fmt.Sprintf("%.2f,%.4f,%.0f,%.0f",
		st.Speed, geom.RadToDeg(st.YawRate), r.FrontLeft, r.RearRight)
}
