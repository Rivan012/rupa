package widget

import (
	"math"
	"strings"

	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/core/layout"
	"github.com/Rivan012/rupa/render"
)

type TextField struct {
	layout.BaseBox
	Value       string
	Placeholder string
	Disabled    bool
	OnChange    func(value string)
	OnSubmit    func(value string)

	cursor   int
	focused  bool
	hovered  bool
	scrollX  float64
}

func NewTextField(placeholder string) *TextField {
	return &TextField{
		Placeholder: placeholder,
	}
}

func (tf *TextField) SetValue(val string) {
	tf.Value = val
	n := len([]rune(val))
	if tf.cursor > n {
		tf.cursor = n
	}
}

func (tf *TextField) Cursor() int {
	return tf.cursor
}

func (tf *TextField) Layout(constraints layout.BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	w := 240.0
	if norm.HasBoundedWidth() {
		w = norm.MaxWidth
	}
	h := math.Max(44, render.DefaultFont(15).LineHeight+20)
	return tf.SetLayoutResult(norm, geometry.Sz(w, h))
}

func (tf *TextField) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	selfOrigin := origin.Add(tf.Offset())
	rect := geometry.RectFromOriginSize(selfOrigin, tf.Size())
	rad := theme.RadiusSmall

	bg := theme.Surface
	if tf.Disabled {
		bg = theme.SurfaceAlt
	}
	r.FillRoundRect(rect, rad, bg)

	borderColor := theme.Border
	borderWidth := 1.0
	if tf.focused && !tf.Disabled {
		borderColor = theme.FocusRing
		borderWidth = 2.0
	} else if tf.hovered && !tf.Disabled {
		borderColor = theme.TextMuted
	}
	r.StrokeRoundRect(rect, rad, borderWidth, borderColor)

	const padX = 12.0
	inner := geometry.RectFromLTRB(rect.Left+padX, rect.Top+4, rect.Right-padX, rect.Bottom-4)
	if inner.IsEmpty() {
		return
	}

	font := render.DefaultFont(theme.FontSizeBody)
	runes := []rune(tf.Value)
	if tf.cursor > len(runes) {
		tf.cursor = len(runes)
	}
	if tf.cursor < 0 {
		tf.cursor = 0
	}

	prefixW := r.MeasureText(render.TextRun{Text: string(runes[:tf.cursor]), Font: font}).Width
	if prefixW-tf.scrollX > inner.Width()-4 {
		tf.scrollX = prefixW - (inner.Width() - 4)
	} else if prefixW-tf.scrollX < 0 {
		tf.scrollX = prefixW
	}
	if tf.scrollX < 0 {
		tf.scrollX = 0
	}

	r.PushClip(inner)
	textY := rect.Top + (rect.Height()-font.LineHeight)*0.5
	if len(runes) == 0 && tf.Placeholder != "" {
		r.DrawText(
			render.TextRun{Text: tf.Placeholder, Font: font},
			geometry.Pt(inner.Left, textY),
			theme.TextMuted,
		)
	} else if len(runes) > 0 {
		fg := theme.TextPrimary
		if tf.Disabled {
			fg = theme.TextMuted
		}
		r.DrawText(
			render.TextRun{Text: tf.Value, Font: font},
			geometry.Pt(inner.Left-tf.scrollX, textY),
			fg,
		)
	}

	if tf.focused && !tf.Disabled {
		caretX := inner.Left + prefixW - tf.scrollX
		caretTop := textY + 1
		caretBot := textY + font.LineHeight - 1
		r.DrawLine(geometry.Pt(caretX, caretTop), geometry.Pt(caretX, caretBot), 1.5, theme.Primary)
	}
	r.PopClip()
}

func (tf *TextField) Children() []Widget { return nil }

func (tf *TextField) CanFocus() bool { return !tf.Disabled }

func (tf *TextField) IsFocused() bool { return tf.focused }

func (tf *TextField) SetFocused(focused bool) {
	tf.focused = focused
	if focused {
		runes := []rune(tf.Value)
		if tf.cursor > len(runes) {
			tf.cursor = len(runes)
		}
	}
}

func (tf *TextField) SetHovered(hovered bool) { tf.hovered = hovered }

func (tf *TextField) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool {
	if tf.Disabled {
		return false
	}
	if ev.EventType() != event.PointerDown {
		return false
	}
	const padX = 12.0
	targetX := local.X - padX + tf.scrollX
	font := render.DefaultFont(15)
	runes := []rune(tf.Value)

	best := len(runes)
	for i := 0; i <= len(runes); i++ {
		w := render.EstimateTextSize(render.TextRun{Text: string(runes[:i]), Font: font}).Width
		if w >= targetX {
			if i > 0 {
				prevW := render.EstimateTextSize(render.TextRun{Text: string(runes[:i-1]), Font: font}).Width
				if targetX-prevW < w-targetX {
					best = i - 1
					break
				}
			}
			best = i
			break
		}
	}
	tf.cursor = best
	return true
}

func (tf *TextField) HandleKey(ev *event.KeyEvent) bool {
	if tf.Disabled || (ev.EventType() != event.KeyDown && ev.EventType() != event.KeyRepeat) {
		return false
	}
	runes := []rune(tf.Value)
	if tf.cursor > len(runes) {
		tf.cursor = len(runes)
	}

	switch ev.Code {
	case event.KeyArrowLeft:
		if tf.cursor > 0 {
			tf.cursor--
		}
		return true
	case event.KeyArrowRight:
		if tf.cursor < len(runes) {
			tf.cursor++
		}
		return true
	case event.KeyHome:
		tf.cursor = 0
		return true
	case event.KeyEnd:
		tf.cursor = len(runes)
		return true
	case event.KeyBackspace:
		if tf.cursor > 0 {
			updated := append(runes[:tf.cursor-1], runes[tf.cursor:]...)
			tf.cursor--
			tf.applyValue(string(updated))
		}
		return true
	case event.KeyDelete:
		if tf.cursor < len(runes) {
			updated := append(runes[:tf.cursor], runes[tf.cursor+1:]...)
			tf.applyValue(string(updated))
		}
		return true
	case event.KeyEnter:
		if tf.OnSubmit != nil {
			tf.OnSubmit(tf.Value)
		}
		return true
	case event.KeyEscape:
		tf.focused = false
		return true
	}
	return false
}

func (tf *TextField) HandleText(ev *event.TextInputEvent) bool {
	if tf.Disabled || ev == nil || ev.Text == "" {
		return false
	}
	clean := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r < 32 {
			return -1
		}
		return r
	}, ev.Text)
	if clean == "" {
		return false
	}

	runes := []rune(tf.Value)
	if tf.cursor > len(runes) {
		tf.cursor = len(runes)
	}
	ins := []rune(clean)
	updated := make([]rune, 0, len(runes)+len(ins))
	updated = append(updated, runes[:tf.cursor]...)
	updated = append(updated, ins...)
	updated = append(updated, runes[tf.cursor:]...)
	tf.cursor += len(ins)
	tf.applyValue(string(updated))
	return true
}

func (tf *TextField) applyValue(next string) {
	if tf.Value == next {
		return
	}
	tf.Value = next
	if tf.OnChange != nil {
		tf.OnChange(next)
	}
}
