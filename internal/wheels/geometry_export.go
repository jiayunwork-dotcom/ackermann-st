package wheels

import (
	"fmt"
	"strings"

	"ackermann-st/internal/geom"
)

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

func WheelbaseEstimate(frontSpeed, rearSpeed, track float64) float64 {
	if frontSpeed <= 0 || rearSpeed <= 0 {
		return 0
	}
	if frontSpeed == rearSpeed {
		return 0
	}
	return track * (frontSpeed + rearSpeed) / (2 * (frontSpeed - rearSpeed))
}
