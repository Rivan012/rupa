package geometry

import (
	"math"
	"testing"
)

func TestRectOperations(t *testing.T) {
	r1 := RectFromLTWH(10, 20, 100, 50)
	if r1.Width() != 100 || r1.Height() != 50 {
		t.Fatalf("unexpected dimensions: %v", r1.Size())
	}
	if !r1.Contains(Pt(10, 20)) {
		t.Fatal("expected top-left to be inside")
	}
	if r1.Contains(Pt(110, 70)) {
		t.Fatal("expected bottom-right boundary to be half-open outside")
	}

	r2 := RectFromLTWH(60, 40, 80, 60)
	if !r1.Overlaps(r2) {
		t.Fatal("expected overlap")
	}
	inter := r1.Intersect(r2)
	if inter != RectFromLTRB(60, 40, 110, 70) {
		t.Fatalf("unexpected intersection: %v", inter)
	}
}

func TestRRectHitTestAndRadiiScaling(t *testing.T) {
	rr := RRectFromRectAndRadius(RectFromLTWH(0, 0, 100, 100), CircularRadius(80))
	scaled := rr.ScaleRadii()
	if math.Abs(scaled.TopLeft.X-50) > 1e-9 {
		t.Fatalf("expected radius scaled to 50, got %v", scaled.TopLeft.X)
	}
	if scaled.Contains(Pt(5, 5)) {
		t.Fatal("expected outer corner point (5, 5) to be outside circle")
	}
	if !scaled.Contains(Pt(50, 50)) {
		t.Fatal("expected center point to be inside")
	}
}

func TestMatrixTransformAndInvert(t *testing.T) {
	m := IdentityMatrix().Translate(10, 20).Scale(2, 3)
	p := m.TransformPoint(Pt(5, 4))
	if math.Abs(p.X-20) > 1e-9 || math.Abs(p.Y-32) > 1e-9 {
		t.Fatalf("unexpected transformed point: %v", p)
	}

	inv, ok := m.Invert()
	if !ok {
		t.Fatal("expected invertible matrix")
	}
	back := inv.TransformPoint(p)
	if math.Abs(back.X-5) > 1e-9 || math.Abs(back.Y-4) > 1e-9 {
		t.Fatalf("unexpected inverse point: %v", back)
	}
}
