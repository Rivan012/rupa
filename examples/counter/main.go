//go:build !android

package main

import (
	"fmt"
	"os"

	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/platform"
	"github.com/Rivan012/rupa/platform/desktop"
	"github.com/Rivan012/rupa/render/gles"
	"github.com/Rivan012/rupa/widget"
)

func main() {
	win, err := desktop.NewWindow(platform.DefaultWindowConfig("gofw Counter"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "window error: %v\n", err)
		os.Exit(1)
	}
	defer win.Close()

	renderer, err := gles.NewRenderer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "renderer error: %v\n", err)
		os.Exit(1)
	}
	defer renderer.Destroy()

	count := 0
	display := widget.NewTitleLabel("Nilai: 0")
	updateLabel := func() {
		display.Text = fmt.Sprintf("Nilai: %d", count)
	}

	decBtn := widget.NewButton("Kurangi", func() {
		count--
		updateLabel()
	})
	decBtn.Variant = widget.ButtonSecondary

	incBtn := widget.NewButton("Tambah", func() {
		count++
		updateLabel()
	})

	resetBtn := widget.NewButton("Reset", func() {
		count = 0
		updateLabel()
	})
	resetBtn.Variant = widget.ButtonGhost

	controls := widget.NewRow(8,
		widget.Fixed(decBtn),
		widget.Fixed(incBtn),
		widget.Fixed(resetBtn),
	)
	cardBody := widget.NewColumn(16,
		widget.Fixed(display),
		widget.Fixed(controls),
	)
	card := widget.NewCard(geometry.InsetsAll(20), cardBody)
	root := widget.NewRoot(widget.NewCenter(card))

	for !win.ShouldClose() {
		win.PollEvents()
	drain:
		for {
			select {
			case ev := <-win.Events():
				root.DispatchEvent(ev)
			default:
				break drain
			}
		}

		w, h, _ := win.Size()
		root.Layout(float64(w), float64(h))
		renderer.BeginFrame(w, h)
		root.Paint(renderer)
		renderer.EndFrame()
		win.SwapBuffers()
	}
}
