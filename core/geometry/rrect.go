package geometry

import "math"

type Radius struct {
	X, Y float64
}

var ZeroRadius = Radius{}

func CircularRadius(r float64) Radius {
	return Radius{X: r, Y: r}
}

func EllipticalRadius(x, y float64) Radius {
	return Radius{X: x, Y: y}
}

func (r Radius) ClampNonNegative() Radius {
	return Radius{X: math.Max(0, r.X), Y: math.Max(0, r.Y)}
}

type RRect struct {
	Rect       Rect
	TopLeft    Radius
	TopRight   Radius
	BottomRight Radius
	BottomLeft Radius
}

func RRectFromRectAndRadius(rect Rect, radius Radius) RRect {
	r := radius.ClampNonNegative()
	return RRect{
		Rect:        rect,
		TopLeft:     r,
		TopRight:    r,
		BottomRight: r,
		BottomLeft:  r,
	}
}

func RRectFromRectAndCorners(rect Rect, tl, tr, br, bl Radius) RRect {
	return RRect{
		Rect:        rect,
		TopLeft:     tl.ClampNonNegative(),
		TopRight:    tr.ClampNonNegative(),
		BottomRight: br.ClampNonNegative(),
		BottomLeft:  bl.ClampNonNegative(),
	}
}

func (rr RRect) IsRect() bool {
	return (rr.TopLeft.X == 0 || rr.TopLeft.Y == 0) &&
		(rr.TopRight.X == 0 || rr.TopRight.Y == 0) &&
		(rr.BottomRight.X == 0 || rr.BottomRight.Y == 0) &&
		(rr.BottomLeft.X == 0 || rr.BottomLeft.Y == 0)
}

// ScaleRadii shrinks all corner radii uniformly when adjacent corners exceed an edge length.
func (rr RRect) ScaleRadii() RRect {
	w := rr.Rect.Width()
	h := rr.Rect.Height()
	if w <= 0 || h <= 0 {
		return RRect{Rect: rr.Rect}
	}

	tl := rr.TopLeft.ClampNonNegative()
	tr := rr.TopRight.ClampNonNegative()
	br := rr.BottomRight.ClampNonNegative()
	bl := rr.BottomLeft.ClampNonNegative()

	scale := 1.0
	scale = minScale(scale, tl.X+tr.X, w)
	scale = minScale(scale, bl.X+br.X, w)
	scale = minScale(scale, tl.Y+bl.Y, h)
	scale = minScale(scale, tr.Y+br.Y, h)

	if scale >= 1.0 {
		return RRect{Rect: rr.Rect, TopLeft: tl, TopRight: tr, BottomRight: br, BottomLeft: bl}
	}

	return RRect{
		Rect:        rr.Rect,
		TopLeft:     Radius{X: tl.X * scale, Y: tl.Y * scale},
		TopRight:    Radius{X: tr.X * scale, Y: tr.Y * scale},
		BottomRight: Radius{X: br.X * scale, Y: br.Y * scale},
		BottomLeft:  Radius{X: bl.X * scale, Y: bl.Y * scale},
	}
}

func (rr RRect) Contains(point Offset) bool {
	if !rr.Rect.Contains(point) {
		return false
	}
	s := rr.ScaleRadii()
	r := s.Rect

	if point.X < r.Left+s.TopLeft.X && point.Y < r.Top+s.TopLeft.Y {
		return inEllipseQuarter(point.X-(r.Left+s.TopLeft.X), point.Y-(r.Top+s.TopLeft.Y), s.TopLeft)
	}
	if point.X >= r.Right-s.TopRight.X && point.Y < r.Top+s.TopRight.Y {
		return inEllipseQuarter(point.X-(r.Right-s.TopRight.X), point.Y-(r.Top+s.TopRight.Y), s.TopRight)
	}
	if point.X >= r.Right-s.BottomRight.X && point.Y >= r.Bottom-s.BottomRight.Y {
		return inEllipseQuarter(point.X-(r.Right-s.BottomRight.X), point.Y-(r.Bottom-s.BottomRight.Y), s.BottomRight)
	}
	if point.X < r.Left+s.BottomLeft.X && point.Y >= r.Bottom-s.BottomLeft.Y {
		return inEllipseQuarter(point.X-(r.Left+s.BottomLeft.X), point.Y-(r.Bottom-s.BottomLeft.Y), s.BottomLeft)
	}
	return true
}

func minScale(current, sum, limit float64) float64 {
	if sum > limit && sum > 0 {
		ratio := limit / sum
		if ratio < current {
			return ratio
		}
	}
	return current
}

func inEllipseQuarter(dx, dy float64, rad Radius) bool {
	if rad.X <= 0 || rad.Y <= 0 {
		return true
	}
	nx := dx / rad.X
	ny := dy / rad.Y
	return nx*nx+ny*ny <= 1.0
}
