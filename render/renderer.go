package render

import (
	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/geometry"
)

type ImageID uint32

const InvalidImage ImageID = 0

type FontStyle struct {
	Family     string
	Size       float64
	LineHeight float64
	Bold       bool
}

func DefaultFont(size float64) FontStyle {
	if size <= 0 {
		size = 14
	}
	return FontStyle{
		Size:       size,
		LineHeight: size * 1.35,
	}
}

type TextRun struct {
	Text string
	Font FontStyle
}

// Renderer defines the 2D drawing contract implemented by GPU and test backends.
type Renderer interface {
	BeginFrame(w, h int)
	Clear(c color.Color)
	FillRect(r geometry.Rect, c color.Color)
	StrokeRect(r geometry.Rect, strokeWidth float64, c color.Color)
	FillRoundRect(r geometry.Rect, radius float64, c color.Color)
	StrokeRoundRect(r geometry.Rect, radius, strokeWidth float64, c color.Color)
	DrawLine(from, to geometry.Point, strokeWidth float64, c color.Color)
	DrawImage(img ImageID, dst geometry.Rect)
	DrawText(run TextRun, at geometry.Point, c color.Color)
	MeasureText(run TextRun) geometry.Size
	PushClip(r geometry.Rect)
	PopClip()
	EndFrame()
}

type TextureManager interface {
	UploadImage(width, height int, rgba []byte) (ImageID, error)
	DeleteImage(id ImageID)
}

// EstimateTextSize computes deterministic fallback glyph bounds when no shaping engine is loaded.
func EstimateTextSize(run TextRun) geometry.Size {
	fontSize := run.Font.Size
	if fontSize <= 0 {
		fontSize = 14
	}
	lineHeight := run.Font.LineHeight
	if lineHeight <= 0 {
		lineHeight = fontSize * 1.35
	}
	if run.Text == "" {
		return geometry.Sz(0, lineHeight)
	}

	charAdvance := fontSize * 0.6
	if run.Font.Bold {
		charAdvance *= 1.06
	}

	maxCols := 0
	cols := 0
	lines := 1
	for _, ch := range run.Text {
		if ch == '\n' {
			if cols > maxCols {
				maxCols = cols
			}
			cols = 0
			lines++
			continue
		}
		cols++
	}
	if cols > maxCols {
		maxCols = cols
	}
	return geometry.Sz(float64(maxCols)*charAdvance, float64(lines)*lineHeight)
}
