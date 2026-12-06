package event

type Type string

type Phase uint8

const (
	PhaseNone Phase = iota
	PhaseCapture
	PhaseTarget
	PhaseBubble
)

type Event interface {
	EventType() Type
	Timestamp() int64
	Phase() Phase
	SetPhase(phase Phase)
	PropagationStopped() bool
	StopPropagation()
	ImmediatePropagationStopped() bool
	StopImmediatePropagation()
	DefaultPrevented() bool
	PreventDefault()
}

// Base provides propagation and cancellation state for concrete event types.
// TimestampNano is supplied by the host runtime so core remains free of OS clock calls.
type Base struct {
	typ                  Type
	timestampNano        int64
	phase                Phase
	stopPropagation      bool
	stopImmediate        bool
	defaultPrevented     bool
}

func NewBase(eventType Type, timestampNano int64) Base {
	return Base{
		typ:           eventType,
		timestampNano: timestampNano,
		phase:         PhaseNone,
	}
}

func (b *Base) EventType() Type {
	return b.typ
}

func (b *Base) Timestamp() int64 {
	return b.timestampNano
}

func (b *Base) Phase() Phase {
	return b.phase
}

func (b *Base) SetPhase(phase Phase) {
	b.phase = phase
}

func (b *Base) PropagationStopped() bool {
	return b.stopPropagation
}

func (b *Base) StopPropagation() {
	b.stopPropagation = true
}

func (b *Base) ImmediatePropagationStopped() bool {
	return b.stopImmediate
}

func (b *Base) StopImmediatePropagation() {
	b.stopPropagation = true
	b.stopImmediate = true
}

func (b *Base) DefaultPrevented() bool {
	return b.defaultPrevented
}

func (b *Base) PreventDefault() {
	b.defaultPrevented = true
}
