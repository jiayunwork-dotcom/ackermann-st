package wheels

import (
	"math"

	"ackermann-st/internal/geom"
)

type BicycleState struct {
	Vx      float64
	Vy      float64
	YawRate float64
	Beta    float64
}

type AxleStiffness struct {
	Front float64
	Rear  float64
}

func SteadyStateSideslip(v, deltaRad, a, b, cf, cr, m float64) float64 {
	if v <= 0 || cf <= 0 || cr <= 0 || m <= 0 {
		return 0
	}
	wheelbase := a + b
	if wheelbase <= 0 {
		return 0
	}
	num := (b*cr - a*cf)*deltaRad/v - m*a*b*deltaRad/(cf*wheelbase)
	den := cr + cf + m*v*v*(a*a*cf+b*b*cr)/(wheelbase*wheelbase*cf*cr)
	if den == 0 {
		return 0
	}
	return num / den
}

func YawRateFromSideslip(v, beta, a, b float64) float64 {
	if v <= 0 {
		return 0
	}
	wheelbase := a + b
	if wheelbase <= 0 {
		return 0
	}
	return v * (beta + a*beta/b) / wheelbase
}

func UndersteerMoment(in geom.Input, v float64, stiff AxleStiffness) float64 {
	out, err := geom.Compute(in)
	if err != nil || out.Infinite || v <= 0 {
		return 0
	}
	parallelR := in.L / math.Tan(geom.DegToRad(math.Abs(in.DeltaI)))
	if parallelR <= 0 {
		return 0
	}
	drift := (out.R - parallelR) * stiff.Front
	return drift * v * v
}

func RollGradient(track, h, stiff float64) float64 {
	if track <= 0 || stiff <= 0 {
		return 0
	}
	return 2 * h * stiff / (track * track)
}

func SteadyStateRoll(v, k, track, h, stiff float64) float64 {
	if v <= 0 || k == 0 {
		return 0
	}
	grad := RollGradient(track, h, stiff)
	if grad <= 0 {
		return 0
	}
	return v * v * k / grad
}

func LateralLoadFromRoll(roll, track, m, h float64) float64 {
	if track <= 0 {
		return 0
	}
	return m * h * math.Sin(roll) / track
}

func AckermannSteerError(in geom.Input) float64 {
	out, err := geom.Compute(in)
	if err != nil {
		return 0
	}
	return math.Abs(out.DeltaO - out.DeltaI)
}

func RequiredSteerForRadius(R, L, w float64) (deltaI float64, ok bool) {
	return geom.SteerForRadius(R, L, w)
}

func SpeedAtCurvatureLimit(mu, g, k float64) float64 {
	if mu <= 0 || k <= 0 {
		return 0
	}
	return math.Sqrt(mu * g / k)
}

func DecelFromDrag(v, cD, rho, area, mass, rolling float64) float64 {
	if mass <= 0 {
		return 0
	}
	drag := 0.5 * rho * cD * area * v * v
	return (drag + rolling) / mass
}

func IntegrateBicycle(state BicycleState, fx, fy, yawMoment, mass, iz, dt float64) BicycleState {
	if dt <= 0 || mass <= 0 {
		return state
	}
	ax := fx / mass
	ay := fy / mass
	vx := state.Vx + ax*dt
	vy := state.Vy + ay*dt
	yaw := state.YawRate + yawMoment/iz*dt
	beta := 0.0
	if vx != 0 {
		beta = math.Atan2(vy, vx)
	}
	return BicycleState{Vx: vx, Vy: vy, YawRate: yaw, Beta: beta}
}

func CentripetalForce(m, v, k float64) float64 {
	return m * v * v * k
}

func WeightTransferLongitudinal(m, h, wheelbase, ax float64) float64 {
	if wheelbase <= 0 {
		return 0
	}
	return m * h * ax / wheelbase
}

func DynamicAckermannCheck(in geom.Input, v float64, tol float64) bool {
	out, err := geom.Compute(in)
	if err != nil || out.Infinite {
		return in.DeltaI == 0
	}
	lay, err := BuildLayout(in)
	if err != nil || lay.Infinite {
		return false
	}
	ratio := lay.FrontOuterR / lay.FrontInnerR
	expected := (out.R + in.W/2) / (out.R - in.W/2)
	if out.R-in.W/2 <= 0 {
		return false
	}
	return math.Abs(ratio-expected) <= tol
}
