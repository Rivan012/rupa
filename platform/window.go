package platform

import "github.com/Rivan012/rupa/core/event"

type Backend string

const (
	BackendDesktop Backend = "desktop"
	BackendAndroid Backend = "android"
)

type WindowConfig struct {
	Title       string
	Width       int
	Height      int
	VSync       bool
	MSAASamples int
	GLESVersion string
	TargetFPS   int
	MaxFrames   int
}

func DefaultWindowConfig(title string) WindowConfig {
	return WindowConfig{
		Title:       title,
		Width:       412,
		Height:      892,
		VSync:       true,
		MSAASamples: 4,
		GLESVersion: "3.0",
		TargetFPS:   60,
	}
}

type Window interface {
	Events() <-chan event.Event
	Size() (w, h int, dpi float32)
	SwapBuffers()
	PollEvents()
	ShouldClose() bool
	RequestClose()
	Close() error
}

type SoftKeyboard interface {
	ShowKeyboard()
	HideKeyboard()
	IsKeyboardVisible() bool
}
