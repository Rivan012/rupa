package geometry

import (
	"fmt"
	"math"
)

type EdgeInsets struct {
	Left, Top, Right, Bottom float64
}

var ZeroInsets = EdgeInsets{}

func InsetsAll(value float64) EdgeInsets {
	return EdgeInsets{Left: value, Top: value, Right: value, Bottom: value}
}

func InsetsSymmetric(horizontal, vertical float64) EdgeInsets {
	return EdgeInsets{
		Left:   horizontal,
		Top:    vertical,
		Right:  horizontal,
		Bottom: vertical,
	}
}

func InsetsLTRB(left, top, right, bottom float64) EdgeInsets {
	return EdgeInsets{Left: left, Top: top, Right: right, Bottom: bottom}
}

func (e EdgeInsets) Horizontal() float64 {
	return e.Left + e.Right
}

func (e EdgeInsets) Vertical() float64 {
	return e.Top + e.Bottom
}

func (e EdgeInsets) CollapsedSize() Size {
	return Size{Width: e.Horizontal(), Height: e.Vertical()}
}

func (e EdgeInsets) TopLeft() Offset {
	return Offset{X: e.Left, Y: e.Top}
}

func (e EdgeInsets) IsNonNegative() bool {
	return e.Left >= 0 && e.Top >= 0 && e.Right >= 0 && e.Bottom >= 0
}

func (e EdgeInsets) ClampNonNegative() EdgeInsets {
	return EdgeInsets{
		Left:   math.Max(0, e.Left),
		Top:    math.Max(0, e.Top),
		Right:  math.Max(0, e.Right),
		Bottom: math.Max(0, e.Bottom),
	}
}

func (e EdgeInsets) Add(other EdgeInsets) EdgeInsets {
	return EdgeInsets{
		Left:   e.Left + other.Left,
		Top:    e.Top + other.Top,
		Right:  e.Right + other.Right,
		Bottom: e.Bottom + other.Bottom,
	}
}

func (e EdgeInsets) InflateRect(r Rect) Rect {
	return Rect{
		Left:   r.Left - e.Left,
		Top:    r.Top - e.Top,
		Right:  r.Right + e.Right,
		Bottom: r.Bottom + e.Bottom,
	}
}

func (e EdgeInsets) DeflateRect(r Rect) Rect {
	return Rect{
		Left:   r.Left + e.Left,
		Top:    r.Top + e.Top,
		Right:  r.Right - e.Right,
		Bottom: r.Bottom - e.Bottom,
	}
}

func (e EdgeInsets) InflateSize(s Size) Size {
	return Size{
		Width:  s.Width + e.Horizontal(),
		Height: s.Height + e.Vertical(),
	}
}

func (e EdgeInsets) DeflateSize(s Size) Size {
	return Size{
		Width:  math.Max(0, s.Width-e.Horizontal()),
		Height: math.Max(0, s.Height-e.Vertical()),
	}
}

func LerpInsets(a, b EdgeInsets, t float64) EdgeInsets {
	return EdgeInsets{
		Left:   lerpFloat(a.Left, b.Left, t),
		Top:    lerpFloat(a.Top, b.Top, t),
		Right:  lerpFloat(a.Right, b.Right, t),
		Bottom: lerpFloat(a.Bottom, b.Bottom, t),
	}
}

func (e EdgeInsets) String() string {
	return fmt.Sprintf("EdgeInsets(%.2f, %.2f, %.2f, %.2f)", e.Left, e.Top, e.Right, e.Bottom)
}
