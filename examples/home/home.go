package main

import (
	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/core/layout"
	"github.com/Rivan012/rupa/widget"
)

type HomeApp struct {
	Root *widget.Root
}

type componentInfo struct {
	name        string
	description string
}

var components = []componentInfo{
	{name: "Button", description: "Aksi klik dan keyboard."},
	{name: "Label", description: "Teks pada antarmuka."},
	{name: "TextField", description: "Masukan teks pengguna."},
	{name: "List", description: "Daftar item tervirtualisasi."},
	{name: "Image", description: "Widget untuk menampilkan gambar."},
}

func NewHomeApp() *HomeApp {
	app := &HomeApp{Root: widget.NewRoot(nil)}
	app.Root.Theme = warmTheme()
	app.showHome()
	return app
}

func (a *HomeApp) showHome() {
	a.Root.SetFocus(nil)

	title := widget.NewTitleLabel("Rupa")
	title.FontSize = 28

	subtitle := widget.NewLabel("UI toolkit berbasis Go")
	subtitle.Muted = true
	subtitle.SingleLine = true

	intro := widget.NewLabel("Bangun antarmuka Go")
	intro.FontSize = 24
	intro.Bold = true
	intro.SingleLine = true

	description := widget.NewLabel("Susun layar dengan widget dan layout.")
	description.SingleLine = true

	openComponents := widget.NewButton("Jelajahi komponen", a.showComponents)
	openComponents.Variant = widget.ButtonPrimary

	heroContent := widget.NewColumn(12,
		widget.Fixed(intro),
		widget.Fixed(description),
		widget.Fixed(openComponents),
	)
	heroContent.CrossAxisAlignment = layout.CrossAxisStretch

	hero := widget.NewCard(geometry.InsetsAll(20), heroContent)
	hero.Radius = 14
	surface := color.MustHex("#FFFCF6")
	hero.Background = &surface

	footer := widget.NewLabel("Contoh aplikasi untuk framework Rupa")
	footer.Muted = true
	footer.SingleLine = true

	content := widget.NewColumn(20,
		widget.Fixed(title),
		widget.Fixed(subtitle),
		widget.Fixed(hero),
		widget.Fixed(footer),
	)
	content.CrossAxisAlignment = layout.CrossAxisStretch
	a.Root.Child = widget.NewPadding(geometry.InsetsAll(20), content)
}

func (a *HomeApp) showComponents() {
	a.Root.SetFocus(nil)

	title := widget.NewTitleLabel("Komponen")
	title.SingleLine = true
	back := widget.NewButton("Kembali", a.showHome)
	back.Variant = widget.ButtonSecondary
	header := widget.NewRow(12, widget.Expand(title, 1), widget.Fixed(back))

	list := widget.NewList(len(components), 76, func(index int) widget.Widget {
		item := components[index]
		name := widget.NewLabel(item.name)
		name.Bold = true
		name.SingleLine = true
		description := widget.NewLabel(item.description)
		description.Muted = true
		description.SingleLine = true

		content := widget.NewColumn(4,
			widget.Fixed(name),
			widget.Fixed(description),
		)
		content.CrossAxisAlignment = layout.CrossAxisStretch
		return widget.NewCard(geometry.InsetsAll(12), content)
	})
	list.Spacing = 8

	content := widget.NewColumn(12,
		widget.Fixed(header),
		widget.Expand(list, 1),
	)
	content.CrossAxisAlignment = layout.CrossAxisStretch
	a.Root.Child = widget.NewPadding(geometry.InsetsAll(20), content)
}

func warmTheme() widget.Theme {
	theme := widget.DefaultTheme()
	theme.Background = color.MustHex("#F7F0E7")
	theme.Surface = color.MustHex("#FFFCF6")
	theme.SurfaceAlt = color.MustHex("#EFE3D5")
	theme.Border = color.MustHex("#D9C8B6")
	theme.TextPrimary = color.MustHex("#2D251F")
	theme.TextMuted = color.MustHex("#66594F")
	theme.Primary = color.MustHex("#B94732")
	theme.PrimaryHover = color.MustHex("#9E3828")
	theme.PrimaryActive = color.MustHex("#842D21")
	theme.OnPrimary = color.MustHex("#FFFFFF")
	theme.FocusRing = color.MustHex("#9E3828")
	theme.RadiusSmall = 8
	theme.RadiusMedium = 12
	return theme
}
