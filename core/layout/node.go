package layout

import "github.com/USERNAME/gofw/core/geometry"

type Box interface {
	Layout(constraints BoxConstraints) geometry.Size
	Constraints() BoxConstraints
	Size() geometry.Size
	Offset() geometry.Offset
	SetOffset(offset geometry.Offset)
	Bounds() geometry.Rect
}

type BaseBox struct {
	constraints BoxConstraints
	size        geometry.Size
	offset      geometry.Offset
}

func (b *BaseBox) Constraints() BoxConstraints {
	return b.constraints
}

func (b *BaseBox) Size() geometry.Size {
	return b.size
}

func (b *BaseBox) Offset() geometry.Offset {
	return b.offset
}

func (b *BaseBox) SetOffset(offset geometry.Offset) {
	b.offset = offset
}

func (b *BaseBox) Bounds() geometry.Rect {
	return geometry.RectFromOriginSize(b.offset, b.size)
}

// SetLayoutResult constrains desired to constraints, records both on the box, and returns the final size.
func (b *BaseBox) SetLayoutResult(constraints BoxConstraints, desired geometry.Size) geometry.Size {
	norm := constraints.Normalize()
	b.constraints = norm
	b.size = norm.Constrain(desired)
	return b.size
}

type FixedBox struct {
	BaseBox
	Width  float64
	Height float64
}

func NewFixedBox(width, height float64) *FixedBox {
	return &FixedBox{Width: width, Height: height}
}

func (f *FixedBox) Layout(constraints BoxConstraints) geometry.Size {
	return f.SetLayoutResult(constraints, geometry.Sz(f.Width, f.Height))
}

type CustomBox struct {
	BaseBox
	Measure func(constraints BoxConstraints) geometry.Size
}

func NewCustomBox(measure func(constraints BoxConstraints) geometry.Size) *CustomBox {
	return &CustomBox{Measure: measure}
}

func (c *CustomBox) Layout(constraints BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	if c.Measure == nil {
		return c.SetLayoutResult(norm, norm.Smallest())
	}
	return c.SetLayoutResult(norm, c.Measure(norm))
}
