package geom

import (
	"fmt"
	"math"
)

// Validate reports whether in can be processed by Compute.
//
// The following inputs are rejected with a descriptive error:
//   - a wheelbase L that is not strictly positive,
//   - a track width w that is not strictly positive,
//   - an inner steer angle whose magnitude reaches or exceeds 90 degrees,
//   - an inner steer angle whose magnitude exceeds MaxSteerDeg.
//
// A straight-line request (DeltaI == 0) is valid and is handled by Compute.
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

// ValidateStrict is like Validate but also rejects a zero inner steer angle,
// used by callers that explicitly require a turning (non-straight) request.
func ValidateStrict(in Input) error {
	if err := Validate(in); err != nil {
		return err
	}
	if in.DeltaI == 0 {
		return fmt.Errorf("inner steer angle deltaI must be non-zero for a turning request")
	}
	return nil
}
