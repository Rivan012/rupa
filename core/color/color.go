package color

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var ErrInvalidHexColor = errors.New("color: invalid hex string")

// Color stores straight-alpha sRGB channels normalized to [0, 1].
type Color struct {
	R, G, B, A float64
}

type PremultipliedColor struct {
	R, G, B, A float64
}

func RGBA(r, g, b, a float64) Color {
	return Color{R: r, G: g, B: b, A: a}
}

func RGB(r, g, b float64) Color {
	return Color{R: r, G: g, B: b, A: 1.0}
}

func RGBA8(r, g, b, a uint8) Color {
	return Color{
		R: float64(r) / 255.0,
		G: float64(g) / 255.0,
		B: float64(b) / 255.0,
		A: float64(a) / 255.0,
	}
}

func RGB8(r, g, b uint8) Color {
	return RGBA8(r, g, b, 255)
}

func FromARGB32(argb uint32) Color {
	return RGBA8(
		uint8((argb>>16)&0xFF),
		uint8((argb>>8)&0xFF),
		uint8(argb&0xFF),
		uint8((argb>>24)&0xFF),
	)
}

func FromRGBA32(rgba uint32) Color {
	return RGBA8(
		uint8((rgba>>24)&0xFF),
		uint8((rgba>>16)&0xFF),
		uint8((rgba>>8)&0xFF),
		uint8(rgba&0xFF),
	)
}

// ParseHex parses RGB, RGBA, RRGGBB, or RRGGBBAA strings with an optional leading '#'.
func ParseHex(hex string) (Color, error) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	switch len(s) {
	case 3:
		r, err := parseNibble(s[0])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		g, err := parseNibble(s[1])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		b, err := parseNibble(s[2])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		return RGB8(r, g, b), nil
	case 4:
		r, err := parseNibble(s[0])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		g, err := parseNibble(s[1])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		b, err := parseNibble(s[2])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		a, err := parseNibble(s[3])
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		return RGBA8(r, g, b, a), nil
	case 6:
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		return RGB8(uint8((v>>16)&0xFF), uint8((v>>8)&0xFF), uint8(v&0xFF)), nil
	case 8:
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return Color{}, ErrInvalidHexColor
		}
		return FromRGBA32(uint32(v)), nil
	default:
		return Color{}, ErrInvalidHexColor
	}
}

func MustHex(hex string) Color {
	c, err := ParseHex(hex)
	if err != nil {
		panic(err)
	}
	return c
}

func (c Color) Clamp() Color {
	return Color{
		R: clamp01(c.R),
		G: clamp01(c.G),
		B: clamp01(c.B),
		A: clamp01(c.A),
	}
}

func (c Color) ToRGBA8() (r, g, b, a uint8) {
	cl := c.Clamp()
	return uint8(math.Round(cl.R * 255.0)),
		uint8(math.Round(cl.G * 255.0)),
		uint8(math.Round(cl.B * 255.0)),
		uint8(math.Round(cl.A * 255.0))
}

func (c Color) ToARGB32() uint32 {
	r, g, b, a := c.ToRGBA8()
	return uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

func (c Color) ToRGBA32() uint32 {
	r, g, b, a := c.ToRGBA8()
	return uint32(r)<<24 | uint32(g)<<16 | uint32(b)<<8 | uint32(a)
}

func (c Color) Hex() string {
	r, g, b, a := c.ToRGBA8()
	if a == 255 {
		return fmt.Sprintf("#%02X%02X%02X", r, g, b)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", r, g, b, a)
}

func (c Color) WithAlpha(alpha float64) Color {
	return Color{R: c.R, G: c.G, B: c.B, A: clamp01(alpha)}
}

func (c Color) MultiplyAlpha(factor float64) Color {
	return Color{R: c.R, G: c.G, B: c.B, A: clamp01(c.A * factor)}
}

func (c Color) IsTransparent() bool {
	return c.A <= 0
}

func (c Color) IsOpaque() bool {
	return c.A >= 1
}

func (c Color) Premultiply() PremultipliedColor {
	cl := c.Clamp()
	return PremultipliedColor{
		R: cl.R * cl.A,
		G: cl.G * cl.A,
		B: cl.B * cl.A,
		A: cl.A,
	}
}

func (p PremultipliedColor) Unpremultiply() Color {
	if p.A <= 0 {
		return Transparent
	}
	invA := 1.0 / p.A
	return Color{
		R: clamp01(p.R * invA),
		G: clamp01(p.G * invA),
		B: clamp01(p.B * invA),
		A: clamp01(p.A),
	}
}

// AlphaBlend composites fg over bg using Porter-Duff Source Over.
func AlphaBlend(fg, bg Color) Color {
	pf := fg.Premultiply()
	pb := bg.Premultiply()
	invFgA := 1.0 - pf.A
	out := PremultipliedColor{
		R: pf.R + pb.R*invFgA,
		G: pf.G + pb.G*invFgA,
		B: pf.B + pb.B*invFgA,
		A: pf.A + pb.A*invFgA,
	}
	return out.Unpremultiply()
}

// Lerp interpolates in premultiplied space so fading to Transparent does not darken through black.
func Lerp(a, b Color, t float64) Color {
	pa := a.Premultiply()
	pb := b.Premultiply()
	out := PremultipliedColor{
		R: pa.R + (pb.R-pa.R)*t,
		G: pa.G + (pb.G-pa.G)*t,
		B: pa.B + (pb.B-pa.B)*t,
		A: pa.A + (pb.A-pa.A)*t,
	}
	return out.Unpremultiply()
}

func (c Color) ToLinear() (r, g, b, a float64) {
	cl := c.Clamp()
	return srgbToLinear(cl.R), srgbToLinear(cl.G), srgbToLinear(cl.B), cl.A
}

func FromLinear(r, g, b, a float64) Color {
	return Color{
		R: linearToSRGB(clamp01(r)),
		G: linearToSRGB(clamp01(g)),
		B: linearToSRGB(clamp01(b)),
		A: clamp01(a),
	}
}

func LerpLinear(a, b Color, t float64) Color {
	ar, ag, ab, aa := a.ToLinear()
	br, bg, bb, ba := b.ToLinear()

	par, pag, pab := ar*aa, ag*aa, ab*aa
	pbr, pbg, pbb := br*ba, bg*ba, bb*ba

	oa := aa + (ba-aa)*t
	if oa <= 0 {
		return Transparent
	}
	invA := 1.0 / oa
	or := (par + (pbr-par)*t) * invA
	og := (pag + (pbg-pag)*t) * invA
	ob := (pab + (pbb-pab)*t) * invA
	return FromLinear(or, og, ob, oa)
}

// RelativeLuminance computes WCAG 2.1 luminance in [0, 1].
func (c Color) RelativeLuminance() float64 {
	r, g, b, _ := c.ToLinear()
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func ContrastRatio(a, b Color) float64 {
	l1 := a.RelativeLuminance()
	l2 := b.RelativeLuminance()
	hi := math.Max(l1, l2)
	lo := math.Min(l1, l2)
	return (hi + 0.05) / (lo + 0.05)
}

func (c Color) String() string {
	r, g, b, a := c.ToRGBA8()
	return fmt.Sprintf("RGBA(%d, %d, %d, %d)", r, g, b, a)
}

func parseNibble(ch byte) (uint8, error) {
	v, err := strconv.ParseUint(string(ch), 16, 8)
	if err != nil {
		return 0, err
	}
	n := uint8(v)
	return n<<4 | n, nil
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func srgbToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func linearToSRGB(c float64) float64 {
	if c <= 0.0031308 {
		return c * 12.92
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}
