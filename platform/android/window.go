package android

import (
	"math"
	"sync"

	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/platform"
)

type TouchAction uint8

const (
	TouchDown TouchAction = iota
	TouchMove
	TouchUp
	TouchCancel
)

type Window struct {
	mu          sync.RWMutex
	cfg         platform.WindowConfig
	surface     eglSurface
	events      chan event.Event
	width       int
	height      int
	dpi         float32
	hasSurface  bool
	active      bool
	shouldClose bool
	keyboardOn  bool
	poller      func()
	keyboardFn  func(show bool)
	lastPos     map[int64]geometry.Offset
}

func NewWindow(cfg platform.WindowConfig) *Window {
	if cfg.Width <= 0 {
		cfg.Width = 1080
	}
	if cfg.Height <= 0 {
		cfg.Height = 2400
	}
	return &Window{
		cfg:     cfg,
		surface: newEGLSurface(cfg.MSAASamples, cfg.VSync),
		events:  make(chan event.Event, 256),
		width:   cfg.Width,
		height:  cfg.Height,
		dpi:     2.75,
		lastPos: make(map[int64]geometry.Offset),
	}
}

func (w *Window) Events() <-chan event.Event {
	return w.events
}

func (w *Window) Size() (width, height int, dpi float32) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.width, w.height, w.dpi
}

func (w *Window) LogicalSize() (width, height int) {
	w.mu.RLock()
	pw, ph, dpi := w.width, w.height, w.dpi
	w.mu.RUnlock()
	if dpi <= 0 {
		dpi = 1
	}
	lw := int(math.Round(float64(pw) / float64(dpi)))
	lh := int(math.Round(float64(ph) / float64(dpi)))
	if lw < 1 {
		lw = 1
	}
	if lh < 1 {
		lh = 1
	}
	return lw, lh
}

func (w *Window) HasSurface() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.hasSurface
}

func (w *Window) IsActive() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.active
}

func (w *Window) SetActive(active bool) {
	w.mu.Lock()
	w.active = active
	w.mu.Unlock()
}

func (w *Window) ContextGen() uint64 {
	return w.surface.ContextGen()
}

func (w *Window) SwapBuffers() {
	w.surface.SwapBuffers()
}

func (w *Window) PollEvents() {
	w.mu.RLock()
	poller := w.poller
	w.mu.RUnlock()
	if poller != nil {
		poller()
	}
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
	w.RequestClose()
	w.mu.Lock()
	w.hasSurface = false
	w.mu.Unlock()
	w.surface.Destroy()
	return nil
}

func (w *Window) ShowKeyboard() {
	w.mu.Lock()
	w.keyboardOn = true
	fn := w.keyboardFn
	w.mu.Unlock()
	if fn != nil {
		fn(true)
	}
}

func (w *Window) HideKeyboard() {
	w.mu.Lock()
	w.keyboardOn = false
	fn := w.keyboardFn
	w.mu.Unlock()
	if fn != nil {
		fn(false)
	}
}

func (w *Window) IsKeyboardVisible() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.keyboardOn
}

// OnSurfaceCreated binds an ANativeWindow pointer supplied by GameActivity or JNI.
func (w *Window) OnSurfaceCreated(nativeWindow uintptr, width, height int, dpi float32) error {
	if err := w.surface.Init(nativeWindow); err != nil {
		return err
	}
	w.mu.Lock()
	w.hasSurface = true
	w.mu.Unlock()
	w.OnSurfaceChanged(width, height, dpi)
	return nil
}

func (w *Window) OnSurfaceChanged(width, height int, dpi float32) {
	if dpi <= 0 {
		dpi = 1.0
	}
	w.mu.Lock()
	w.width = width
	w.height = height
	w.dpi = dpi
	w.mu.Unlock()

	lw, lh := w.LogicalSize()
	w.enqueue(event.NewViewportResizeEvent(
		geometry.Sz(float64(lw), float64(lh)),
		float64(dpi),
		0,
	))
}

func (w *Window) OnSurfaceDestroyed() {
	w.mu.Lock()
	w.hasSurface = false
	w.mu.Unlock()
	w.surface.DestroySurfaceOnly()
}

func (w *Window) OnLifecycle(state event.LifecycleState, timestampNano int64) {
	if state == event.LifecycleDestroyed {
		w.RequestClose()
	}
	w.enqueue(event.NewLifecycleEvent(state, timestampNano))
}

func (w *Window) OnTouch(action TouchAction, pointerID int64, x, y, pressure float64, timestampNano int64) {
	pos := geometry.Pt(x, y)

	w.mu.Lock()
	prev, hadPrev := w.lastPos[pointerID]
	if action == TouchUp || action == TouchCancel {
		delete(w.lastPos, pointerID)
	} else {
		w.lastPos[pointerID] = pos
	}
	w.mu.Unlock()

	var typ event.Type
	buttons := event.ButtonPrimary
	switch action {
	case TouchDown:
		typ = event.PointerDown
	case TouchMove:
		typ = event.PointerMove
	case TouchUp:
		typ = event.PointerUp
		buttons = event.ButtonNone
	default:
		typ = event.PointerCancel
		buttons = event.ButtonNone
	}

	ev := event.NewPointerEvent(typ, pointerID, pos, timestampNano)
	ev.Kind = event.PointerTouch
	ev.Buttons = buttons
	ev.Pressure = pressure
	if hadPrev {
		ev.Delta = pos.Sub(prev)
	}
	w.enqueue(ev)
}

func (w *Window) OnScroll(pointerID int64, x, y, dx, dy float64, timestampNano int64) {
	ev := event.NewPointerEvent(event.PointerScroll, pointerID, geometry.Pt(x, y), timestampNano)
	ev.Kind = event.PointerMouse
	ev.Delta = geometry.Pt(dx, dy)
	w.enqueue(ev)
}

func (w *Window) OnKey(down bool, code event.KeyCode, ch rune, mods event.Modifiers, timestampNano int64) {
	typ := event.KeyUp
	if down {
		typ = event.KeyDown
	}
	w.enqueue(event.NewKeyEvent(typ, code, ch, mods, timestampNano))
}

func (w *Window) OnTextInput(text string, timestampNano int64) {
	if text == "" {
		return
	}
	w.enqueue(event.NewTextInputEvent(text, timestampNano))
}

func (w *Window) enqueue(ev event.Event) {
	select {
	case w.events <- ev:
	default:
	}
}
