package geometry

import (
	"fmt"
	"math"
)

type Offset struct {
	X, Y float64
}

type Point = Offset

var ZeroOffset = Offset{}

func Pt(x, y float64) Offset {
	return Offset{X: x, Y: y}
}

func (o Offset) Add(other Offset) Offset {
	return Offset{X: o.X + other.X, Y: o.Y + other.Y}
}

func (o Offset) Sub(other Offset) Offset {
	return Offset{X: o.X - other.X, Y: o.Y - other.Y}
}

func (o Offset) Scale(fx, fy float64) Offset {
	return Offset{X: o.X * fx, Y: o.Y * fy}
}

func (o Offset) Mul(scalar float64) Offset {
	return Offset{X: o.X * scalar, Y: o.Y * scalar}
}

func (o Offset) Div(scalar float64) Offset {
	return Offset{X: o.X / scalar, Y: o.Y / scalar}
}

func (o Offset) Negate() Offset {
	return Offset{X: -o.X, Y: -o.Y}
}

func (o Offset) Dot(other Offset) float64 {
	return o.X*other.X + o.Y*other.Y
}

func (o Offset) Cross(other Offset) float64 {
	return o.X*other.Y - o.Y*other.X
}

func (o Offset) Distance() float64 {
	return math.Hypot(o.X, o.Y)
}

func (o Offset) DistanceSquared() float64 {
	return o.X*o.X + o.Y*o.Y
}

func (o Offset) DistanceTo(other Offset) float64 {
	return o.Sub(other).Distance()
}

func (o Offset) Normalize() Offset {
	d := o.Distance()
	if d == 0 || math.IsNaN(d) || math.IsInf(d, 0) {
		return ZeroOffset
	}
	return Offset{X: o.X / d, Y: o.Y / d}
}

func (o Offset) Clamp(lo, hi Offset) Offset {
	return Offset{
		X: clampFloat(o.X, lo.X, hi.X),
		Y: clampFloat(o.Y, lo.Y, hi.Y),
	}
}

func (o Offset) IsFinite() bool {
	return isFinite(o.X) && isFinite(o.Y)
}

func LerpOffset(a, b Offset, t float64) Offset {
	return Offset{
		X: lerpFloat(a.X, b.X, t),
		Y: lerpFloat(a.Y, b.Y, t),
	}
}

func (o Offset) String() string {
	return fmt.Sprintf("Offset(%.2f, %.2f)", o.X, o.Y)
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func lerpFloat(a, b, t float64) float64 {
	return a + (b-a)*t
}

func isFinite(v float64) bool {
	return !math.IsInf(v, 0) && !math.IsNaN(v)
}
