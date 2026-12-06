//go:build !android

package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/platform"
	"github.com/Rivan012/rupa/platform/desktop"
	"github.com/Rivan012/rupa/render"
	"github.com/Rivan012/rupa/render/gles"
)

func main() {
	cfg := platform.DefaultWindowConfig("gofw Todo")
	cfg.VSync = parseBoolEnv("VSYNC", true)

	win, err := desktop.NewWindow(cfg)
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

	app := NewTodoApp()
	app.Root.DebugLayoutBounds = parseBoolEnv("DEBUG_LAYOUT_BOUNDS", false)
	app.Root.OnFocusKeyboard = func(want bool) {
		if want {
			win.ShowKeyboard()
		} else {
			win.HideKeyboard()
		}
	}

	input := platform.NewInput()
	showFPS := parseBoolEnv("FPS_OVERLAY", false)
	lastTick := time.Now()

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

		now := time.Now()
		dt := now.Sub(lastTick).Seconds()
		lastTick = now

		w, h, _ := win.Size()
		app.Root.Layout(float64(w), float64(h))

		renderer.BeginFrame(w, h)
		app.Root.Paint(renderer)

		if showFPS && dt > 0 {
			fpsText := fmt.Sprintf("%.0f FPS", 1.0/dt)
			renderer.DrawText(
				render.TextRun{Text: fpsText, Font: render.DefaultFont(12)},
				geometry.Pt(float64(w)-72, 6),
				app.Root.Theme.TextMuted,
			)
		}

		renderer.EndFrame()
		win.SwapBuffers()
	}
}

func parseBoolEnv(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
