package platform

import (
	"testing"

	"github.com/USERNAME/gofw/core/event"
	"github.com/USERNAME/gofw/core/geometry"
)

func TestInputStateTracking(t *testing.T) {
	in := NewInput()

	down := event.NewPointerEvent(event.PointerDown, 1, geometry.Pt(120, 240), 10)
	down.Buttons = event.ButtonPrimary
	in.HandleEvent(down)

	if !in.IsButtonDown(event.ButtonPrimary) || !in.IsButtonJustPressed(event.ButtonPrimary) {
		t.Fatal("expected primary button down and just pressed")
	}
	if in.PointerPosition() != geometry.Pt(120, 240) {
		t.Fatalf("unexpected pointer position: %v", in.PointerPosition())
	}

	in.BeginFrame()
	if !in.IsButtonDown(event.ButtonPrimary) || in.IsButtonJustPressed(event.ButtonPrimary) {
		t.Fatal("expected button to remain held while clearing justPressed")
	}

	up := event.NewPointerEvent(event.PointerUp, 1, geometry.Pt(120, 240), 20)
	up.Buttons = event.ButtonNone
	in.HandleEvent(up)

	if in.IsButtonDown(event.ButtonPrimary) || !in.IsButtonJustReleased(event.ButtonPrimary) {
		t.Fatal("expected primary button released")
	}
}
