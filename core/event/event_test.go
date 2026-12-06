package event

import (
	"reflect"
	"testing"

	"github.com/USERNAME/gofw/core/geometry"
)

type mockNode struct {
	name string
	disp *Dispatcher
}

func newMockNode(name string) *mockNode {
	return &mockNode{name: name, disp: NewDispatcher()}
}

func (n *mockNode) EventDispatcher() *Dispatcher {
	return n.disp
}

func TestCaptureTargetBubbleOrder(t *testing.T) {
	root := newMockNode("root")
	mid := newMockNode("mid")
	leaf := newMockNode("leaf")

	var log []string
	root.disp.Subscribe(PointerDown, true, func(e Event) { log = append(log, "root:capture") })
	root.disp.On(PointerDown, func(e Event) { log = append(log, "root:bubble") })

	mid.disp.Subscribe(PointerDown, true, func(e Event) { log = append(log, "mid:capture") })
	mid.disp.On(PointerDown, func(e Event) { log = append(log, "mid:bubble") })

	leaf.disp.Subscribe(PointerDown, true, func(e Event) { log = append(log, "leaf:target-cap") })
	leaf.disp.On(PointerDown, func(e Event) { log = append(log, "leaf:target-bub") })

	ev := NewPointerEvent(PointerDown, 1, geometry.Pt(15, 25), 1000)
	Propagate([]Target{root, mid, leaf}, ev)

	want := []string{
		"root:capture",
		"mid:capture",
		"leaf:target-cap",
		"leaf:target-bub",
		"mid:bubble",
		"root:bubble",
	}
	if !reflect.DeepEqual(log, want) {
		t.Fatalf("got propagation order %v, want %v", log, want)
	}
}

func TestStopPropagationAndOnce(t *testing.T) {
	root := newMockNode("root")
	leaf := newMockNode("leaf")

	count := 0
	leaf.disp.Once(KeyDown, func(e Event) {
		count++
		e.StopPropagation()
	})
	rootBubbled := false
	root.disp.On(KeyDown, func(e Event) {
		rootBubbled = true
	})

	Propagate([]Target{root, leaf}, NewKeyEvent(KeyDown, KeyEnter, '\n', ModNone, 1))
	if count != 1 || rootBubbled {
		t.Fatalf("expected count=1 and rootBubbled=false, got count=%d rootBubbled=%v", count, rootBubbled)
	}

	Propagate([]Target{root, leaf}, NewKeyEvent(KeyDown, KeyEnter, '\n', ModNone, 2))
	if count != 1 || !rootBubbled {
		t.Fatalf("expected Once listener to be removed on second dispatch, count=%d rootBubbled=%v", count, rootBubbled)
	}
}
