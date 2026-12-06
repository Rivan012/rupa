package layout

import (
	"fmt"
	"math"

	"github.com/Rivan012/rupa/core/geometry"
)

// BoxConstraints defines inclusive [MinWidth, MaxWidth] and [MinHeight, MaxHeight] bounds.
type BoxConstraints struct {
	MinWidth  float64
	MaxWidth  float64
	MinHeight float64
	MaxHeight float64
}

func NewConstraints(minW, maxW, minH, maxH float64) BoxConstraints {
	return BoxConstraints{
		MinWidth:  minW,
		MaxWidth:  maxW,
		MinHeight: minH,
		MaxHeight: maxH,
	}
}

func TightConstraints(size geometry.Size) BoxConstraints {
	w := math.Max(0, size.Width)
	h := math.Max(0, size.Height)
	return BoxConstraints{
		MinWidth:  w,
		MaxWidth:  w,
		MinHeight: h,
		MaxHeight: h,
	}
}

func LooseConstraints(size geometry.Size) BoxConstraints {
	return BoxConstraints{
		MinWidth:  0,
		MaxWidth:  math.Max(0, size.Width),
		MinHeight: 0,
		MaxHeight: math.Max(0, size.Height),
	}
}

func TightWidth(width float64) BoxConstraints {
	w := math.Max(0, width)
	return BoxConstraints{
		MinWidth:  w,
		MaxWidth:  w,
		MinHeight: 0,
		MaxHeight: math.Inf(1),
	}
}

func TightHeight(height float64) BoxConstraints {
	h := math.Max(0, height)
	return BoxConstraints{
		MinWidth:  0,
		MaxWidth:  math.Inf(1),
		MinHeight: h,
		MaxHeight: h,
	}
}

func ExpandConstraints() BoxConstraints {
	inf := math.Inf(1)
	return BoxConstraints{
		MinWidth:  inf,
		MaxWidth:  inf,
		MinHeight: inf,
		MaxHeight: inf,
	}
}

func UnboundedConstraints() BoxConstraints {
	inf := math.Inf(1)
	return BoxConstraints{
		MinWidth:  0,
		MaxWidth:  inf,
		MinHeight: 0,
		MaxHeight: inf,
	}
}

func (c BoxConstraints) HasTightWidth() bool {
	return c.MinWidth >= c.MaxWidth
}

func (c BoxConstraints) HasTightHeight() bool {
	return c.MinHeight >= c.MaxHeight
}

func (c BoxConstraints) IsTight() bool {
	return c.HasTightWidth() && c.HasTightHeight()
}

func (c BoxConstraints) HasBoundedWidth() bool {
	return !math.IsInf(c.MaxWidth, 1)
}

func (c BoxConstraints) HasBoundedHeight() bool {
	return !math.IsInf(c.MaxHeight, 1)
}

func (c BoxConstraints) HasInfiniteWidth() bool {
	return math.IsInf(c.MinWidth, 1)
}

func (c BoxConstraints) HasInfiniteHeight() bool {
	return math.IsInf(c.MinHeight, 1)
}

func (c BoxConstraints) IsNormalized() bool {
	return c.MinWidth >= 0 &&
		c.MinWidth <= c.MaxWidth &&
		c.MinHeight >= 0 &&
		c.MinHeight <= c.MaxHeight
}

func (c BoxConstraints) IsSatisfiedBy(size geometry.Size) bool {
	return size.Width >= c.MinWidth && size.Width <= c.MaxWidth &&
		size.Height >= c.MinHeight && size.Height <= c.MaxHeight
}

func (c BoxConstraints) Normalize() BoxConstraints {
	minW := math.Max(0, c.MinWidth)
	maxW := math.Max(minW, c.MaxWidth)
	minH := math.Max(0, c.MinHeight)
	maxH := math.Max(minH, c.MaxHeight)
	return BoxConstraints{
		MinWidth:  minW,
		MaxWidth:  maxW,
		MinHeight: minH,
		MaxHeight: maxH,
	}
}

// Enforce clamps c so that every size satisfying the result also satisfies parent.
func (c BoxConstraints) Enforce(parent BoxConstraints) BoxConstraints {
	p := parent.Normalize()
	return BoxConstraints{
		MinWidth:  clampBound(c.MinWidth, p.MinWidth, p.MaxWidth),
		MaxWidth:  clampBound(c.MaxWidth, p.MinWidth, p.MaxWidth),
		MinHeight: clampBound(c.MinHeight, p.MinHeight, p.MaxHeight),
		MaxHeight: clampBound(c.MaxHeight, p.MinHeight, p.MaxHeight),
	}
}

func (c BoxConstraints) ConstrainWidth(width float64) float64 {
	return clampBound(width, c.MinWidth, c.MaxWidth)
}

func (c BoxConstraints) ConstrainHeight(height float64) float64 {
	return clampBound(height, c.MinHeight, c.MaxHeight)
}

func (c BoxConstraints) Constrain(size geometry.Size) geometry.Size {
	return geometry.Size{
		Width:  c.ConstrainWidth(size.Width),
		Height: c.ConstrainHeight(size.Height),
	}
}

func (c BoxConstraints) ConstrainDimensions(width, height float64) geometry.Size {
	return geometry.Size{
		Width:  c.ConstrainWidth(width),
		Height: c.ConstrainHeight(height),
	}
}

func (c BoxConstraints) ConstrainWithAspectRatio(size geometry.Size) geometry.Size {
	if c.IsTight() {
		return c.Smallest()
	}
	w := size.Width
	h := size.Height
	if w <= 0 || h <= 0 {
		return c.Constrain(size)
	}

	aspect := w / h
	if w > c.MaxWidth {
		w = c.MaxWidth
		h = w / aspect
	}
	if h > c.MaxHeight {
		h = c.MaxHeight
		w = h * aspect
	}
	if w < c.MinWidth {
		w = c.MinWidth
		h = w / aspect
	}
	if h < c.MinHeight {
		h = c.MinHeight
		w = h * aspect
	}
	return c.ConstrainDimensions(w, h)
}

func (c BoxConstraints) Loosen() BoxConstraints {
	return BoxConstraints{
		MinWidth:  0,
		MaxWidth:  c.MaxWidth,
		MinHeight: 0,
		MaxHeight: c.MaxHeight,
	}
}

func (c BoxConstraints) Deflate(insets geometry.EdgeInsets) BoxConstraints {
	hz := insets.Horizontal()
	vt := insets.Vertical()
	minW := math.Max(0, c.MinWidth-hz)
	maxW := math.Max(minW, c.MaxWidth-hz)
	minH := math.Max(0, c.MinHeight-vt)
	maxH := math.Max(minH, c.MaxHeight-vt)
	return BoxConstraints{
		MinWidth:  minW,
		MaxWidth:  maxW,
		MinHeight: minH,
		MaxHeight: maxH,
	}
}

func (c BoxConstraints) Smallest() geometry.Size {
	return c.Constrain(geometry.ZeroSize)
}

func (c BoxConstraints) Biggest() geometry.Size {
	return c.Constrain(geometry.InfiniteSize)
}

func (c BoxConstraints) String() string {
	return fmt.Sprintf(
		"BoxConstraints(w: %.2f..%.2f, h: %.2f..%.2f)",
		c.MinWidth, c.MaxWidth, c.MinHeight, c.MaxHeight,
	)
}

func clampBound(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
