package widget

import (
	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/core/layout"
	"github.com/Rivan012/rupa/render"
)

type Widget interface {
	layout.Box
	Paint(r render.Renderer, origin geometry.Offset, theme Theme)
	Children() []Widget
	HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool
}

type Focusable interface {
	Widget
	CanFocus() bool
	IsFocused() bool
	SetFocused(focused bool)
	HandleKey(ev *event.KeyEvent) bool
	HandleText(ev *event.TextInputEvent) bool
}

type Hoverable interface {
	SetHovered(hovered bool)
}

type Root struct {
	Child             Widget
	Theme             Theme
	DebugLayoutBounds bool
	OnFocusKeyboard   func(wantKeyboard bool)

	viewport      geometry.Size
	focused       Focusable
	hovered       Widget
	activeCapture Widget
	captureOrigin geometry.Offset
}

func NewRoot(child Widget) *Root {
	return &Root{
		Child: child,
		Theme: DefaultTheme(),
	}
}

func (rt *Root) Layout(width, height float64) {
	rt.viewport = geometry.Sz(width, height)
	if rt.Child == nil {
		return
	}
	rt.Child.Layout(layout.TightConstraints(rt.viewport))
	rt.Child.SetOffset(geometry.ZeroOffset)
}

func (rt *Root) Paint(r render.Renderer) {
	r.Clear(rt.Theme.Background)
	if rt.Child == nil {
		return
	}
	rt.Child.Paint(r, geometry.ZeroOffset, rt.Theme)
	if rt.DebugLayoutBounds {
		paintDebugBounds(r, rt.Child, geometry.ZeroOffset, rt.Theme.DebugBounds)
	}
}

func (rt *Root) FocusedWidget() Focusable {
	return rt.focused
}

func (rt *Root) SetFocus(target Focusable) {
	if rt.focused == target {
		return
	}
	if rt.focused != nil {
		rt.focused.SetFocused(false)
	}
	if target != nil && !target.CanFocus() {
		target = nil
	}
	rt.focused = target
	if rt.focused != nil {
		rt.focused.SetFocused(true)
	}
	if rt.OnFocusKeyboard != nil {
		_, needsSoftKB := rt.focused.(*TextField)
		rt.OnFocusKeyboard(needsSoftKB)
	}
}

func (rt *Root) DispatchEvent(ev event.Event) bool {
	if rt.Child == nil || ev == nil {
		return false
	}

	switch e := ev.(type) {
	case *event.PointerEvent:
		return rt.dispatchPointer(e)
	case *event.KeyEvent:
		if e.EventType() == event.KeyDown && e.Code == event.KeyTab {
			return rt.cycleFocus(e.Modifiers.Has(event.ModShift))
		}
		if rt.focused != nil {
			return rt.focused.HandleKey(e)
		}
	case *event.TextInputEvent:
		if rt.focused != nil {
			return rt.focused.HandleText(e)
		}
	}
	return false
}

func (rt *Root) dispatchPointer(e *event.PointerEvent) bool {
	if e.EventType() == event.PointerMove {
		hit, _ := hitTestWidget(rt.Child, e.Position, geometry.ZeroOffset, false)
		rt.updateHover(hit)
	}

	if rt.activeCapture != nil && (e.EventType() == event.PointerMove || e.EventType() == event.PointerUp || e.EventType() == event.PointerCancel) {
		target := rt.activeCapture
		local := e.Position.Sub(rt.captureOrigin)
		if e.EventType() == event.PointerUp || e.EventType() == event.PointerCancel {
			rt.activeCapture = nil
		}
		return target.HandlePointer(e, local)
	}

	if e.EventType() == event.PointerScroll {
		return dispatchScrollAt(rt.Child, e, geometry.ZeroOffset)
	}

	hit, hitOrigin := hitTestWidget(rt.Child, e.Position, geometry.ZeroOffset, true)
	if e.EventType() == event.PointerDown {
		if f, ok := hit.(Focusable); ok && f.CanFocus() {
			rt.SetFocus(f)
		} else {
			rt.SetFocus(nil)
		}
	}
	if hit == nil {
		return false
	}

	local := e.Position.Sub(hitOrigin)
	handled := hit.HandlePointer(e, local)
	if handled && e.EventType() == event.PointerDown {
		rt.activeCapture = hit
		rt.captureOrigin = hitOrigin
	}
	return handled
}

func (rt *Root) updateHover(next Widget) {
	if rt.hovered == next {
		return
	}
	if prevHov, ok := rt.hovered.(Hoverable); ok {
		prevHov.SetHovered(false)
	}
	rt.hovered = next
	if nextHov, ok := rt.hovered.(Hoverable); ok {
		nextHov.SetHovered(true)
	}
}

func (rt *Root) cycleFocus(backward bool) bool {
	var list []Focusable
	collectFocusables(rt.Child, &list)
	if len(list) == 0 {
		return false
	}
	idx := -1
	for i, item := range list {
		if item == rt.focused {
			idx = i
			break
		}
	}
	if idx == -1 {
		if backward {
			rt.SetFocus(list[len(list)-1])
		} else {
			rt.SetFocus(list[0])
		}
		return true
	}
	if backward {
		idx = (idx - 1 + len(list)) % len(list)
	} else {
		idx = (idx + 1) % len(list)
	}
	rt.SetFocus(list[idx])
	return true
}

func collectFocusables(w Widget, out *[]Focusable) {
	if w == nil {
		return
	}
	if f, ok := w.(Focusable); ok && f.CanFocus() {
		*out = append(*out, f)
	}
	for _, ch := range w.Children() {
		collectFocusables(ch, out)
	}
}

func hitTestWidget(w Widget, point, parentOrigin geometry.Offset, interactiveOnly bool) (Widget, geometry.Offset) {
	if w == nil {
		return nil, geometry.ZeroOffset
	}
	selfOrigin := parentOrigin.Add(w.Offset())
	rect := geometry.RectFromOriginSize(selfOrigin, w.Size())
	if !rect.Contains(point) {
		return nil, geometry.ZeroOffset
	}

	children := w.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if hit, orig := hitTestWidget(children[i], point, selfOrigin, interactiveOnly); hit != nil {
			return hit, orig
		}
	}

	if interactiveOnly {
		switch w.(type) {
		case *Button, *TextField, *List:
			return w, selfOrigin
		default:
			return nil, geometry.ZeroOffset
		}
	}
	return w, selfOrigin
}

func dispatchScrollAt(w Widget, e *event.PointerEvent, parentOrigin geometry.Offset) bool {
	if w == nil {
		return false
	}
	selfOrigin := parentOrigin.Add(w.Offset())
	rect := geometry.RectFromOriginSize(selfOrigin, w.Size())
	if !rect.Contains(e.Position) {
		return false
	}
	children := w.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if dispatchScrollAt(children[i], e, selfOrigin) {
			return true
		}
	}
	return w.HandlePointer(e, e.Position.Sub(selfOrigin))
}

func paintDebugBounds(r render.Renderer, w Widget, parentOrigin geometry.Offset, c color.Color) {
	if w == nil {
		return
	}
	selfOrigin := parentOrigin.Add(w.Offset())
	r.StrokeRect(geometry.RectFromOriginSize(selfOrigin, w.Size()), 1, c)
	for _, ch := range w.Children() {
		paintDebugBounds(r, ch, selfOrigin, c)
	}
}

type Padding struct {
	layout.PaddingBox
	ChildWidget Widget
}

func NewPadding(insets geometry.EdgeInsets, child Widget) *Padding {
	return &Padding{
		PaddingBox:  layout.PaddingBox{Padding: insets, Child: child},
		ChildWidget: child,
	}
}

func (p *Padding) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	if p.ChildWidget != nil {
		p.ChildWidget.Paint(r, origin.Add(p.Offset()), theme)
	}
}

func (p *Padding) Children() []Widget {
	if p.ChildWidget == nil {
		return nil
	}
	return []Widget{p.ChildWidget}
}

func (p *Padding) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }

type Sized struct {
	layout.ConstrainedBox
	ChildWidget Widget
}

func NewSized(width, height float64, child Widget) *Sized {
	minW, maxW := 0.0, geometry.InfiniteSize.Width
	minH, maxH := 0.0, geometry.InfiniteSize.Height
	if width > 0 {
		minW, maxW = width, width
	}
	if height > 0 {
		minH, maxH = height, height
	}
	add := layout.NewConstraints(minW, maxW, minH, maxH)
	return &Sized{
		ConstrainedBox: layout.ConstrainedBox{Additional: add, Child: child},
		ChildWidget:    child,
	}
}

func (s *Sized) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	if s.ChildWidget != nil {
		s.ChildWidget.Paint(r, origin.Add(s.Offset()), theme)
	}
}

func (s *Sized) Children() []Widget {
	if s.ChildWidget == nil {
		return nil
	}
	return []Widget{s.ChildWidget}
}

func (s *Sized) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }

type Center struct {
	layout.AlignBox
	ChildWidget Widget
}

func NewCenter(child Widget) *Center {
	return &Center{
		AlignBox:    layout.AlignBox{Alignment: layout.AlignCenter, Child: child},
		ChildWidget: child,
	}
}

func (c *Center) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	if c.ChildWidget != nil {
		c.ChildWidget.Paint(r, origin.Add(c.Offset()), theme)
	}
}

func (c *Center) Children() []Widget {
	if c.ChildWidget == nil {
		return nil
	}
	return []Widget{c.ChildWidget}
}

func (c *Center) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }

type Card struct {
	layout.PaddingBox
	ChildWidget Widget
	Background  *color.Color
	BorderColor *color.Color
	Radius      float64
	BorderWidth float64
}

func NewCard(padding geometry.EdgeInsets, child Widget) *Card {
	return &Card{
		PaddingBox:  layout.PaddingBox{Padding: padding, Child: child},
		ChildWidget: child,
		Radius:      -1,
		BorderWidth: 1,
	}
}

func (c *Card) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	selfOrigin := origin.Add(c.Offset())
	rect := geometry.RectFromOriginSize(selfOrigin, c.Size())
	rad := c.Radius
	if rad < 0 {
		rad = theme.RadiusMedium
	}
	bg := theme.Surface
	if c.Background != nil {
		bg = *c.Background
	}
	r.FillRoundRect(rect, rad, bg)

	if c.BorderWidth > 0 {
		bc := theme.Border
		if c.BorderColor != nil {
			bc = *c.BorderColor
		}
		r.StrokeRoundRect(rect, rad, c.BorderWidth, bc)
	}

	if c.ChildWidget != nil {
		c.ChildWidget.Paint(r, selfOrigin, theme)
	}
}

func (c *Card) Children() []Widget {
	if c.ChildWidget == nil {
		return nil
	}
	return []Widget{c.ChildWidget}
}

func (c *Card) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }

type FlexItem struct {
	Widget Widget
	Flex   float64
	Tight  bool
}

func Fixed(w Widget) FlexItem {
	return FlexItem{Widget: w}
}

func Expand(w Widget, flex float64) FlexItem {
	if flex <= 0 {
		flex = 1
	}
	return FlexItem{Widget: w, Flex: flex, Tight: true}
}

type Flex struct {
	layout.FlexBox
	items    []FlexItem
	children []Widget
}

func NewRow(spacing float64, items ...FlexItem) *Flex {
	return newFlex(layout.Horizontal, spacing, items...)
}

func NewColumn(spacing float64, items ...FlexItem) *Flex {
	return newFlex(layout.Vertical, spacing, items...)
}

func newFlex(dir layout.Axis, spacing float64, items ...FlexItem) *Flex {
	f := &Flex{
		FlexBox: layout.FlexBox{
			Direction:          dir,
			MainAxisAlignment:  layout.MainAxisStart,
			MainAxisSize:       layout.MainAxisMax,
			CrossAxisAlignment: layout.CrossAxisCenter,
			Spacing:            spacing,
		},
	}
	f.SetItems(items...)
	return f
}

func (f *Flex) SetItems(items ...FlexItem) {
	f.items = items
	f.children = f.children[:0]
	f.FlexBox.Children = f.FlexBox.Children[:0]
	for _, it := range items {
		if it.Widget == nil {
			continue
		}
		f.children = append(f.children, it.Widget)
		fit := layout.FlexLoose
		if it.Tight {
			fit = layout.FlexTight
		}
		f.FlexBox.Children = append(f.FlexBox.Children, layout.FlexChild{
			Box:  it.Widget,
			Flex: it.Flex,
			Fit:  fit,
		})
	}
}

func (f *Flex) Paint(r render.Renderer, origin geometry.Offset, theme Theme) {
	selfOrigin := origin.Add(f.Offset())
	for _, ch := range f.children {
		ch.Paint(r, selfOrigin, theme)
	}
}

func (f *Flex) Children() []Widget {
	return f.children
}

func (f *Flex) HandlePointer(ev *event.PointerEvent, local geometry.Offset) bool { return false }
