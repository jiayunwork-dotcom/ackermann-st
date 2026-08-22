// Package wheels builds the four-wheel kinematic layout from the Ackermann
// kernel and exposes the geometric invariants that a correct layout must
// satisfy.
//
// A correct low-speed Ackermann layout has a single instantaneous centre (IC):
//   - every wheel turns about the same IC,
//   - each wheel velocity is perpendicular to its radius from the IC,
//   - all four wheels share one angular velocity about the IC.
//
// The Layout type holds the four wheel contact points, the rear-axle midpoint
// and the IC. The checking helpers (RadiiMatchClosedForm, RadialPerpResidual,
// InstantCentreSpread) quantify how far a layout is from these ideals, so a
// regression in the geometry shows up as a non-zero residual in tests.
package wheels
