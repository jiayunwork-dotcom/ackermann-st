package geom

import (
	"fmt"
	"math"
)

func Validate(in Input) error {
	if in.L <= 0 {
		return fmt.Errorf("wheelbase L must be > 0, got %g", in.L)
	}
	if in.W <= 0 {
		return fmt.Errorf("track width w must be > 0, got %g", in.W)
	}
	if math.Abs(in.DeltaI) >= RightAngleDeg {
		return fmt.Errorf("inner steer angle |deltaI| must be < 90 degrees, got %g", in.DeltaI)
	}
	if math.Abs(in.DeltaI) > MaxSteerDeg {
		return fmt.Errorf("inner steer angle |deltaI| exceeds maximum %g degrees, got %g", MaxSteerDeg, in.DeltaI)
	}
	return nil
}

func ValidateStrict(in Input) error {
	if err := Validate(in); err != nil {
		return err
	}
	if in.DeltaI == 0 {
		return fmt.Errorf("inner steer angle deltaI must be non-zero for a turning request")
	}
	return nil
}
