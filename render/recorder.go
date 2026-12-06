package render

import (
	"github.com/USERNAME/gofw/core/color"
	"github.com/USERNAME/gofw/core/geometry"
)

type OpKind uint8

const (
	OpClear OpKind = iota
	OpFillRect
	OpStrokeRect
	OpFillRoundRect
	OpStrokeRoundRect
	OpDrawLine
	OpDrawImage
	OpDrawText
)

type DrawOp struct {
	Kind        OpKind
	Rect        geometry.Rect
	From        geometry.Point
	To          geometry.Point
	Radius      float64
	StrokeWidth float64
	Color       color.Color
	Image       ImageID
	Text        TextRun
	Clip        geometry.Rect
	HasClip     bool
}

// Recorder captures draw operations in memory for headless verification and widget tests.
type Recorder struct {
	Width     int
	Height    int
	Ops       []DrawOp
	clipStack []geometry.Rect
}

func NewRecorder() *Recorder {
	return &Recorder{}
}

func (rec *Recorder) BeginFrame(w, h int) {
	rec.Width = w
	rec.Height = h
	rec.Ops = rec.Ops[:0]
	rec.clipStack = rec.clipStack[:0]
}

func (rec *Recorder) Clear(c color.Color) {
	rec.record(DrawOp{Kind: OpClear, Color: c})
}

func (rec *Recorder) FillRect(r geometry.Rect, c color.Color) {
	rec.record(DrawOp{Kind: OpFillRect, Rect: r, Color: c})
}

func (rec *Recorder) StrokeRect(r geometry.Rect, strokeWidth float64, c color.Color) {
	rec.record(DrawOp{Kind: OpStrokeRect, Rect: r, StrokeWidth: strokeWidth, Color: c})
}

func (rec *Recorder) FillRoundRect(r geometry.Rect, radius float64, c color.Color) {
	rec.record(DrawOp{Kind: OpFillRoundRect, Rect: r, Radius: radius, Color: c})
}

func (rec *Recorder) StrokeRoundRect(r geometry.Rect, radius, strokeWidth float64, c color.Color) {
	rec.record(DrawOp{Kind: OpStrokeRoundRect, Rect: r, Radius: radius, StrokeWidth: strokeWidth, Color: c})
}

func (rec *Recorder) DrawLine(from, to geometry.Point, strokeWidth float64, c color.Color) {
	rec.record(DrawOp{Kind: OpDrawLine, From: from, To: to, StrokeWidth: strokeWidth, Color: c})
}

func (rec *Recorder) DrawImage(img ImageID, dst geometry.Rect) {
	rec.record(DrawOp{Kind: OpDrawImage, Image: img, Rect: dst})
}

func (rec *Recorder) DrawText(run TextRun, at geometry.Point, c color.Color) {
	sz := rec.MeasureText(run)
	rec.record(DrawOp{
		Kind:  OpDrawText,
		Rect:  geometry.RectFromOriginSize(at, sz),
		From:  at,
		Color: c,
		Text:  run,
	})
}

func (rec *Recorder) MeasureText(run TextRun) geometry.Size {
	return EstimateTextSize(run)
}

func (rec *Recorder) PushClip(r geometry.Rect) {
	if n := len(rec.clipStack); n > 0 {
		r = rec.clipStack[n-1].Intersect(r)
	}
	rec.clipStack = append(rec.clipStack, r)
}

func (rec *Recorder) PopClip() {
	if n := len(rec.clipStack); n > 0 {
		rec.clipStack = rec.clipStack[:n-1]
	}
}

func (rec *Recorder) EndFrame() {
	rec.clipStack = rec.clipStack[:0]
}

func (rec *Recorder) record(op DrawOp) {
	if n := len(rec.clipStack); n > 0 {
		op.Clip = rec.clipStack[n-1]
		op.HasClip = true
	}
	rec.Ops = append(rec.Ops, op)
}
