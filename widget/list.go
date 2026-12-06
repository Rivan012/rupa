package widget

import (
	"math"

	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/core/layout"
	"github.com/Rivan012/rupa/render"
)

// List renders only the slice of items overlapping the viewport using fixed ItemExtent virtualization.
type List struct {
	layout.BaseBox
	ItemCount    int
	ItemExtent   float64
	Spacing      float64
	BuildItem    func(index int) Widget
	Empty        Widget
	ScrollOffset float64

	visible      []Widget
	firstVisible int
	lastVisible  int
	dragging     bool
	lastDragY    float64
}

func NewList(itemCount int, itemExtent float64, buildItem func(index int) Widget) *List {
	if itemExtent <= 0 {
		itemExtent = 56
	}
	return &List{
		ItemCount:    itemCount,
		ItemExtent:   itemExtent,
		BuildItem:    buildItem,
		firstVisible: -1,
		lastVisible:  -1,
	}
}

func (l *List) stride() float64 {
	ext := l.ItemExtent
	if ext <= 0 {
		ext = 56
	}
	return ext + math.Max(0, l.Spacing)
}

func (l *List) ContentHeight() float64 {
	if l.ItemCount <= 0 {
		return 0
	}
	ext := l.ItemExtent
	if ext <= 0 {
		ext = 56
	}
	gap := math.Max(0, l.Spacing)
	return float64(l.ItemCount)*ext + float64(l.ItemCount-1)*gap
}

func (l *List) MaxScroll() float64 {
	return math.Max(0, l.ContentHeight()-l.Size().Height)
}

func (l *List) ScrollTo(offset float64) {
	clamped := math.Max(0, math.Min(offset, l.MaxScroll()))
	if clamped == l.ScrollOffset {
		return
	}
	l.ScrollOffset = clamped
	l.rebuildVisible()
}

func (l *List) ScrollBy(deltaY float64) {
	l.ScrollTo(l.ScrollOffset + deltaY)
}

func (l *List) VisibleRange() (first, last int) {
	return l.firstVisible, l.lastVisible
}

func (l *List) Layout(constraints layout.BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	var w, h float64
	if norm.HasBoundedWidth() {
		w = norm.MaxWidth
	} else {
		w = math.Max(norm.MinWidth, 300)
	}
	if norm.HasBoundedHeight() {
		h = norm.MaxHeight
	} else {
		h = math.Max(norm.MinHeight, l.ContentHeight())
	}

	selfSize := l.SetLayoutResult(norm, geometry.Sz(w, h))
	l.ScrollOffset = math.Max(0, math.Min(l.ScrollOffset, l.MaxScroll()))
	l.rebuildVisible()
	return selfSize
}

func (l *List) rebuildVisible() {
	l.visible = l.visible[:0]
	l.firstVisible = -1
	l.lastVisible = -1

	sz := l.Size()
	if sz.IsEmpty() {
		return
	}

	if l.ItemCount <= 0 {
		if l.Empty != nil {
			l.Empty.Layout(layout.TightConstraints(sz))
			l.Empty.SetOffset(geometry.ZeroOffset)
			l.visible = append(l.visible, l.Empty)
		}
		return
	}
	if l.BuildItem == nil {
		return
	}

	st := l.stride()
	ext := l.ItemExtent
	if ext <= 0 {
		ext = 56
	}

	first := int(math.Floor(l.ScrollOffset / st))
	if first < 0 {
		first = 0
	}
	last := int(math.Floor((l.ScrollOffset + sz.Height) / st))
	if last >= l.ItemCount {
		last = l.ItemCount - 1
	}
	if first > last {
		return
	}

	l.firstVisible = first
	l.lastVisible = last
	itemConstraints := layout.TightConstraints(geometry.Sz(sz.Width, ext))

	for i := first; i <= last; i++ {
		w := l.BuildItem(i)
		if w == nil {
			continue
		}
		w.Layout(itemConstraints)
		y := float64(i)*st - l.ScrollOffset
		w.SetOffset(geometry.Pt(0, y))
		l.visible = append(l.visible, w)
	}
}

func (l *List) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	selfOrigin := origin.Add(l.Offset())
	bounds := geometry.RectFromOriginSize(selfOrigin, l.Size())
	if bounds.IsEmpty() {
		return
	}

	r.PushClip(bounds)
	for _, ch := range l.visible {
		ch.Paint(r, selfOrigin, theme)
	}
	l.paintScrollbar(r, bounds, theme)
	r.PopClip()
}

func (l *List) paintScrollbar(r render.Renderer, bounds geometry.Rect, theme Theme) {
	contentH := l.ContentHeight()
	viewH := bounds.Height()
	if contentH <= viewH || viewH <= 0 {
		return
	}
	ratio := viewH / contentH
	thumbH := math.Max(24, viewH*ratio)
	maxScroll := contentH - viewH
	progress := 0.0
	if maxScroll > 0 {
		progress = l.ScrollOffset / maxScroll
	}
	thumbY := bounds.Top + (viewH-thumbH)*progress
	thumbRect := geometry.RectFromLTWH(bounds.Right-5, thumbY, 3, thumbH)
	r.FillRoundRect(thumbRect, 1.5, theme.TextMuted.WithAlpha(0.45))
}

func (l *List) Children() []Widget {
	return l.visible
}

func (l *List) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool {
	switch ev.EventType() {
	case event.PointerScroll:
		if l.MaxScroll() <= 0 {
			return false
		}
		// Positive Delta.Y scrolls content upward (standard wheel-down convention) when negated, or direct pixel delta.
		step := ev.Delta.Y
		if math.Abs(step) > 0 && math.Abs(step) <= 10 {
			step *= 36
		}
		l.ScrollBy(step)
		return true
	case event.PointerDown:
		if l.MaxScroll() <= 0 {
			return false
		}
		l.dragging = true
		l.lastDragY = local.Y
		return true
	case event.PointerMove:
		if !l.dragging {
			return false
		}
		dy := l.lastDragY - local.Y
		l.lastDragY = local.Y
		l.ScrollBy(dy)
		return true
	case event.PointerUp, event.PointerCancel:
		wasDragging := l.dragging
		l.dragging = false
		return wasDragging
	}
	return false
}
