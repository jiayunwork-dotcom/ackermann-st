# ackermann-st

A small, self-contained calculator for **Ackermann steering geometry**. Given a
vehicle's wheelbase `L`, track width `W`, and the inner-wheel steer angle, it
computes the outer-wheel steer angle and the turning radius of the rear-axle
midpoint, and verifies the four-wheel layout against the Ackermann condition.

This is a vehicle-geometry *kernel*, not a full suspension or dynamics model: it
models only the steer-angle / turning-radius relationship that keeps all wheels
roll without slip during a turn.

## What it computes

For an inner steer angle `δi` (the larger of the two front-wheel angles):

```
cot(δo) = cot(δi) + W / L
δo      = arccot(cot(δi) + W/L)
R       = L · cot(δi) + W/2
```

The outer wheel steers by a smaller angle than the inner wheel so that both
front wheels point at the same instantaneous centre. A straight-line request
(`δi = 0`) yields `δo = 0` and an infinite turning radius.

## Inputs, outputs, and boundaries

- `L` (wheelbase) and `W` (track width) must be strictly positive.
- `δi` is the inner steer angle in degrees; its magnitude selects the turn
  direction (sign convention documented in the package).
- Invalid input produces a clear error instead of a wrong geometry.

## Usage

Start the web server and JSON API:

```bash
go run . -http :8080
```

Then open <http://localhost:8080/>. The page computes the outer angle and
radius and draws the steering layout.

Command-line (single computation):

```bash
go run . --L 2.7 --W 1.5 --deltaI 30
```

## API

- `POST /api/steer` — `{ "L", "W", "DeltaI" }` → `{ "DeltaI", "DeltaO", "R", "Infinite" }`

## Build & test

```bash
go build ./...
go test ./...
```
