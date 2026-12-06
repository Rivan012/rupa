package event

import "github.com/Rivan012/rupa/core/geometry"

const (
	PointerDown   Type = "pointer.down"
	PointerMove   Type = "pointer.move"
	PointerUp     Type = "pointer.up"
	PointerCancel Type = "pointer.cancel"
	PointerEnter  Type = "pointer.enter"
	PointerLeave  Type = "pointer.leave"
	PointerScroll Type = "pointer.scroll"

	KeyDown   Type = "key.down"
	KeyUp     Type = "key.up"
	KeyRepeat Type = "key.repeat"
	TextInput Type = "text.input"

	FocusGained     Type = "focus.gained"
	FocusLost       Type = "focus.lost"
	ViewportResize  Type = "viewport.resize"
	LifecycleChange Type = "lifecycle.change"
)

type PointerKind uint8

const (
	PointerMouse PointerKind = iota
	PointerTouch
	PointerStylus
	PointerTrackpad
)

type PointerButtons uint16

const (
	ButtonNone PointerButtons = 0
	ButtonPrimary PointerButtons = 1 << iota
	ButtonSecondary
	ButtonMiddle
	ButtonBack
	ButtonForward
)

func (b PointerButtons) Has(flag PointerButtons) bool {
	return b&flag != 0
}

type Modifiers uint8

const (
	ModNone Modifiers = 0
	ModShift Modifiers = 1 << iota
	ModCtrl
	ModAlt
	ModMeta
	ModCapsLock
	ModNumLock
)

func (m Modifiers) Has(flag Modifiers) bool {
	return m&flag != 0
}

type PointerEvent struct {
	Base
	PointerID     int64
	Kind          PointerKind
	Position      geometry.Offset
	LocalPosition geometry.Offset
	Delta         geometry.Offset
	Buttons       PointerButtons
	Pressure      float64
	Modifiers     Modifiers
}

func NewPointerEvent(eventType Type, pointerID int64, position geometry.Offset, timestampNano int64) *PointerEvent {
	return &PointerEvent{
		Base:          NewBase(eventType, timestampNano),
		PointerID:     pointerID,
		Kind:          PointerMouse,
		Position:      position,
		LocalPosition: position,
		Pressure:      1.0,
	}
}

type KeyCode uint32

const (
	KeyUnknown KeyCode = iota
	KeyEnter
	KeyEscape
	KeyBackspace
	KeyTab
	KeySpace
	KeyDelete
	KeyInsert
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyArrowLeft
	KeyArrowRight
	KeyArrowUp
	KeyArrowDown

	KeyShiftLeft
	KeyShiftRight
	KeyControlLeft
	KeyControlRight
	KeyAltLeft
	KeyAltRight
	KeyMetaLeft
	KeyMetaRight

	KeyA
	KeyB
	KeyC
	KeyD
	KeyE
	KeyF
	KeyG
	KeyH
	KeyI
	KeyJ
	KeyK
	KeyL
	KeyM
	KeyN
	KeyO
	KeyP
	KeyQ
	KeyR
	KeyS
	KeyT
	KeyU
	KeyV
	KeyW
	KeyX
	KeyY
	KeyZ

	Key0
	Key1
	Key2
	Key3
	Key4
	Key5
	Key6
	Key7
	Key8
	Key9

	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
)

type KeyEvent struct {
	Base
	Code      KeyCode
	Rune      rune
	Modifiers Modifiers
	Repeat    bool
}

func NewKeyEvent(eventType Type, code KeyCode, ch rune, mods Modifiers, timestampNano int64) *KeyEvent {
	return &KeyEvent{
		Base:      NewBase(eventType, timestampNano),
		Code:      code,
		Rune:      ch,
		Modifiers: mods,
		Repeat:    eventType == KeyRepeat,
	}
}

type TextInputEvent struct {
	Base
	Text string
}

func NewTextInputEvent(text string, timestampNano int64) *TextInputEvent {
	return &TextInputEvent{
		Base: NewBase(TextInput, timestampNano),
		Text: text,
	}
}

type ViewportResizeEvent struct {
	Base
	Size       geometry.Size
	PixelRatio float64
}

func NewViewportResizeEvent(size geometry.Size, pixelRatio float64, timestampNano int64) *ViewportResizeEvent {
	if pixelRatio <= 0 {
		pixelRatio = 1.0
	}
	return &ViewportResizeEvent{
		Base:       NewBase(ViewportResize, timestampNano),
		Size:       size,
		PixelRatio: pixelRatio,
	}
}

type LifecycleState uint8

const (
	LifecycleCreated LifecycleState = iota
	LifecycleStarted
	LifecycleResumed
	LifecyclePaused
	LifecycleStopped
	LifecycleDestroyed
	LifecycleLowMemory
)

type LifecycleEvent struct {
	Base
	State LifecycleState
}

func NewLifecycleEvent(state LifecycleState, timestampNano int64) *LifecycleEvent {
	return &LifecycleEvent{
		Base:  NewBase(LifecycleChange, timestampNano),
		State: state,
	}
}
