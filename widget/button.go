package widget

import (
	"math"

	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/core/layout"
	"github.com/Rivan012/rupa/render"
)

type ButtonVariant uint8

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonDanger
	ButtonGhost
)

type Button struct {
	layout.BaseBox
	Text     string
	Variant  ButtonVariant
	Disabled bool
	OnTap    func()

	hovered bool
	pressed bool
	focused bool
}

func NewButton(text string, onTap func()) *Button {
	return &Button{
		Text:    text,
		Variant: ButtonPrimary,
		OnTap:   onTap,
	}
}

func (b *Button) Layout(constraints layout.BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	font := render.DefaultFont(15)
	font.Bold = true
	textSize := render.EstimateTextSize(render.TextRun{Text: b.Text, Font: font})

	// Enforce 44px minimum height for comfortable mobile touch ergonomics.
	desiredW := math.Max(64, textSize.Width+28)
	desiredH := math.Max(44, textSize.Height+16)
	return b.SetLayoutResult(norm, geometry.Sz(desiredW, desiredH))
}

func (b *Button) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	selfOrigin := origin.Add(b.Offset())
	rect := geometry.RectFromOriginSize(selfOrigin, b.Size())
	rad := theme.RadiusSmall

	bg, fg, border, hasBorder := b.resolveColors(theme)
	if !bg.IsTransparent() {
		r.FillRoundRect(rect, rad, bg)
	}
	if hasBorder {
		r.StrokeRoundRect(rect, rad, 1, border)
	}
	if b.focused && !b.Disabled {
		r.StrokeRoundRect(rect.Inflate(2), rad+2, 2, theme.FocusRing)
	}

	font := render.DefaultFont(theme.FontSizeBody)
	font.Bold = true
	run := render.TextRun{Text: b.Text, Font: font}
	ts := r.MeasureText(run)
	tx := rect.Left + (rect.Width()-ts.Width)*0.5
	ty := rect.Top + (rect.Height()-ts.Height)*0.5
	r.DrawText(run, geometry.Pt(tx, ty), fg)
}

func (b *Button) resolveColors(theme Theme) (bg, fg, border color.Color, hasBorder bool) {
	if b.Disabled {
		return theme.SurfaceAlt, theme.TextMuted, theme.Border, true
	}

	switch b.Variant {
	case ButtonSecondary:
		bg = theme.Surface
		if b.pressed {
			bg = theme.SurfaceAlt
		} else if b.hovered {
			bg = color.Lerp(theme.Surface, theme.SurfaceAlt, 0.5)
		}
		return bg, theme.TextPrimary, theme.Border, true
	case ButtonDanger:
		bg = theme.Danger
		if b.pressed {
			bg = theme.Danger.Darken(0.1)
		} else if b.hovered {
			bg = theme.DangerHover
		}
		return bg, theme.OnDanger, color.Transparent, false
	case ButtonGhost:
		bg = color.Transparent
		if b.pressed || b.hovered {
			bg = theme.SurfaceAlt
		}
		return bg, theme.TextPrimary, color.Transparent, false
	default:
		bg = theme.Primary
		if b.pressed {
			bg = theme.PrimaryActive
		} else if b.hovered {
			bg = theme.PrimaryHover
		}
		return bg, theme.OnPrimary, color.Transparent, false
	}
}

func (b *Button) Children() []Widget { return nil }

func (b *Button) CanFocus() bool { return !b.Disabled }

func (b *Button) IsFocused() bool { return b.focused }

func (b *Button) SetFocused(focused bool) { b.focused = focused }

func (b *Button) SetHovered(hovered bool) { b.hovered = hovered }

func (b *Button) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool {
	if b.Disabled {
		return false
	}
	inside := b.Size().Contains(local)

	switch ev.EventType() {
	case event.PointerDown:
		if inside {
			b.pressed = true
			return true
		}
	case event.PointerMove:
		if b.pressed {
			return true
		}
	case event.PointerUp:
		wasPressed := b.pressed
		b.pressed = false
		if wasPressed && inside && b.OnTap != nil {
			b.OnTap()
			return true
		}
		return wasPressed
	case event.PointerCancel:
		b.pressed = false
		return true
	}
	return false
}

func (b *Button) HandleKey(ev *event.KeyEvent) bool {
	if b.Disabled || ev.EventType() != event.KeyDown {
		return false
	}
	if ev.Code == event.KeyEnter || ev.Code == event.KeySpace {
		if b.OnTap != nil {
			b.OnTap()
		}
		return true
	}
	return false
}

func (b *Button) HandleText(ev *event.TextInputEvent) bool { return false }
