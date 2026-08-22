package geom

import "fmt"

func errPositive(name string, v float64) error {
	return fmt.Errorf("%s must be > 0, got %g", name, v)
}

func errAngleTooLarge(deg float64) error {
	return fmt.Errorf("inner steer angle |deltaI| must be < 90 degrees, got %g", deg)
}

func errRadiusTooSmall(R, w float64) error {
	return fmt.Errorf("radius %.6g too small for track width %.6g (need R > w/2)", R, w)
}

func errRadiusInfinite() error {
	return fmt.Errorf("cannot invert an infinite turning radius")
}
