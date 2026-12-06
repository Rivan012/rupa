//go:build !android

package main

import (
	"fmt"
	"os"

	"github.com/Rivan012/rupa/platform"
	"github.com/Rivan012/rupa/platform/desktop"
	"github.com/Rivan012/rupa/render/gles"
)

func main() {
	win, err := desktop.NewWindow(platform.DefaultWindowConfig("Rupa Home"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "gagal menginisialisasi window: %v\n", err)
		os.Exit(1)
	}
	defer win.Close()

	renderer, err := gles.NewRenderer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gagal menginisialisasi renderer GLES: %v\n", err)
		os.Exit(1)
	}
	defer renderer.Destroy()

	app := NewHomeApp()
	input := platform.NewInput()

	for !win.ShouldClose() {
		input.BeginFrame()
		win.PollEvents()

	drain:
		for {
			select {
			case ev := <-win.Events():
				input.HandleEvent(ev)
				app.Root.DispatchEvent(ev)
			default:
				break drain
			}
		}

		width, height, _ := win.Size()
		app.Root.Layout(float64(width), float64(height))
		renderer.BeginFrame(width, height)
		app.Root.Paint(renderer)
		renderer.EndFrame()
		win.SwapBuffers()
	}
}
