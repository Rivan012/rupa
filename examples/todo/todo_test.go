package main

import (
	"testing"

	"github.com/USERNAME/gofw/core/event"
	"github.com/USERNAME/gofw/render/gles"
)

func TestTodoAppFlow(t *testing.T) {
	app := NewTodoApp()
	app.Root.Layout(412, 892)

	if len(app.items) != 3 {
		t.Fatalf("expected 3 seed tasks, got %d", len(app.items))
	}

	app.Root.SetFocus(app.inputField)
	app.Root.DispatchEvent(event.NewTextInputEvent("Rilis v0.1", 1))
	app.Root.DispatchEvent(event.NewKeyEvent(event.KeyDown, event.KeyEnter, '\n', event.ModNone, 2))

	if len(app.items) != 4 {
		t.Fatalf("expected 4 tasks after submit, got %d", len(app.items))
	}

	app.SetFilter(FilterActive)
	if app.listView.ItemCount != 2 {
		t.Fatalf("expected 2 active tasks, got %d", app.listView.ItemCount)
	}

	r, err := gles.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}
	defer r.Destroy()

	app.Root.Layout(412, 892)
	r.BeginFrame(412, 892)
	app.Root.Paint(r)
	r.EndFrame()

	if r.LastFrameStats().Vertices == 0 {
		t.Fatal("expected non-zero batched geometry from TodoApp frame")
	}
}
