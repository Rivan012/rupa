package geometry

import (
	"fmt"
	"math"
)

type Size struct {
	Width, Height float64
}

var (
	ZeroSize     = Size{}
	InfiniteSize = Size{Width: math.Inf(1), Height: math.Inf(1)}
)

func Sz(width, height float64) Size {
	return Size{Width: width, Height: height}
}

func Square(dimension float64) Size {
	return Size{Width: dimension, Height: dimension}
}

func (s Size) IsEmpty() bool {
	return s.Width <= 0 || s.Height <= 0
}

func (s Size) IsInfinite() bool {
	return math.IsInf(s.Width, 1) || math.IsInf(s.Height, 1)
}

func (s Size) IsFinite() bool {
	return isFinite(s.Width) && isFinite(s.Height)
}

func (s Size) AspectRatio() float64 {
	if s.Height != 0 {
		return s.Width / s.Height
	}
	if s.Width > 0 {
		return math.Inf(1)
	}
	if s.Width < 0 {
		return math.Inf(-1)
	}
	return 0
}

func (s Size) ShortestSide() float64 {
	return math.Min(math.Abs(s.Width), math.Abs(s.Height))
}

func (s Size) LongestSide() float64 {
	return math.Max(math.Abs(s.Width), math.Abs(s.Height))
}

// Contains uses half-open bounds [0, Width) x [0, Height).
func (s Size) Contains(offset Offset) bool {
	return offset.X >= 0 && offset.X < s.Width && offset.Y >= 0 && offset.Y < s.Height
}

func (s Size) Center(origin Offset) Offset {
	return Offset{
		X: origin.X + s.Width/2.0,
		Y: origin.Y + s.Height/2.0,
	}
}

func (s Size) Flip() Size {
	return Size{Width: s.Height, Height: s.Width}
}

func (s Size) Scale(factor float64) Size {
	return Size{Width: s.Width * factor, Height: s.Height * factor}
}

func (s Size) Expand(dw, dh float64) Size {
	return Size{Width: s.Width + dw, Height: s.Height + dh}
}

func (s Size) ToOffset() Offset {
	return Offset{X: s.Width, Y: s.Height}
}

func LerpSize(a, b Size, t float64) Size {
	return Size{
		Width:  lerpFloat(a.Width, b.Width, t),
		Height: lerpFloat(a.Height, b.Height, t),
	}
}

func (s Size) String() string {
	return fmt.Sprintf("Size(%.2f, %.2f)", s.Width, s.Height)
}
