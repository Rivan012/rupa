package event

import (
	"sync"

	"github.com/Rivan012/rupa/core/geometry"
)

type Handler func(e Event)

type SubscriptionID uint64

type listenerEntry struct {
	id      SubscriptionID
	capture bool
	once    bool
	handler Handler
}

type Dispatcher struct {
	mu        sync.RWMutex
	nextID    SubscriptionID
	listeners map[Type][]listenerEntry
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		listeners: make(map[Type][]listenerEntry),
	}
}

func (d *Dispatcher) Subscribe(eventType Type, capture bool, handler Handler) SubscriptionID {
	return d.addListener(eventType, capture, false, handler)
}

func (d *Dispatcher) On(eventType Type, handler Handler) SubscriptionID {
	return d.addListener(eventType, false, false, handler)
}

func (d *Dispatcher) Once(eventType Type, handler Handler) SubscriptionID {
	return d.addListener(eventType, false, true, handler)
}

func (d *Dispatcher) addListener(eventType Type, capture, once bool, handler Handler) SubscriptionID {
	if handler == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	d.nextID++
	id := d.nextID
	if d.listeners == nil {
		d.listeners = make(map[Type][]listenerEntry)
	}
	d.listeners[eventType] = append(d.listeners[eventType], listenerEntry{
		id:      id,
		capture: capture,
		once:    once,
		handler: handler,
	})
	return id
}

func (d *Dispatcher) Unsubscribe(id SubscriptionID) bool {
	if id == 0 {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	for typ, list := range d.listeners {
		for i, entry := range list {
			if entry.id == id {
				copy(list[i:], list[i+1:])
				list[len(list)-1] = listenerEntry{}
				updated := list[:len(list)-1]
				if len(updated) == 0 {
					delete(d.listeners, typ)
				} else {
					d.listeners[typ] = updated
				}
				return true
			}
		}
	}
	return false
}

func (d *Dispatcher) Clear() {
	d.mu.Lock()
	defer d.mu.Unlock()
	clear(d.listeners)
}

func (d *Dispatcher) DispatchDirect(e Event) {
	if e == nil {
		return
	}
	d.DispatchPhase(e, PhaseTarget)
}

// DispatchPhase snapshots matching handlers before running them so listeners can subscribe or unsubscribe without deadlocking.
func (d *Dispatcher) DispatchPhase(e Event, phase Phase) {
	if e == nil {
		return
	}
	e.SetPhase(phase)

	d.mu.RLock()
	raw := d.listeners[e.EventType()]
	if len(raw) == 0 {
		d.mu.RUnlock()
		return
	}
	snapshot := make([]listenerEntry, 0, len(raw))
	for _, entry := range raw {
		if matchesPhase(entry.capture, phase) {
			snapshot = append(snapshot, entry)
		}
	}
	d.mu.RUnlock()

	for _, entry := range snapshot {
		if e.ImmediatePropagationStopped() {
			return
		}
		if entry.once && !d.Unsubscribe(entry.id) {
			continue
		}
		entry.handler(e)
	}
}

type Target interface {
	EventDispatcher() *Dispatcher
}

type HitTestable interface {
	Target
	HitTest(point geometry.Offset) []Target
}

// Propagate dispatches e along path (ordered root to deepest target) across capture, target, and bubble phases.
func Propagate(path []Target, e Event) {
	if len(path) == 0 || e == nil {
		return
	}
	targetIdx := len(path) - 1

	for i := 0; i < targetIdx; i++ {
		if d := path[i].EventDispatcher(); d != nil {
			d.DispatchPhase(e, PhaseCapture)
		}
		if e.PropagationStopped() {
			return
		}
	}

	if d := path[targetIdx].EventDispatcher(); d != nil {
		d.DispatchPhase(e, PhaseTarget)
	}
	if e.PropagationStopped() {
		return
	}

	for i := targetIdx - 1; i >= 0; i-- {
		if d := path[i].EventDispatcher(); d != nil {
			d.DispatchPhase(e, PhaseBubble)
		}
		if e.PropagationStopped() {
			return
		}
	}
}

func matchesPhase(capture bool, phase Phase) bool {
	switch phase {
	case PhaseCapture:
		return capture
	case PhaseBubble:
		return !capture
	case PhaseTarget:
		return true
	default:
		return !capture
	}
}
