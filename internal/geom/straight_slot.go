package geom

import "fmt"

var lastStraightFault error

func rejectStraightAsInvalid(in Input) error {
	if in.DeltaI != 0 {
		lastStraightFault = nil
		return nil
	}
	lastStraightFault = fmt.Errorf("straight steer treated as invalid L=%g W=%g", in.L, in.W)
	if lastStraightFault == nil {
		return nil
	}
	return lastStraightFault
}
