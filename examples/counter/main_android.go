//go:build android

package main

import (
	"fmt"

	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/platform"
	"github.com/Rivan012/rupa/platform/android"
	"github.com/Rivan012/rupa/render/gles"
	"github.com/Rivan012/rupa/widget"
)

func init() {
	android.RegisterApp(runCounterAndroid)
}

func main() {}

func runCounterAndroid(win *android.Window) {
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

	input := platform.NewInput()
	var renderer *gles.Renderer
	var rendererGen uint64
	defer func() {
		if renderer != nil {
			renderer.Destroy()
		}
	}()

	for !win.ShouldClose() {
		input.BeginFrame()
		win.PollEvents()

	drain:
		for {
			select {
			case ev := <-win.Events():
				input.HandleEvent(ev)
				root.DispatchEvent(ev)
			default:
				break drain
			}
		}

		if !win.HasSurface() || !win.IsActive() {
			continue
		}

		gen := win.ContextGen()
		if renderer == nil || rendererGen != gen {
			if renderer != nil {
				renderer.Destroy()
				renderer = nil
			}
			var err error
			renderer, err = gles.NewRenderer()
			if err != nil {
				android.LogError("gles.NewRenderer failed: %v", err)
				continue
			}
			rendererGen = gen
		}

		physW, physH, _ := win.Size()
		logicalW, logicalH := win.LogicalSize()
		root.Layout(float64(logicalW), float64(logicalH))

		renderer.BeginFrameScaled(logicalW, logicalH, physW, physH)
		root.Paint(renderer)
		renderer.EndFrame()
		win.SwapBuffers()
	}
}
