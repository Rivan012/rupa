package layout

import "github.com/Rivan012/rupa/core/geometry"

type Axis uint8

const (
	Horizontal Axis = iota
	Vertical
)

func (a Axis) Flip() Axis {
	if a == Horizontal {
		return Vertical
	}
	return Horizontal
}

// Alignment uses (-1, -1) for top-left, (0, 0) for center, and (1, 1) for bottom-right.
type Alignment struct {
	X, Y float64
}

var (
	AlignTopLeft      = Alignment{X: -1, Y: -1}
	AlignTopCenter    = Alignment{X: 0, Y: -1}
	AlignTopRight     = Alignment{X: 1, Y: -1}
	AlignCenterLeft   = Alignment{X: -1, Y: 0}
	AlignCenter       = Alignment{X: 0, Y: 0}
	AlignCenterRight  = Alignment{X: 1, Y: 0}
	AlignBottomLeft   = Alignment{X: -1, Y: 1}
	AlignBottomCenter = Alignment{X: 0, Y: 1}
	AlignBottomRight  = Alignment{X: 1, Y: 1}
)

func (a Alignment) AlongOffset(other geometry.Offset) geometry.Offset {
	cx := other.X / 2.0
	cy := other.Y / 2.0
	return geometry.Offset{
		X: cx + a.X*cx,
		Y: cy + a.Y*cy,
	}
}

func (a Alignment) AlongSize(other geometry.Size) geometry.Offset {
	return a.AlongOffset(other.ToOffset())
}

func (a Alignment) ComputeOffset(parent, child geometry.Size) geometry.Offset {
	return geometry.Offset{
		X: (parent.Width - child.Width) * (a.X + 1.0) / 2.0,
		Y: (parent.Height - child.Height) * (a.Y + 1.0) / 2.0,
	}
}

func (a Alignment) Inscribe(child geometry.Size, parent geometry.Rect) geometry.Rect {
	off := a.ComputeOffset(parent.Size(), child)
	return geometry.RectFromLTWH(parent.Left+off.X, parent.Top+off.Y, child.Width, child.Height)
}

type MainAxisSize uint8

const (
	MainAxisMin MainAxisSize = iota
	MainAxisMax
)

type MainAxisAlignment uint8

const (
	MainAxisStart MainAxisAlignment = iota
	MainAxisEnd
	MainAxisCenter
	MainAxisSpaceBetween
	MainAxisSpaceAround
	MainAxisSpaceEvenly
)

type CrossAxisAlignment uint8

const (
	CrossAxisStart CrossAxisAlignment = iota
	CrossAxisEnd
	CrossAxisCenter
	CrossAxisStretch
)

type FlexFit uint8

const (
	FlexLoose FlexFit = iota
	FlexTight
)

type StackFit uint8

const (
	StackLoose StackFit = iota
	StackExpand
)
