package platform

import (
	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
)

// Input aggregates per-frame pointer and keyboard state from an event stream.
type Input struct {
	pointerPos     geometry.Offset
	buttonsDown    event.PointerButtons
	buttonsPressed event.PointerButtons
	buttonsUp      event.PointerButtons
	scrollDelta    geometry.Offset
	modifiers      event.Modifiers
	keysDown       map[event.KeyCode]bool
	keysPressed    map[event.KeyCode]bool
}

func NewInput() *Input {
	return &Input{
		keysDown:    make(map[event.KeyCode]bool),
		keysPressed: make(map[event.KeyCode]bool),
	}
}

func (in *Input) BeginFrame() {
	in.buttonsPressed = event.ButtonNone
	in.buttonsUp = event.ButtonNone
	in.scrollDelta = geometry.ZeroOffset
	clear(in.keysPressed)
}

func (in *Input) HandleEvent(ev event.Event) {
	switch e := ev.(type) {
	case *event.PointerEvent:
		in.pointerPos = e.Position
		in.modifiers = e.Modifiers
		switch e.EventType() {
		case event.PointerDown:
			newlyPressed := e.Buttons &^ in.buttonsDown
			in.buttonsPressed |= newlyPressed
			in.buttonsDown |= e.Buttons
		case event.PointerUp, event.PointerCancel:
			released := in.buttonsDown &^ e.Buttons
			if released == 0 && e.EventType() == event.PointerUp {
				released = in.buttonsDown
			}
			in.buttonsUp |= released
			in.buttonsDown &^= released
		case event.PointerMove:
			in.buttonsDown = e.Buttons
		case event.PointerScroll:
			in.scrollDelta = in.scrollDelta.Add(e.Delta)
		}
	case *event.KeyEvent:
		in.modifiers = e.Modifiers
		switch e.EventType() {
		case event.KeyDown:
			if !in.keysDown[e.Code] {
				in.keysPressed[e.Code] = true
			}
			in.keysDown[e.Code] = true
		case event.KeyUp:
			delete(in.keysDown, e.Code)
		}
	}
}

func (in *Input) PointerPosition() geometry.Offset {
	return in.pointerPos
}

func (in *Input) IsButtonDown(btn event.PointerButtons) bool {
	return in.buttonsDown.Has(btn)
}

func (in *Input) IsButtonJustPressed(btn event.PointerButtons) bool {
	return in.buttonsPressed.Has(btn)
}

func (in *Input) IsButtonJustReleased(btn event.PointerButtons) bool {
	return in.buttonsUp.Has(btn)
}

func (in *Input) ScrollDelta() geometry.Offset {
	return in.scrollDelta
}

func (in *Input) IsKeyDown(code event.KeyCode) bool {
	return in.keysDown[code]
}

func (in *Input) IsKeyJustPressed(code event.KeyCode) bool {
	return in.keysPressed[code]
}

func (in *Input) Modifiers() event.Modifiers {
	return in.modifiers
}
