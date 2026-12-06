package widget

import (
	"math"

	"github.com/USERNAME/gofw/core/event"
	"github.com/USERNAME/gofw/core/geometry"
	"github.com/USERNAME/gofw/core/layout"
	"github.com/USERNAME/gofw/render"
)

type ImageFit uint8

const (
	ImageContain ImageFit = iota
	ImageCover
	ImageFill
)

type Image struct {
	layout.BaseBox
	Source        render.ImageID
	NaturalWidth  float64
	NaturalHeight float64
	Fit           ImageFit
	Radius        float64
}

func NewImage(src render.ImageID, naturalWidth, naturalHeight float64) *Image {
	return &Image{
		Source:        src,
		NaturalWidth:  naturalWidth,
		NaturalHeight: naturalHeight,
		Fit:           ImageContain,
	}
}

func (im *Image) Layout(constraints layout.BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	nw := im.NaturalWidth
	nh := im.NaturalHeight
	if nw <= 0 {
		nw = 64
	}
	if nh <= 0 {
		nh = 64
	}
	return im.SetLayoutResult(norm, norm.ConstrainWithAspectRatio(geometry.Sz(nw, nh)))
}

func (im *Image) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	selfOrigin := origin.Add(im.Offset())
	bounds := geometry.RectFromOriginSize(selfOrigin, im.Size())
	if bounds.IsEmpty() {
		return
	}

	if im.Source == render.InvalidImage {
		r.FillRoundRect(bounds, im.Radius, theme.SurfaceAlt)
		r.StrokeRoundRect(bounds, im.Radius, 1, theme.Border)
		return
	}

	dst := im.computeDestRect(bounds)
	clipped := im.Fit == ImageCover
	if clipped {
		r.PushClip(bounds)
	}
	r.DrawImage(im.Source, dst)
	if clipped {
		r.PopClip()
	}
}

func (im *Image) computeDestRect(bounds geometry.Rect) geometry.Rect {
	if im.Fit == ImageFill || im.NaturalWidth <= 0 || im.NaturalHeight <= 0 {
		return bounds
	}
	sx := bounds.Width() / im.NaturalWidth
	sy := bounds.Height() / im.NaturalHeight
	var scale float64
	if im.Fit == ImageCover {
		scale = math.Max(sx, sy)
	} else {
		scale = math.Min(sx, sy)
	}
	dw := im.NaturalWidth * scale
	dh := im.NaturalHeight * scale
	dx := bounds.Left + (bounds.Width()-dw)*0.5
	dy := bounds.Top + (bounds.Height()-dh)*0.5
	return geometry.RectFromLTWH(dx, dy, dw, dh)
}

func (im *Image) Children() []Widget { return nil }

func (im *Image) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }
