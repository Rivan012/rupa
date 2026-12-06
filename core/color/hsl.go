package color

import "math"

// HSL represents hue in [0, 360) and saturation, lightness, alpha in [0, 1].
type HSL struct {
	H, S, L, A float64
}

// HSV represents hue in [0, 360) and saturation, value, alpha in [0, 1].
type HSV struct {
	H, S, V, A float64
}

func (c Color) ToHSL() HSL {
	cl := c.Clamp()
	hi := math.Max(cl.R, math.Max(cl.G, cl.B))
	lo := math.Min(cl.R, math.Min(cl.G, cl.B))
	d := hi - lo
	l := (hi + lo) / 2.0

	if d == 0 {
		return HSL{H: 0, S: 0, L: l, A: cl.A}
	}

	var s float64
	if l > 0.5 {
		s = d / (2.0 - hi - lo)
	} else {
		s = d / (hi + lo)
	}

	h := computeHue(cl.R, cl.G, cl.B, hi, d)
	return HSL{H: h, S: clamp01(s), L: clamp01(l), A: cl.A}
}

func (h HSL) ToColor() Color {
	hue := wrapHue(h.H)
	s := clamp01(h.S)
	l := clamp01(h.L)
	a := clamp01(h.A)

	if s == 0 {
		return Color{R: l, G: l, B: l, A: a}
	}

	chroma := (1.0 - math.Abs(2.0*l-1.0)) * s
	x := chroma * (1.0 - math.Abs(math.Mod(hue/60.0, 2.0)-1.0))
	m := l - chroma/2.0

	r1, g1, b1 := sextantRGB(hue, chroma, x)
	return Color{
		R: clamp01(r1 + m),
		G: clamp01(g1 + m),
		B: clamp01(b1 + m),
		A: a,
	}
}

func (c Color) ToHSV() HSV {
	cl := c.Clamp()
	hi := math.Max(cl.R, math.Max(cl.G, cl.B))
	lo := math.Min(cl.R, math.Min(cl.G, cl.B))
	d := hi - lo

	var s float64
	if hi > 0 {
		s = d / hi
	}
	if d == 0 {
		return HSV{H: 0, S: 0, V: hi, A: cl.A}
	}

	h := computeHue(cl.R, cl.G, cl.B, hi, d)
	return HSV{H: h, S: clamp01(s), V: clamp01(hi), A: cl.A}
}

func (h HSV) ToColor() Color {
	hue := wrapHue(h.H)
	s := clamp01(h.S)
	v := clamp01(h.V)
	a := clamp01(h.A)

	chroma := v * s
	x := chroma * (1.0 - math.Abs(math.Mod(hue/60.0, 2.0)-1.0))
	m := v - chroma

	r1, g1, b1 := sextantRGB(hue, chroma, x)
	return Color{
		R: clamp01(r1 + m),
		G: clamp01(g1 + m),
		B: clamp01(b1 + m),
		A: a,
	}
}

func (c Color) Lighten(amount float64) Color {
	hsl := c.ToHSL()
	hsl.L = clamp01(hsl.L + amount)
	return hsl.ToColor()
}

func (c Color) Darken(amount float64) Color {
	return c.Lighten(-amount)
}

func (c Color) Saturate(amount float64) Color {
	hsl := c.ToHSL()
	hsl.S = clamp01(hsl.S + amount)
	return hsl.ToColor()
}

func (c Color) Desaturate(amount float64) Color {
	return c.Saturate(-amount)
}

func (c Color) RotateHue(degrees float64) Color {
	hsl := c.ToHSL()
	hsl.H = wrapHue(hsl.H + degrees)
	return hsl.ToColor()
}

func computeHue(r, g, b, hi, d float64) float64 {
	var h float64
	switch hi {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6.0
		}
	case g:
		h = (b-r)/d + 2.0
	default:
		h = (r-g)/d + 4.0
	}
	return wrapHue(h * 60.0)
}

func wrapHue(deg float64) float64 {
	m := math.Mod(deg, 360.0)
	if m < 0 {
		m += 360.0
	}
	return m
}

func sextantRGB(hue, c, x float64) (r, g, b float64) {
	switch {
	case hue < 60:
		return c, x, 0
	case hue < 120:
		return x, c, 0
	case hue < 180:
		return 0, c, x
	case hue < 240:
		return 0, x, c
	case hue < 300:
		return x, 0, c
	default:
		return c, 0, x
	}
}
