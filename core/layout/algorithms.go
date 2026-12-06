package layout

import (
	"math"

	"github.com/Rivan012/rupa/core/geometry"
)

type ConstrainedBox struct {
	BaseBox
	Additional BoxConstraints
	Child      Box
}

func NewConstrainedBox(additional BoxConstraints, child Box) *ConstrainedBox {
	return &ConstrainedBox{Additional: additional, Child: child}
}

func (b *ConstrainedBox) Layout(constraints BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	enforced := b.Additional.Enforce(norm)
	if b.Child == nil {
		return b.SetLayoutResult(norm, enforced.Smallest())
	}
	childSize := b.Child.Layout(enforced)
	b.Child.SetOffset(geometry.ZeroOffset)
	return b.SetLayoutResult(norm, childSize)
}

type PaddingBox struct {
	BaseBox
	Padding geometry.EdgeInsets
	Child   Box
}

func NewPaddingBox(padding geometry.EdgeInsets, child Box) *PaddingBox {
	return &PaddingBox{Padding: padding, Child: child}
}

func (p *PaddingBox) Layout(constraints BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	pad := p.Padding.ClampNonNegative()
	if p.Child == nil {
		return p.SetLayoutResult(norm, pad.CollapsedSize())
	}
	inner := norm.Deflate(pad)
	childSize := p.Child.Layout(inner)
	p.Child.SetOffset(pad.TopLeft())
	return p.SetLayoutResult(norm, pad.InflateSize(childSize))
}

type AlignBox struct {
	BaseBox
	Alignment    Alignment
	WidthFactor  float64
	HeightFactor float64
	Child        Box
}

func NewAlignBox(alignment Alignment, child Box) *AlignBox {
	return &AlignBox{Alignment: alignment, Child: child}
}

func NewCenterBox(child Box) *AlignBox {
	return &AlignBox{Alignment: AlignCenter, Child: child}
}

func (a *AlignBox) Layout(constraints BoxConstraints) geometry.Size {
	norm := constraints.Normalize()
	shrinkW := !norm.HasBoundedWidth() || a.WidthFactor > 0
	shrinkH := !norm.HasBoundedHeight() || a.HeightFactor > 0

	if a.Child == nil {
		w := norm.MaxWidth
		if shrinkW {
			w = 0
		}
		h := norm.MaxHeight
		if shrinkH {
			h = 0
		}
		return a.SetLayoutResult(norm, geometry.Sz(w, h))
	}

	childSize := a.Child.Layout(norm.Loosen())

	w := norm.MaxWidth
	if shrinkW {
		factor := 1.0
		if a.WidthFactor > 0 {
			factor = a.WidthFactor
		}
		w = childSize.Width * factor
	}

	h := norm.MaxHeight
	if shrinkH {
		factor := 1.0
		if a.HeightFactor > 0 {
			factor = a.HeightFactor
		}
		h = childSize.Height * factor
	}

	selfSize := a.SetLayoutResult(norm, geometry.Sz(w, h))
	a.Child.SetOffset(a.Alignment.ComputeOffset(selfSize, childSize))
	return selfSize
}

type OptionalFloat struct {
	Value float64
	Valid bool
}

func Opt(value float64) OptionalFloat {
	return OptionalFloat{Value: value, Valid: true}
}

type StackChild struct {
	Box    Box
	Left   OptionalFloat
	Top    OptionalFloat
	Right  OptionalFloat
	Bottom OptionalFloat
	Width  OptionalFloat
	Height OptionalFloat
}

func Unpositioned(box Box) StackChild {
	return StackChild{Box: box}
}

func PositionedLTRB(box Box, left, top, right, bottom OptionalFloat) StackChild {
	return StackChild{
		Box:    box,
		Left:   left,
		Top:    top,
		Right:  right,
		Bottom: bottom,
	}
}

func PositionedFill(box Box) StackChild {
	return StackChild{
		Box:    box,
		Left:   Opt(0),
		Top:    Opt(0),
		Right:  Opt(0),
		Bottom: Opt(0),
	}
}

func (s StackChild) IsPositioned() bool {
	return s.Left.Valid || s.Top.Valid || s.Right.Valid || s.Bottom.Valid ||
		s.Width.Valid || s.Height.Valid
}

type StackBox struct {
	BaseBox
	Alignment Alignment
	Fit       StackFit
	Children  []StackChild
}

func NewStackBox(children ...StackChild) *StackBox {
	return &StackBox{
		Alignment: AlignTopLeft,
		Fit:       StackLoose,
		Children:  children,
	}
}

func (s *StackBox) Layout(constraints BoxConstraints) geometry.Size {
	norm := constraints.Normalize()

	var nonPosConstraints BoxConstraints
	if s.Fit == StackExpand && norm.HasBoundedWidth() && norm.HasBoundedHeight() {
		nonPosConstraints = TightConstraints(norm.Biggest())
	} else {
		nonPosConstraints = norm.Loosen()
	}

	hasNonPos := false
	maxW := norm.MinWidth
	maxH := norm.MinHeight

	for _, child := range s.Children {
		if child.Box == nil || child.IsPositioned() {
			continue
		}
		hasNonPos = true
		cs := child.Box.Layout(nonPosConstraints)
		if cs.Width > maxW {
			maxW = cs.Width
		}
		if cs.Height > maxH {
			maxH = cs.Height
		}
	}

	var selfSize geometry.Size
	if hasNonPos {
		selfSize = s.SetLayoutResult(norm, geometry.Sz(maxW, maxH))
	} else if norm.HasBoundedWidth() && norm.HasBoundedHeight() {
		selfSize = s.SetLayoutResult(norm, norm.Biggest())
	} else {
		selfSize = s.SetLayoutResult(norm, norm.Smallest())
	}

	for _, child := range s.Children {
		if child.Box == nil {
			continue
		}
		if !child.IsPositioned() {
			child.Box.SetOffset(s.Alignment.ComputeOffset(selfSize, child.Box.Size()))
			continue
		}

		minW, maxCW := resolveAxisBounds(child.Left, child.Right, child.Width, selfSize.Width)
		minH, maxCH := resolveAxisBounds(child.Top, child.Bottom, child.Height, selfSize.Height)
		cs := child.Box.Layout(NewConstraints(minW, maxCW, minH, maxCH))

		x := resolveAxisOffset(child.Left, child.Right, selfSize.Width, cs.Width, s.Alignment.X)
		y := resolveAxisOffset(child.Top, child.Bottom, selfSize.Height, cs.Height, s.Alignment.Y)
		child.Box.SetOffset(geometry.Pt(x, y))
	}

	return selfSize
}

func resolveAxisBounds(start, end, fixed OptionalFloat, containerExtent float64) (lo, hi float64) {
	switch {
	case start.Valid && end.Valid:
		span := math.Max(0, containerExtent-start.Value-end.Value)
		return span, span
	case fixed.Valid:
		span := math.Max(0, fixed.Value)
		return span, span
	default:
		return 0, math.Max(0, containerExtent)
	}
}

func resolveAxisOffset(start, end OptionalFloat, containerExtent, childExtent, alignAxis float64) float64 {
	switch {
	case start.Valid:
		return start.Value
	case end.Valid:
		return containerExtent - end.Value - childExtent
	default:
		return (containerExtent - childExtent) * (alignAxis + 1.0) / 2.0
	}
}

type FlexChild struct {
	Box  Box
	Flex float64
	Fit  FlexFit
}

func Inflexible(box Box) FlexChild {
	return FlexChild{Box: box, Flex: 0}
}

func Expanded(box Box, flex float64) FlexChild {
	if flex <= 0 {
		flex = 1
	}
	return FlexChild{Box: box, Flex: flex, Fit: FlexTight}
}

func Flexible(box Box, flex float64) FlexChild {
	if flex <= 0 {
		flex = 1
	}
	return FlexChild{Box: box, Flex: flex, Fit: FlexLoose}
}

type FlexBox struct {
	BaseBox
	Direction          Axis
	MainAxisAlignment  MainAxisAlignment
	MainAxisSize       MainAxisSize
	CrossAxisAlignment CrossAxisAlignment
	Spacing            float64
	Children           []FlexChild
}

func NewRow(children ...FlexChild) *FlexBox {
	return &FlexBox{
		Direction:          Horizontal,
		MainAxisAlignment:  MainAxisStart,
		MainAxisSize:       MainAxisMax,
		CrossAxisAlignment: CrossAxisCenter,
		Children:           children,
	}
}

func NewColumn(children ...FlexChild) *FlexBox {
	return &FlexBox{
		Direction:          Vertical,
		MainAxisAlignment:  MainAxisStart,
		MainAxisSize:       MainAxisMax,
		CrossAxisAlignment: CrossAxisCenter,
		Children:           children,
	}
}

func (f *FlexBox) Layout(constraints BoxConstraints) geometry.Size {
	norm := constraints.Normalize()

	active := make([]FlexChild, 0, len(f.Children))
	for _, ch := range f.Children {
		if ch.Box != nil {
			active = append(active, ch)
		}
	}

	minMain, maxMain := f.mainBounds(norm)
	minCross, maxCross := f.crossBounds(norm)

	gap := math.Max(0, f.Spacing)
	totalSpacing := 0.0
	if len(active) > 1 {
		totalSpacing = gap * float64(len(active)-1)
	}

	childMinCross := 0.0
	if f.CrossAxisAlignment == CrossAxisStretch && !math.IsInf(maxCross, 1) {
		childMinCross = maxCross
	}

	allocatedMain := 0.0
	crossExtent := 0.0
	totalFlex := 0.0

	for _, ch := range active {
		if ch.Flex > 0 {
			totalFlex += ch.Flex
			continue
		}
		cs := ch.Box.Layout(f.makeChildConstraints(0, math.Inf(1), childMinCross, maxCross))
		allocatedMain += f.mainSize(cs)
		if c := f.crossSize(cs); c > crossExtent {
			crossExtent = c
		}
	}

	if totalFlex > 0 {
		boundedMain := !math.IsInf(maxMain, 1)
		freeSpace := 0.0
		if boundedMain {
			freeSpace = math.Max(0, maxMain-allocatedMain-totalSpacing)
		}
		spacePerFlex := freeSpace / totalFlex

		for _, ch := range active {
			if ch.Flex <= 0 {
				continue
			}
			var childMinMain, childMaxMain float64
			if boundedMain {
				childMaxMain = spacePerFlex * ch.Flex
				if ch.Fit == FlexTight {
					childMinMain = childMaxMain
				}
			} else if ch.Fit == FlexLoose {
				childMaxMain = math.Inf(1)
			}

			cs := ch.Box.Layout(f.makeChildConstraints(childMinMain, childMaxMain, childMinCross, maxCross))
			allocatedMain += f.mainSize(cs)
			if c := f.crossSize(cs); c > crossExtent {
				crossExtent = c
			}
		}
	}

	occupiedMain := allocatedMain + totalSpacing
	idealMain := occupiedMain
	if f.MainAxisSize == MainAxisMax && !math.IsInf(maxMain, 1) {
		idealMain = math.Max(idealMain, maxMain)
	}

	actualMain := clampBound(idealMain, minMain, maxMain)
	actualCross := clampBound(crossExtent, minCross, maxCross)
	selfSize := f.SetLayoutResult(norm, f.packSize(actualMain, actualCross))

	remaining := math.Max(0, actualMain-occupiedMain)
	leading, extraBetween := distributeSpace(f.MainAxisAlignment, remaining, len(active))

	cursor := leading
	for _, ch := range active {
		cs := ch.Box.Size()
		cm := f.mainSize(cs)
		cc := f.crossSize(cs)
		crossOff := computeCrossOffset(f.CrossAxisAlignment, actualCross, cc)
		ch.Box.SetOffset(f.packOffset(cursor, crossOff))
		cursor += cm + gap + extraBetween
	}

	return selfSize
}

func (f *FlexBox) mainBounds(c BoxConstraints) (lo, hi float64) {
	if f.Direction == Horizontal {
		return c.MinWidth, c.MaxWidth
	}
	return c.MinHeight, c.MaxHeight
}

func (f *FlexBox) crossBounds(c BoxConstraints) (lo, hi float64) {
	if f.Direction == Horizontal {
		return c.MinHeight, c.MaxHeight
	}
	return c.MinWidth, c.MaxWidth
}

func (f *FlexBox) mainSize(s geometry.Size) float64 {
	if f.Direction == Horizontal {
		return s.Width
	}
	return s.Height
}

func (f *FlexBox) crossSize(s geometry.Size) float64 {
	if f.Direction == Horizontal {
		return s.Height
	}
	return s.Width
}

func (f *FlexBox) makeChildConstraints(minMain, maxMain, minCross, maxCross float64) BoxConstraints {
	if f.Direction == Horizontal {
		return NewConstraints(minMain, maxMain, minCross, maxCross)
	}
	return NewConstraints(minCross, maxCross, minMain, maxMain)
}

func (f *FlexBox) packSize(main, cross float64) geometry.Size {
	if f.Direction == Horizontal {
		return geometry.Sz(main, cross)
	}
	return geometry.Sz(cross, main)
}

func (f *FlexBox) packOffset(main, cross float64) geometry.Offset {
	if f.Direction == Horizontal {
		return geometry.Pt(main, cross)
	}
	return geometry.Pt(cross, main)
}

func distributeSpace(align MainAxisAlignment, remaining float64, count int) (leading, between float64) {
	switch align {
	case MainAxisEnd:
		return remaining, 0
	case MainAxisCenter:
		return remaining / 2.0, 0
	case MainAxisSpaceBetween:
		if count > 1 {
			return 0, remaining / float64(count-1)
		}
		return 0, 0
	case MainAxisSpaceAround:
		if count > 0 {
			unit := remaining / float64(count)
			return unit / 2.0, unit
		}
		return 0, 0
	case MainAxisSpaceEvenly:
		if count > 0 {
			unit := remaining / float64(count+1)
			return unit, unit
		}
		return 0, 0
	default:
		return 0, 0
	}
}

func computeCrossOffset(align CrossAxisAlignment, containerCross, childCross float64) float64 {
	switch align {
	case CrossAxisEnd:
		return containerCross - childCross
	case CrossAxisCenter:
		return (containerCross - childCross) / 2.0
	default:
		return 0
	}
}
