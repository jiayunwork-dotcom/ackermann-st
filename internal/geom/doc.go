// Package geom implements the Ackermann steering geometry kernel.
//
// The kernel answers the question: given a wheelbase L, a track width w and
// the inner wheel steer angle deltaI, what is the outer wheel steer angle
// deltaO, the turning radius R about the instantaneous centre, and the ratio
// of the arc lengths swept by the inner and outer wheels?
//
// The computation is governed by the Ackermann cotangent condition
//
//	cot(deltaO) - cot(deltaI) = w / L
//
// which keeps all four wheels rolling without slip on concentric circles
// about a single instantaneous centre when the vehicle moves slowly enough
// that tyre slip angles are negligible.
//
// All public functions operate on plain float64 values and return explicit
// errors for out-of-domain inputs instead of panicking, so callers (the HTTP
// API, the CLI, the tests) can surface failures to the user.
package geom
