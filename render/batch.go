package render

import (
	"math"

	"github.com/USERNAME/gofw/core/color"
	"github.com/USERNAME/gofw/core/geometry"
)

// Vertex2D packs position, UV, premultiplied color, and shader mode (0 = solid, 1 = textured).
type Vertex2D struct {
	X, Y       float32
	U, V       float32
	R, G, B, A float32
	Mode       float32
}

type DrawBatch struct {
	Texture     ImageID
	Clip        geometry.Rect
	HasClip     bool
	IndexOffset int
	IndexCount  int
}

type BatchBuilder struct {
	Vertices []Vertex2D
	Indices  []uint32
	Batches  []DrawBatch
}

func NewBatchBuilder(vertexCap, indexCap int) *BatchBuilder {
	return &BatchBuilder{
		Vertices: make([]Vertex2D, 0, vertexCap),
		Indices:  make([]uint32, 0, indexCap),
		Batches:  make([]DrawBatch, 0, 32),
	}
}

func (b *BatchBuilder) Reset() {
	b.Vertices = b.Vertices[:0]
	b.Indices = b.Indices[:0]
	b.Batches = b.Batches[:0]
}

func (b *BatchBuilder) AddSolidQuad(r geometry.Rect, c color.Color, clip geometry.Rect, hasClip bool) {
	if r.IsEmpty() || c.IsTransparent() {
		return
	}
	b.addQuadInternal(r, geometry.ZeroRect, c, InvalidImage, 0, clip, hasClip)
}

func (b *BatchBuilder) AddTexturedQuad(r, uv geometry.Rect, tint color.Color, tex ImageID, clip geometry.Rect, hasClip bool) {
	if r.IsEmpty() || tex == InvalidImage || tint.IsTransparent() {
		return
	}
	b.addQuadInternal(r, uv, tint, tex, 1, clip, hasClip)
}

func (b *BatchBuilder) addQuadInternal(r, uv geometry.Rect, c color.Color, tex ImageID, mode float32, clip geometry.Rect, hasClip bool) {
	pm := c.Premultiply()
	cr, cg, cb, ca := float32(pm.R), float32(pm.G), float32(pm.B), float32(pm.A)

	x0, y0 := float32(r.Left), float32(r.Top)
	x1, y1 := float32(r.Right), float32(r.Bottom)
	u0, v0 := float32(uv.Left), float32(uv.Top)
	u1, v1 := float32(uv.Right), float32(uv.Bottom)

	base := uint32(len(b.Vertices))
	b.Vertices = append(b.Vertices,
		Vertex2D{X: x0, Y: y0, U: u0, V: v0, R: cr, G: cg, B: cb, A: ca, Mode: mode},
		Vertex2D{X: x1, Y: y0, U: u1, V: v0, R: cr, G: cg, B: cb, A: ca, Mode: mode},
		Vertex2D{X: x1, Y: y1, U: u1, V: v1, R: cr, G: cg, B: cb, A: ca, Mode: mode},
		Vertex2D{X: x0, Y: y1, U: u0, V: v1, R: cr, G: cg, B: cb, A: ca, Mode: mode},
	)
	b.appendIndices(tex, clip, hasClip,
		base, base+1, base+2,
		base, base+2, base+3,
	)
}

func (b *BatchBuilder) AddLine(from, to geometry.Point, strokeWidth float64, c color.Color, clip geometry.Rect, hasClip bool) {
	if strokeWidth <= 0 || c.IsTransparent() {
		return
	}
	dir := to.Sub(from)
	length := dir.Distance()
	if length < 1e-6 {
		return
	}
	half := strokeWidth * 0.5
	nx := -dir.Y / length * half
	ny := dir.X / length * half

	pm := c.Premultiply()
	cr, cg, cb, ca := float32(pm.R), float32(pm.G), float32(pm.B), float32(pm.A)

	base := uint32(len(b.Vertices))
	b.Vertices = append(b.Vertices,
		Vertex2D{X: float32(from.X + nx), Y: float32(from.Y + ny), R: cr, G: cg, B: cb, A: ca},
		Vertex2D{X: float32(to.X + nx), Y: float32(to.Y + ny), R: cr, G: cg, B: cb, A: ca},
		Vertex2D{X: float32(to.X - nx), Y: float32(to.Y - ny), R: cr, G: cg, B: cb, A: ca},
		Vertex2D{X: float32(from.X - nx), Y: float32(from.Y - ny), R: cr, G: cg, B: cb, A: ca},
	)
	b.appendIndices(InvalidImage, clip, hasClip,
		base, base+1, base+2,
		base, base+2, base+3,
	)
}

func (b *BatchBuilder) AddStrokeRect(r geometry.Rect, strokeWidth float64, c color.Color, clip geometry.Rect, hasClip bool) {
	if r.IsEmpty() || strokeWidth <= 0 || c.IsTransparent() {
		return
	}
	sw := math.Min(strokeWidth, math.Min(r.Width(), r.Height())*0.5)
	b.AddSolidQuad(geometry.RectFromLTRB(r.Left, r.Top, r.Right, r.Top+sw), c, clip, hasClip)
	b.AddSolidQuad(geometry.RectFromLTRB(r.Left, r.Bottom-sw, r.Right, r.Bottom), c, clip, hasClip)
	b.AddSolidQuad(geometry.RectFromLTRB(r.Left, r.Top+sw, r.Left+sw, r.Bottom-sw), c, clip, hasClip)
	b.AddSolidQuad(geometry.RectFromLTRB(r.Right-sw, r.Top+sw, r.Right, r.Bottom-sw), c, clip, hasClip)
}

func (b *BatchBuilder) AddRoundRect(r geometry.Rect, radius float64, segments int, c color.Color, clip geometry.Rect, hasClip bool) {
	if r.IsEmpty() || c.IsTransparent() {
		return
	}
	maxRad := math.Min(r.Width(), r.Height()) * 0.5
	rad := math.Max(0, math.Min(radius, maxRad))
	if rad <= 0.25 {
		b.AddSolidQuad(r, c, clip, hasClip)
		return
	}
	if segments < 3 {
		segments = 6
	}

	// Center cross uses three non-overlapping quads; four corner fans close the arcs.
	b.AddSolidQuad(geometry.RectFromLTRB(r.Left+rad, r.Top, r.Right-rad, r.Bottom), c, clip, hasClip)
	b.AddSolidQuad(geometry.RectFromLTRB(r.Left, r.Top+rad, r.Left+rad, r.Bottom-rad), c, clip, hasClip)
	b.AddSolidQuad(geometry.RectFromLTRB(r.Right-rad, r.Top+rad, r.Right, r.Bottom-rad), c, clip, hasClip)

	b.addCornerFan(geometry.Pt(r.Right-rad, r.Bottom-rad), rad, 0, math.Pi*0.5, segments, c, clip, hasClip)
	b.addCornerFan(geometry.Pt(r.Left+rad, r.Bottom-rad), rad, math.Pi*0.5, math.Pi, segments, c, clip, hasClip)
	b.addCornerFan(geometry.Pt(r.Left+rad, r.Top+rad), rad, math.Pi, math.Pi*1.5, segments, c, clip, hasClip)
	b.addCornerFan(geometry.Pt(r.Right-rad, r.Top+rad), rad, math.Pi*1.5, math.Pi*2.0, segments, c, clip, hasClip)
}

func (b *BatchBuilder) addCornerFan(center geometry.Point, radius, startAngle, endAngle float64, segments int, c color.Color, clip geometry.Rect, hasClip bool) {
	pm := c.Premultiply()
	cr, cg, cb, ca := float32(pm.R), float32(pm.G), float32(pm.B), float32(pm.A)

	centerIdx := uint32(len(b.Vertices))
	b.Vertices = append(b.Vertices, Vertex2D{
		X: float32(center.X),
		Y: float32(center.Y),
		R: cr, G: cg, B: cb, A: ca,
	})

	step := (endAngle - startAngle) / float64(segments)
	for i := 0; i <= segments; i++ {
		ang := startAngle + step*float64(i)
		sn, cs := math.Sincos(ang)
		b.Vertices = append(b.Vertices, Vertex2D{
			X: float32(center.X + cs*radius),
			Y: float32(center.Y + sn*radius),
			R: cr, G: cg, B: cb, A: ca,
		})
	}

	for i := 0; i < segments; i++ {
		v1 := centerIdx + 1 + uint32(i)
		v2 := v1 + 1
		b.appendIndices(InvalidImage, clip, hasClip, centerIdx, v1, v2)
	}
}

func (b *BatchBuilder) appendIndices(tex ImageID, clip geometry.Rect, hasClip bool, idx ...uint32) {
	offset := len(b.Indices)
	b.Indices = append(b.Indices, idx...)

	if n := len(b.Batches); n > 0 {
		last := &b.Batches[n-1]
		if last.Texture == tex && last.HasClip == hasClip && (!hasClip || last.Clip == clip) {
			last.IndexCount += len(idx)
			return
		}
	}

	b.Batches = append(b.Batches, DrawBatch{
		Texture:     tex,
		Clip:        clip,
		HasClip:     hasClip,
		IndexOffset: offset,
		IndexCount:  len(idx),
	})
}
