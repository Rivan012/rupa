package widget

import (
	"unicode/utf8"

	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/core/layout"
	"github.com/Rivan012/rupa/render"
)

type Label struct {
	layout.BaseBox
	Text       string
	FontSize   float64
	Bold       bool
	Muted      bool
	Color      *color.Color
	SingleLine bool

	displayText string
}

func NewLabel(text string) *Label {
	return &Label{Text: text}
}

func NewTitleLabel(text string) *Label {
	return &Label{Text: text, FontSize: 20, Bold: true}
}

func (l *Label) fontStyle() render.FontStyle {
	sz := l.FontSize
	if sz <= 0 {
		sz = 15
	}
	st := render.DefaultFont(sz)
	st.Bold = l.Bold
	return st
}

func (l *Label) Layout(constraints layout.BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	st := l.fontStyle()
	l.displayText = l.Text

	measured := render.EstimateTextSize(render.TextRun{Text: l.Text, Font: st})
	if l.SingleLine && norm.HasBoundedWidth() && measured.Width > norm.MaxWidth {
		l.displayText = truncateWithEllipsis(l.Text, st, norm.MaxWidth)
		measured = render.EstimateTextSize(render.TextRun{Text: l.displayText, Font: st})
	}
	return l.SetLayoutResult(norm, measured)
}

func (l *Label) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	if l.displayText == "" {
		return
	}
	fg := theme.TextPrimary
	if l.Muted {
		fg = theme.TextMuted
	}
	if l.Color != nil {
		fg = *l.Color
	}
	selfOrigin := origin.Add(l.Offset())
	r.DrawText(render.TextRun{Text: l.displayText, Font: l.fontStyle()}, selfOrigin, fg)
}

func (l *Label) Children() []Widget { return nil }

func (l *Label) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }

func truncateWithEllipsis(text string, font render.FontStyle, maxWidth float64) string {
	const ellipsis = "..."
	ellW := render.EstimateTextSize(render.TextRun{Text: ellipsis, Font: font}).Width
	if maxWidth <= ellW {
		return ellipsis
	}

	runes := []rune(text)
	lo, hi := 0, utf8.RuneCountInString(text)
	best := 0
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := string(runes[:mid]) + ellipsis
		w := render.EstimateTextSize(render.TextRun{Text: candidate, Font: font}).Width
		if w <= maxWidth {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:best]) + ellipsis
}
