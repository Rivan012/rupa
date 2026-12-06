package color

import (
	"math"
	"testing"
)

func TestHexRoundTrip(t *testing.T) {
	c, err := ParseHex("#3A7BD5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Hex() != "#3A7BD5" {
		t.Fatalf("expected #3A7BD5, got %s", c.Hex())
	}

	short, err := ParseHex("F80C")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if short.Hex() != "#FF8800CC" {
		t.Fatalf("expected #FF8800CC, got %s", short.Hex())
	}
}

func TestAlphaBlendAndPremultipliedLerp(t *testing.T) {
	fg := RGBA(1, 0, 0, 0.5)
	bg := RGBA(0, 0, 1, 1.0)
	blended := AlphaBlend(fg, bg)
	if math.Abs(blended.R-0.5) > 1e-9 || math.Abs(blended.B-0.5) > 1e-9 || math.Abs(blended.A-1.0) > 1e-9 {
		t.Fatalf("unexpected blend result: %+v", blended)
	}

	mid := Lerp(White, Transparent, 0.5)
	if math.Abs(mid.R-1.0) > 1e-9 || math.Abs(mid.A-0.5) > 1e-9 {
		t.Fatalf("expected white at 0.5 alpha without darkening, got %+v", mid)
	}
}

func TestHSLAndContrast(t *testing.T) {
	orig := RGB8(64, 156, 255)
	round := orig.ToHSL().ToColor()
	r1, g1, b1, _ := orig.ToRGBA8()
	r2, g2, b2, _ := round.ToRGBA8()
	if r1 != r2 || g1 != g2 || b1 != b2 {
		t.Fatalf("HSL roundtrip mismatch: (%d,%d,%d) vs (%d,%d,%d)", r1, g1, b1, r2, g2, b2)
	}

	ratio := ContrastRatio(Black, White)
	if math.Abs(ratio-21.0) > 1e-6 {
		t.Fatalf("expected 21:1 contrast ratio, got %v", ratio)
	}
}
