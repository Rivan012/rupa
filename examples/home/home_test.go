package main

import (
	"testing"

	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/widget"
)

func TestHomeNavigationAndCompactLayout(t *testing.T) {
	app := NewHomeApp()
	testPageFitsViewport(t, app.Root, 320, 640)

	openComponents := findButton(app.Root.Child, "Jelajahi komponen")
	if openComponents == nil {
		t.Fatal("home page is missing its components action")
	}
	tapButton(t, app.Root, openComponents)
	app.Root.Layout(320, 640)
	testPageFitsViewport(t, app.Root, 320, 640)

	if findLabel(app.Root.Child, "Komponen") == nil {
		t.Fatal("components action did not open the components page")
	}

	back := findButton(app.Root.Child, "Kembali")
	if back == nil {
		t.Fatal("components page is missing its back action")
	}
	tapButton(t, app.Root, back)
	app.Root.Layout(320, 640)

	if findLabel(app.Root.Child, "Rupa") == nil {
		t.Fatal("back action did not return to the home page")
	}
}

func tapButton(t *testing.T, root *widget.Root, button *widget.Button) {
	t.Helper()
	origin, found := findWidgetOrigin(root.Child, button, geometry.ZeroOffset)
	if !found {
		t.Fatal("button is not in the active page")
	}

	position := geometry.RectFromOriginSize(origin, button.Size()).Center()
	down := event.NewPointerEvent(event.PointerDown, 1, position, 1)
	down.Buttons = event.ButtonPrimary
	root.DispatchEvent(down)
	root.DispatchEvent(event.NewPointerEvent(event.PointerUp, 1, position, 2))
}

func findWidgetOrigin(current, target widget.Widget, parent geometry.Offset) (geometry.Offset, bool) {
	if current == nil {
		return geometry.ZeroOffset, false
	}
	origin := parent.Add(current.Offset())
	if current == target {
		return origin, true
	}
	for _, child := range current.Children() {
		if found, ok := findWidgetOrigin(child, target, origin); ok {
			return found, true
		}
	}
	return geometry.ZeroOffset, false
}

func testPageFitsViewport(t *testing.T, root *widget.Root, width, height float64) {
	t.Helper()
	root.Layout(width, height)
	checkWidgetBounds(t, root.Child, geometry.ZeroOffset, geometry.Sz(width, height))
}

func checkWidgetBounds(t *testing.T, current widget.Widget, parent geometry.Offset, viewport geometry.Size) {
	t.Helper()
	if current == nil {
		return
	}

	origin := parent.Add(current.Offset())
	size := current.Size()
	if origin.X < 0 || origin.Y < 0 || origin.X+size.Width > viewport.Width || origin.Y+size.Height > viewport.Height {
		t.Errorf("%T exceeds viewport: origin=%v size=%v viewport=%v", current, origin, size, viewport)
	}

	for _, child := range current.Children() {
		checkWidgetBounds(t, child, origin, viewport)
	}
}

func findButton(current widget.Widget, text string) *widget.Button {
	if button, ok := current.(*widget.Button); ok && button.Text == text {
		return button
	}
	for _, child := range current.Children() {
		if button := findButton(child, text); button != nil {
			return button
		}
	}
	return nil
}

func findLabel(current widget.Widget, text string) *widget.Label {
	if label, ok := current.(*widget.Label); ok && label.Text == text {
		return label
	}
	for _, child := range current.Children() {
		if label := findLabel(child, text); label != nil {
			return label
		}
	}
	return nil
}
