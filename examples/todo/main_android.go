//go:build android

package main

import (
	"github.com/Rivan012/rupa/platform"
	"github.com/Rivan012/rupa/platform/android"
	"github.com/Rivan012/rupa/render/gles"
)

func init() {
	android.RegisterApp(runTodoAndroid)
}

func main() {}

func runTodoAndroid(win *android.Window) {
	app := NewTodoApp()
	app.Root.OnFocusKeyboard = func(want bool) {
		if want {
			win.ShowKeyboard()
		} else {
			win.HideKeyboard()
		}
	}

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
				app.Root.DispatchEvent(ev)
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
		app.Root.Layout(float64(logicalW), float64(logicalH))

		renderer.BeginFrameScaled(logicalW, logicalH, physW, physH)
		app.Root.Paint(renderer)
		renderer.EndFrame()
		win.SwapBuffers()
	}
}
