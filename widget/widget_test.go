package widget

import (
	"fmt"
	"testing"

	"github.com/USERNAME/gofw/core/event"
	"github.com/USERNAME/gofw/core/geometry"
	"github.com/USERNAME/gofw/render"
)

func TestButtonTapKeyboardAndMinHeight(t *testing.T) {
	taps := 0
	btn := NewButton("Simpan", func() { taps++ })
	root := NewRoot(NewCenter(btn))
	root.Layout(300, 200)

	if btn.Size().Height < 44 {
		t.Fatalf("expected button minimum height >= 44, got %v", btn.Size().Height)
	}

	centerPt := geometry.RectFromOriginSize(btn.Offset(), btn.Size()).Center()
	down := event.NewPointerEvent(event.PointerDown, 1, centerPt, 1)
	down.Buttons = event.ButtonPrimary
	up := event.NewPointerEvent(event.PointerUp, 1, centerPt, 2)

	root.DispatchEvent(down)
	root.DispatchEvent(up)
	if taps != 1 {
		t.Fatalf("expected 1 tap from pointer, got %d", taps)
	}
	if root.FocusedWidget() != btn {
		t.Fatal("expected button to gain focus on tap")
	}

	root.DispatchEvent(event.NewKeyEvent(event.KeyDown, event.KeyEnter, '\n', event.ModNone, 3))
	if taps != 2 {
		t.Fatalf("expected 2nd tap from Enter key, got %d", taps)
	}
}

func TestTextFieldEditingAndSubmit(t *testing.T) {
	var submitted string
	tf := NewTextField("Tulis tugas...")
	tf.OnSubmit = func(val string) { submitted = val }

	btn := NewButton("Tambah", nil)
	col := NewColumn(8, Fixed(tf), Fixed(btn))
	root := NewRoot(col)
	root.Layout(320, 200)

	// Tab focuses first focusable widget (TextField).
	root.DispatchEvent(event.NewKeyEvent(event.KeyDown, event.KeyTab, '\t', event.ModNone, 1))
	if root.FocusedWidget() != tf {
		t.Fatal("expected Tab to focus TextField")
	}

	root.DispatchEvent(event.NewTextInputEvent("Belajar Go!", 2))
	root.DispatchEvent(event.NewKeyEvent(event.KeyDown, event.KeyBackspace, 0, event.ModNone, 3))
	root.DispatchEvent(event.NewKeyEvent(event.KeyDown, event.KeyEnter, '\n', event.ModNone, 4))

	if tf.Value != "Belajar Go" || submitted != "Belajar Go" {
		t.Fatalf("unexpected value=%q submitted=%q", tf.Value, submitted)
	}
}

func TestListVirtualizationAndEmptyState(t *testing.T) {
	builtCount := 0
	list := NewList(1000, 50, func(index int) Widget {
		builtCount++
		return NewLabel(fmt.Sprintf("Item %d", index))
	})

	root := NewRoot(list)
	root.Layout(300, 200)

	if builtCount > 6 {
		t.Fatalf("expected virtualized list to build at most ~5 items for 200px viewport, built %d", builtCount)
	}

	scrollEv := event.NewPointerEvent(event.PointerScroll, 1, geometry.Pt(100, 100), 10)
	scrollEv.Delta = geometry.Pt(0, 250)
	root.DispatchEvent(scrollEv)

	first, _ := list.VisibleRange()
	if first != 5 {
		t.Fatalf("expected first visible index 5 after scrolling 250px, got %d", first)
	}

	rec := render.NewRecorder()
	rec.BeginFrame(300, 200)
	root.Paint(rec)
	rec.EndFrame()
	if len(rec.Ops) == 0 {
		t.Fatal("expected recorded draw operations")
	}

	emptyList := NewList(0, 50, nil)
	emptyList.Empty = NewLabel("Belum ada item")
	emptyRoot := NewRoot(emptyList)
	emptyRoot.Layout(300, 200)
	if len(emptyList.Children()) != 1 {
		t.Fatalf("expected Empty widget to be mounted when ItemCount=0, got %d children", len(emptyList.Children()))
	}
}
