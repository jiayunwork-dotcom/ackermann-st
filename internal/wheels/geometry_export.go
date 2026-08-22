package wheels

import (
	"fmt"
	"strings"

	"ackermann-st/internal/geom"
)

// LayoutCSV renders every reference point of the layout as a labelled table of
// x,y coordinates, one row per point. It is the textual counterpart of the
// geometric model used by the web console SVG renderer.
func (l Layout) LayoutCSV() string {
	var b strings.Builder
	b.WriteString("name,x,y\n")
	b.WriteString(fmt.Sprintf("instantCentre,%.4f,%.4f\n", l.InstantCentre.X, l.InstantCentre.Y))
	b.WriteString(fmt.Sprintf("rearMidpoint,%.4f,%.4f\n", l.RearMidpoint.X, l.RearMidpoint.Y))
	b.WriteString(fmt.Sprintf("rearInner,%.4f,%.4f\n", l.RearInner.X, l.RearInner.Y))
	b.WriteString(fmt.Sprintf("rearOuter,%.4f,%.4f\n", l.RearOuter.X, l.RearOuter.Y))
	b.WriteString(fmt.Sprintf("frontInner,%.4f,%.4f\n", l.FrontInner.X, l.FrontInner.Y))
	b.WriteString(fmt.Sprintf("frontOuter,%.4f,%.4f\n", l.FrontOuter.X, l.FrontOuter.Y))
	return b.String()
}

// WheelSpeedTable returns the four wheel speeds (FL, FR, RL, RR) for a centre
// speed v along the turn defined by in. It uses the radius of each wheel from
// the instantaneous centre. All entries are non-negative.
func WheelSpeedTable(in geom.Input, v float64) [4]float64 {
	lay, err := BuildLayout(in)
	if err != nil || lay.Infinite {
		return [4]float64{v, v, v, v}
	}
	return [4]float64{
		WheelSpeed(v, lay.FrontInnerR, lay.R),
		WheelSpeed(v, lay.FrontOuterR, lay.R),
		WheelSpeed(v, lay.RearInnerR, lay.R),
		WheelSpeed(v, lay.RearOuterR, lay.R),
	}
}

// CentreOffset returns the longitudinal offset (metres) of the instantaneous
// centre behind the rear axle for a given wheelbase and inner angle. For a
// straight line it returns 0.
func CentreOffset(in geom.Input) float64 {
	if in.DeltaI == 0 {
		return 0
	}
	out, err := geom.Compute(in)
	if err != nil {
		return 0
	}
	return out.R
}

// WheelbaseEstimate recovers the wheelbase from the front/rear axle midpoint
// speeds using the relation R = vF/vR * ... ; here we use radii directly.
// Provided as a diagnostic helper for field calibration.
func WheelbaseEstimate(frontSpeed, rearSpeed, track float64) float64 {
	if frontSpeed <= 0 || rearSpeed <= 0 {
		return 0
	}
	// R_rear/R_front = (Ra)/(Ra + w/2 ? no) ; use outer/inner ratio instead
	if frontSpeed == rearSpeed {
		return 0
	}
	return track * (frontSpeed + rearSpeed) / (2 * (frontSpeed - rearSpeed))
}
