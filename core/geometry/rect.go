package geometry

import (
	"fmt"
	"math"
)

type Rect struct {
	Left, Top, Right, Bottom float64
}

var ZeroRect = Rect{}

func RectFromLTRB(left, top, right, bottom float64) Rect {
	return Rect{Left: left, Top: top, Right: right, Bottom: bottom}
}

func RectFromLTWH(left, top, width, height float64) Rect {
	return Rect{
		Left:   left,
		Top:    top,
		Right:  left + width,
		Bottom: top + height,
	}
}

func RectFromOriginSize(origin Offset, size Size) Rect {
	return RectFromLTWH(origin.X, origin.Y, size.Width, size.Height)
}

func RectFromCenter(center Offset, width, height float64) Rect {
	hw := width / 2.0
	hh := height / 2.0
	return Rect{
		Left:   center.X - hw,
		Top:    center.Y - hh,
		Right:  center.X + hw,
		Bottom: center.Y + hh,
	}
}

func RectFromPoints(a, b Offset) Rect {
	return Rect{
		Left:   math.Min(a.X, b.X),
		Top:    math.Min(a.Y, b.Y),
		Right:  math.Max(a.X, b.X),
		Bottom: math.Max(a.Y, b.Y),
	}
}

func (r Rect) Width() float64 {
	return r.Right - r.Left
}

func (r Rect) Height() float64 {
	return r.Bottom - r.Top
}

func (r Rect) Size() Size {
	return Size{Width: r.Width(), Height: r.Height()}
}

func (r Rect) TopLeft() Offset {
	return Offset{X: r.Left, Y: r.Top}
}

func (r Rect) TopRight() Offset {
	return Offset{X: r.Right, Y: r.Top}
}

func (r Rect) BottomLeft() Offset {
	return Offset{X: r.Left, Y: r.Bottom}
}

func (r Rect) BottomRight() Offset {
	return Offset{X: r.Right, Y: r.Bottom}
}

func (r Rect) Center() Offset {
	return Offset{
		X: r.Left + r.Width()/2.0,
		Y: r.Top + r.Height()/2.0,
	}
}

func (r Rect) IsEmpty() bool {
	return r.Left >= r.Right || r.Top >= r.Bottom
}

func (r Rect) IsFinite() bool {
	return isFinite(r.Left) && isFinite(r.Top) && isFinite(r.Right) && isFinite(r.Bottom)
}

func (r Rect) HasNaN() bool {
	return math.IsNaN(r.Left) || math.IsNaN(r.Top) || math.IsNaN(r.Right) || math.IsNaN(r.Bottom)
}

func (r Rect) Shift(offset Offset) Rect {
	return r.Translate(offset.X, offset.Y)
}

func (r Rect) Translate(dx, dy float64) Rect {
	return Rect{
		Left:   r.Left + dx,
		Top:    r.Top + dy,
		Right:  r.Right + dx,
		Bottom: r.Bottom + dy,
	}
}

func (r Rect) Inflate(delta float64) Rect {
	return Rect{
		Left:   r.Left - delta,
		Top:    r.Top - delta,
		Right:  r.Right + delta,
		Bottom: r.Bottom + delta,
	}
}

func (r Rect) Deflate(delta float64) Rect {
	return r.Inflate(-delta)
}

// Contains uses half-open bounds [Left, Right) x [Top, Bottom) so adjacent rects do not double-hit.
func (r Rect) Contains(point Offset) bool {
	return point.X >= r.Left && point.X < r.Right && point.Y >= r.Top && point.Y < r.Bottom
}

func (r Rect) Overlaps(other Rect) bool {
	if r.IsEmpty() || other.IsEmpty() {
		return false
	}
	return r.Right > other.Left && other.Right > r.Left &&
		r.Bottom > other.Top && other.Bottom > r.Top
}

func (r Rect) Intersect(other Rect) Rect {
	return Rect{
		Left:   math.Max(r.Left, other.Left),
		Top:    math.Max(r.Top, other.Top),
		Right:  math.Min(r.Right, other.Right),
		Bottom: math.Min(r.Bottom, other.Bottom),
	}
}

func (r Rect) ExpandToInclude(other Rect) Rect {
	if r.IsEmpty() {
		return other
	}
	if other.IsEmpty() {
		return r
	}
	return Rect{
		Left:   math.Min(r.Left, other.Left),
		Top:    math.Min(r.Top, other.Top),
		Right:  math.Max(r.Right, other.Right),
		Bottom: math.Max(r.Bottom, other.Bottom),
	}
}

func LerpRect(a, b Rect, t float64) Rect {
	return Rect{
		Left:   lerpFloat(a.Left, b.Left, t),
		Top:    lerpFloat(a.Top, b.Top, t),
		Right:  lerpFloat(a.Right, b.Right, t),
		Bottom: lerpFloat(a.Bottom, b.Bottom, t),
	}
}

func (r Rect) String() string {
	return fmt.Sprintf("Rect(%.2f, %.2f, %.2f, %.2f)", r.Left, r.Top, r.Right, r.Bottom)
}
