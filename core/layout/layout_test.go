package layout

import (
	"math"
	"testing"

	"github.com/Rivan012/rupa/core/geometry"
)

func TestPaddingAndAlignLayout(t *testing.T) {
	leaf := NewFixedBox(80, 40)
	padded := NewPaddingBox(geometry.InsetsSymmetric(10, 5), leaf)
	centered := NewCenterBox(padded)

	size := centered.Layout(LooseConstraints(geometry.Sz(200, 100)))
	if size != geometry.Sz(200, 100) {
		t.Fatalf("expected centered container 200x100, got %v", size)
	}
	if padded.Size() != geometry.Sz(100, 50) {
		t.Fatalf("expected padded size 100x50, got %v", padded.Size())
	}
	if padded.Offset() != geometry.Pt(50, 25) {
		t.Fatalf("expected padded offset (50, 25), got %v", padded.Offset())
	}
	if leaf.Offset() != geometry.Pt(10, 5) {
		t.Fatalf("expected leaf offset (10, 5), got %v", leaf.Offset())
	}
}

func TestFlexRowDistribution(t *testing.T) {
	c0 := NewFixedBox(50, 30)
	c1 := NewFixedBox(0, 40)
	c2 := NewFixedBox(0, 20)

	row := NewRow(
		Inflexible(c0),
		Expanded(c1, 1),
		Expanded(c2, 2),
	)
	row.Spacing = 10

	size := row.Layout(LooseConstraints(geometry.Sz(300, 100)))
	if size != geometry.Sz(300, 40) {
		t.Fatalf("expected row size 300x40, got %v", size)
	}

	if math.Abs(c1.Size().Width-(230.0/3.0)) > 1e-9 {
		t.Fatalf("unexpected c1 width: %v", c1.Size().Width)
	}
	if math.Abs(c2.Size().Width-(460.0/3.0)) > 1e-9 {
		t.Fatalf("unexpected c2 width: %v", c2.Size().Width)
	}
	if math.Abs(c2.Offset().X+c2.Size().Width-300.0) > 1e-9 {
		t.Fatalf("expected c2 right edge at 300, got %v", c2.Offset().X+c2.Size().Width)
	}
}

func TestStackPositionedLayout(t *testing.T) {
	bg := NewFixedBox(200, 120)
	badge := NewFixedBox(24, 24)
	bar := NewFixedBox(0, 0)

	stack := NewStackBox(
		Unpositioned(bg),
		PositionedLTRB(badge, Opt(12), Opt(8), OptionalFloat{}, OptionalFloat{}),
		StackChild{Box: bar, Left: Opt(10), Right: Opt(10), Bottom: Opt(6), Height: Opt(16)},
	)

	size := stack.Layout(LooseConstraints(geometry.Sz(300, 300)))
	if size != geometry.Sz(200, 120) {
		t.Fatalf("expected stack size 200x120, got %v", size)
	}
	if badge.Bounds() != geometry.RectFromLTWH(12, 8, 24, 24) {
		t.Fatalf("unexpected badge bounds: %v", badge.Bounds())
	}
	if bar.Bounds() != geometry.RectFromLTWH(10, 98, 180, 16) {
		t.Fatalf("unexpected bar bounds: %v", bar.Bounds())
	}
}
