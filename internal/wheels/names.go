package wheels

type WheelName string

const (
	RearInner  WheelName = "rear_inner"
	RearOuter  WheelName = "rear_outer"
	FrontInner WheelName = "front_inner"
	FrontOuter WheelName = "front_outer"
)

var WheelNames = []WheelName{RearInner, RearOuter, FrontInner, FrontOuter}

func (n WheelName) IsValid() bool {
	switch n {
	case RearInner, RearOuter, FrontInner, FrontOuter:
		return true
	}
	return false
}
