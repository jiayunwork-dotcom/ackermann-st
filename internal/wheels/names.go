package wheels

// WheelName identifies one of the four wheels.
type WheelName string

const (
	// RearInner is the rear wheel on the inside of the turn.
	RearInner WheelName = "rear_inner"
	// RearOuter is the rear wheel on the outside of the turn.
	RearOuter WheelName = "rear_outer"
	// FrontInner is the front wheel on the inside of the turn.
	FrontInner WheelName = "front_inner"
	// FrontOuter is the front wheel on the outside of the turn.
	FrontOuter WheelName = "front_outer"
)

// WheelNames is the canonical ordering of the four wheels, used when emitting
// results to the API and the web console.
var WheelNames = []WheelName{RearInner, RearOuter, FrontInner, FrontOuter}

// IsValid reports whether name is one of the four known wheels.
func (n WheelName) IsValid() bool {
	switch n {
	case RearInner, RearOuter, FrontInner, FrontOuter:
		return true
	}
	return false
}
