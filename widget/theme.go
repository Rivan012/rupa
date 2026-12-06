package widget

import "github.com/USERNAME/gofw/core/color"

type Theme struct {
	Background     color.Color
	Surface        color.Color
	SurfaceAlt     color.Color
	Border         color.Color
	TextPrimary    color.Color
	TextMuted      color.Color
	Primary        color.Color
	PrimaryHover   color.Color
	PrimaryActive  color.Color
	OnPrimary      color.Color
	Danger         color.Color
	DangerHover    color.Color
	OnDanger       color.Color
	FocusRing      color.Color
	DebugBounds    color.Color
	RadiusSmall    float64
	RadiusMedium   float64
	FontSizeBody   float64
	FontSizeTitle  float64
	MinTouchTarget float64
}

func DefaultTheme() Theme {
	return Theme{
		Background:     color.MustHex("#F6F5F0"),
		Surface:        color.MustHex("#FFFFFF"),
		SurfaceAlt:     color.MustHex("#ECEAE2"),
		Border:         color.MustHex("#C8C5B8"),
		TextPrimary:    color.MustHex("#18181B"),
		TextMuted:      color.MustHex("#52525B"),
		Primary:        color.MustHex("#1D4ED8"),
		PrimaryHover:   color.MustHex("#1E40AF"),
		PrimaryActive:  color.MustHex("#1E3A8A"),
		OnPrimary:      color.MustHex("#FFFFFF"),
		Danger:         color.MustHex("#B91C1C"),
		DangerHover:    color.MustHex("#991B1B"),
		OnDanger:       color.MustHex("#FFFFFF"),
		FocusRing:      color.MustHex("#2563EB"),
		DebugBounds:    color.RGBA(0.85, 0.15, 0.45, 0.7),
		RadiusSmall:    6,
		RadiusMedium:   10,
		FontSizeBody:   15,
		FontSizeTitle:  20,
		MinTouchTarget: 44,
	}
}

func DarkTheme() Theme {
	return Theme{
		Background:     color.MustHex("#111317"),
		Surface:        color.MustHex("#1B1E24"),
		SurfaceAlt:     color.MustHex("#262A33"),
		Border:         color.MustHex("#3B414E"),
		TextPrimary:    color.MustHex("#F4F4F6"),
		TextMuted:      color.MustHex("#A1A1AA"),
		Primary:        color.MustHex("#60A5FA"),
		PrimaryHover:   color.MustHex("#93C5FD"),
		PrimaryActive:  color.MustHex("#3B82F6"),
		OnPrimary:      color.MustHex("#0B1220"),
		Danger:         color.MustHex("#F87171"),
		DangerHover:    color.MustHex("#FCA5A5"),
		OnDanger:       color.MustHex("#1F0909"),
		FocusRing:      color.MustHex("#93C5FD"),
		DebugBounds:    color.RGBA(0.25, 0.90, 0.55, 0.7),
		RadiusSmall:    6,
		RadiusMedium:   10,
		FontSizeBody:   15,
		FontSizeTitle:  20,
		MinTouchTarget: 44,
	}
}
