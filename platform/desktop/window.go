package desktop

import (
	"os"
	"os/signal"
	"strconv"
	"sync"
	"time"

	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/platform"
)

// Window provides a desktop host loop and event queue without external C dependencies by default.
type Window struct {
	mu          sync.RWMutex
	cfg         platform.WindowConfig
	events      chan event.Event
	sigCh       chan os.Signal
	width       int
	height      int
	dpi         float32
	frames      int
	maxFrames   int
	frameDur    time.Duration
	lastSwap    time.Time
	shouldClose bool
	keyboardOn  bool
}

func NewWindow(cfg platform.WindowConfig) (*Window, error) {
	if cfg.Width <= 0 {
		cfg.Width = 412
	}
	if cfg.Height <= 0 {
		cfg.Height = 892
	}
	fps := cfg.TargetFPS
	if fps <= 0 {
		fps = 60
	}
	maxFrames := cfg.MaxFrames
	if maxFrames <= 0 {
		if raw := os.Getenv("GOFW_MAX_FRAMES"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				maxFrames = parsed
			}
		}
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	w := &Window{
		cfg:       cfg,
		events:    make(chan event.Event, 256),
		sigCh:     sigCh,
		width:     cfg.Width,
		height:    cfg.Height,
		dpi:       1.0,
		maxFrames: maxFrames,
		frameDur:  time.Second / time.Duration(fps),
		lastSwap:  time.Now(),
	}
	w.PushEvent(event.NewLifecycleEvent(event.LifecycleResumed, time.Now().UnixNano()))
	w.PushEvent(event.NewViewportResizeEvent(geometry.Sz(float64(w.width), float64(w.height)), 1.0, time.Now().UnixNano()))
	return w, nil
}

func (w *Window) Events() <-chan event.Event {
	return w.events
}

func (w *Window) Size() (width, height int, dpi float32) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.width, w.height, w.dpi
}

func (w *Window) SetSize(width, height int, dpi float32) {
	if dpi <= 0 {
		dpi = 1.0
	}
	w.mu.Lock()
	w.width = width
	w.height = height
	w.dpi = dpi
	w.mu.Unlock()
	w.PushEvent(event.NewViewportResizeEvent(geometry.Sz(float64(width), float64(height)), float64(dpi), time.Now().UnixNano()))
}

func (w *Window) PushEvent(ev event.Event) {
	if ev == nil {
		return
	}
	select {
	case w.events <- ev:
	default:
	}
}

func (w *Window) PollEvents() {
	select {
	case <-w.sigCh:
		w.RequestClose()
	default:
	}
}

func (w *Window) SwapBuffers() {
	if w.cfg.VSync && w.frameDur > 0 {
		elapsed := time.Since(w.lastSwap)
		if sleep := w.frameDur - elapsed; sleep > 0 {
			time.Sleep(sleep)
		}
	}
	w.lastSwap = time.Now()

	w.mu.Lock()
	w.frames++
	if w.maxFrames > 0 && w.frames >= w.maxFrames {
		w.shouldClose = true
	}
	w.mu.Unlock()
}

func (w *Window) FrameCount() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.frames
}

func (w *Window) ShouldClose() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.shouldClose
}

func (w *Window) RequestClose() {
	w.mu.Lock()
	w.shouldClose = true
	w.mu.Unlock()
}

func (w *Window) Close() error {
	signal.Stop(w.sigCh)
	w.RequestClose()
	return nil
}

func (w *Window) ShowKeyboard() {
	w.mu.Lock()
	w.keyboardOn = true
	w.mu.Unlock()
}

func (w *Window) HideKeyboard() {
	w.mu.Lock()
	w.keyboardOn = false
	w.mu.Unlock()
}

func (w *Window) IsKeyboardVisible() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.keyboardOn
}
