package gles

import (
	"errors"
	"math"

	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/render"
)

type scaledViewportDriver interface {
	ViewportScaled(physW, physH, logicalW, logicalH int)
}

type Renderer struct {
	driver     Driver
	batcher    *render.BatchBuilder
	clipStack  []geometry.Rect
	width      int
	height     int
	physWidth  int
	physHeight int
	fontTex    render.ImageID
	lastStats  FrameStats
}

func NewRenderer() (*Renderer, error) {
	return NewRendererWithDriver(newDefaultDriver())
}

func NewRendererWithDriver(drv Driver) (*Renderer, error) {
	if drv == nil {
		return nil, errors.New("gles: nil driver")
	}
	if err := drv.Init(); err != nil {
		return nil, err
	}
	atlas := buildFallbackFontAtlas()
	fontID, err := drv.CreateTexture(atlasWidth, atlasHeight, atlas)
	if err != nil {
		drv.Destroy()
		return nil, err
	}
	return &Renderer{
		driver:  drv,
		batcher: render.NewBatchBuilder(2048, 4096),
		fontTex: fontID,
	}, nil
}

func (r *Renderer) Destroy() {
	if r.fontTex != render.InvalidImage {
		r.driver.DeleteTexture(r.fontTex)
		r.fontTex = render.InvalidImage
	}
	r.driver.Destroy()
}

func (r *Renderer) LastFrameStats() FrameStats {
	return r.lastStats
}

func (r *Renderer) BeginFrame(w, h int) {
	r.BeginFrameScaled(w, h, w, h)
}

func (r *Renderer) BeginFrameScaled(logicalW, logicalH, physW, physH int) {
	if physW <= 0 || physH <= 0 {
		physW = logicalW
		physH = logicalH
	}
	r.width = logicalW
	r.height = logicalH
	r.physWidth = physW
	r.physHeight = physH
	r.batcher.Reset()
	r.clipStack = r.clipStack[:0]
	if physW == logicalW && physH == logicalH {
		r.driver.Viewport(logicalW, logicalH)
		return
	}
	if sv, ok := r.driver.(scaledViewportDriver); ok {
		sv.ViewportScaled(physW, physH, logicalW, logicalH)
		return
	}
	r.driver.Viewport(logicalW, logicalH)
}

func (r *Renderer) Clear(c color.Color) {
	r.flush()
	pm := c.Premultiply()
	r.driver.Clear(float32(pm.R), float32(pm.G), float32(pm.B), float32(pm.A))
}

func (r *Renderer) FillRect(rect geometry.Rect, c color.Color) {
	clip, hasClip := r.activeClip()
	r.batcher.AddSolidQuad(rect, c, clip, hasClip)
}

func (r *Renderer) StrokeRect(rect geometry.Rect, strokeWidth float64, c color.Color) {
	clip, hasClip := r.activeClip()
	r.batcher.AddStrokeRect(rect, strokeWidth, c, clip, hasClip)
}

func (r *Renderer) FillRoundRect(rect geometry.Rect, radius float64, c color.Color) {
	clip, hasClip := r.activeClip()
	r.batcher.AddRoundRect(rect, radius, 6, c, clip, hasClip)
}

func (r *Renderer) StrokeRoundRect(rect geometry.Rect, radius, strokeWidth float64, c color.Color) {
	if rect.IsEmpty() || strokeWidth <= 0 || c.IsTransparent() {
		return
	}
	if radius <= 0.25 {
		r.StrokeRect(rect, strokeWidth, c)
		return
	}
	// Approximate rounded border using perimeter segments around corner arcs.
	r.strokeRoundPerimeter(rect, radius, strokeWidth, c)
}

func (r *Renderer) DrawLine(from, to geometry.Point, strokeWidth float64, c color.Color) {
	clip, hasClip := r.activeClip()
	r.batcher.AddLine(from, to, strokeWidth, c, clip, hasClip)
}

func (r *Renderer) DrawImage(img render.ImageID, dst geometry.Rect) {
	if img == render.InvalidImage || dst.IsEmpty() {
		return
	}
	clip, hasClip := r.activeClip()
	uv := geometry.RectFromLTRB(0, 0, 1, 1)
	r.batcher.AddTexturedQuad(dst, uv, color.White, img, clip, hasClip)
}

func (r *Renderer) DrawText(run render.TextRun, at geometry.Point, c color.Color) {
	if run.Text == "" || c.IsTransparent() || r.fontTex == render.InvalidImage {
		return
	}
	fontSize := run.Font.Size
	if fontSize <= 0 {
		fontSize = 14
	}
	lineHeight := run.Font.LineHeight
	if lineHeight <= 0 {
		lineHeight = fontSize * 1.35
	}
	advance := fontSize * 0.6
	if run.Font.Bold {
		advance *= 1.06
	}
	cellW := fontSize * 0.75
	cellH := fontSize

	clip, hasClip := r.activeClip()
	cursorX := at.X
	cursorY := at.Y + (lineHeight-cellH)*0.5

	for _, ch := range run.Text {
		if ch == '\n' {
			cursorX = at.X
			cursorY += lineHeight
			continue
		}
		if ch == ' ' {
			cursorX += advance
			continue
		}
		dst := geometry.RectFromLTWH(cursorX, cursorY, cellW, cellH)
		uv := glyphUV(ch)
		r.batcher.AddTexturedQuad(dst, uv, c, r.fontTex, clip, hasClip)
		cursorX += advance
	}
}

func (r *Renderer) MeasureText(run render.TextRun) geometry.Size {
	return render.EstimateTextSize(run)
}

func (r *Renderer) PushClip(rect geometry.Rect) {
	if n := len(r.clipStack); n > 0 {
		rect = r.clipStack[n-1].Intersect(rect)
	}
	r.clipStack = append(r.clipStack, rect)
}

func (r *Renderer) PopClip() {
	if n := len(r.clipStack); n > 0 {
		r.clipStack = r.clipStack[:n-1]
	}
}

func (r *Renderer) EndFrame() {
	r.lastStats = FrameStats{
		DrawCalls: len(r.batcher.Batches),
		Vertices:  len(r.batcher.Vertices),
		Indices:   len(r.batcher.Indices),
	}
	r.flush()
	r.driver.DisableScissor()
	r.clipStack = r.clipStack[:0]
}

func (r *Renderer) UploadImage(width, height int, rgba []byte) (render.ImageID, error) {
	if width <= 0 || height <= 0 || len(rgba) < width*height*4 {
		return render.InvalidImage, errors.New("gles: invalid RGBA buffer size")
	}
	return r.driver.CreateTexture(width, height, rgba)
}

func (r *Renderer) DeleteImage(id render.ImageID) {
	if id == render.InvalidImage || id == r.fontTex {
		return
	}
	r.driver.DeleteTexture(id)
}

func (r *Renderer) activeClip() (geometry.Rect, bool) {
	if n := len(r.clipStack); n > 0 {
		return r.clipStack[n-1], true
	}
	return geometry.ZeroRect, false
}

func (r *Renderer) flush() {
	if len(r.batcher.Batches) == 0 {
		return
	}
	r.driver.UploadGeometry(r.batcher.Vertices, r.batcher.Indices)
	for _, batch := range r.batcher.Batches {
		if batch.HasClip {
			sx, sy, sw, sh := r.toGLScissor(batch.Clip)
			if sw <= 0 || sh <= 0 {
				continue
			}
			r.driver.EnableScissor(sx, sy, sw, sh)
		} else {
			r.driver.DisableScissor()
		}
		r.driver.DrawIndexed(batch.Texture, batch.IndexOffset, batch.IndexCount)
	}
	r.batcher.Reset()
}

// toGLScissor converts top-left UI coordinates into bottom-left physical OpenGL scissor coordinates.
func (r *Renderer) toGLScissor(clip geometry.Rect) (x, y, w, h int) {
	viewport := geometry.RectFromLTWH(0, 0, float64(r.width), float64(r.height))
	clamped := clip.Intersect(viewport)
	if clamped.IsEmpty() {
		return 0, 0, 0, 0
	}
	physW := r.physWidth
	physH := r.physHeight
	if physW <= 0 || physH <= 0 {
		physW = r.width
		physH = r.height
	}
	scaleX := 1.0
	scaleY := 1.0
	if physW > 0 && physH > 0 && r.width > 0 && r.height > 0 {
		scaleX = float64(physW) / float64(r.width)
		scaleY = float64(physH) / float64(r.height)
	}
	left := int(math.Floor(clamped.Left * scaleX))
	top := int(math.Floor(clamped.Top * scaleY))
	right := int(math.Ceil(clamped.Right * scaleX))
	bottom := int(math.Ceil(clamped.Bottom * scaleY))
	return left, physH - bottom, right - left, bottom - top
}

func (r *Renderer) strokeRoundPerimeter(rect geometry.Rect, radius, strokeWidth float64, c color.Color) {
	maxRad := math.Min(rect.Width(), rect.Height()) * 0.5
	rad := math.Max(0, math.Min(radius, maxRad))
	const arcSteps = 5

	var pts []geometry.Point
	appendArc := func(cx, cy, start, end float64) {
		step := (end - start) / arcSteps
		for i := 0; i <= arcSteps; i++ {
			sn, cs := math.Sincos(start + step*float64(i))
			pts = append(pts, geometry.Pt(cx+cs*rad, cy+sn*rad))
		}
	}

	appendArc(rect.Right-rad, rect.Bottom-rad, 0, math.Pi*0.5)
	appendArc(rect.Left+rad, rect.Bottom-rad, math.Pi*0.5, math.Pi)
	appendArc(rect.Left+rad, rect.Top+rad, math.Pi, math.Pi*1.5)
	appendArc(rect.Right-rad, rect.Top+rad, math.Pi*1.5, math.Pi*2.0)

	clip, hasClip := r.activeClip()
	for i := 0; i < len(pts); i++ {
		next := pts[(i+1)%len(pts)]
		r.batcher.AddLine(pts[i], next, strokeWidth, c, clip, hasClip)
	}
}
