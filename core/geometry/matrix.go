package geometry

import "math"

// Matrix3 stores a 3x3 row-major matrix for 2D affine and projective transforms.
type Matrix3 [9]float64

func IdentityMatrix() Matrix3 {
	return Matrix3{
		1, 0, 0,
		0, 1, 0,
		0, 0, 1,
	}
}

func TranslationMatrix(dx, dy float64) Matrix3 {
	return Matrix3{
		1, 0, dx,
		0, 1, dy,
		0, 0, 1,
	}
}

func ScaleMatrix(sx, sy float64) Matrix3 {
	return Matrix3{
		sx, 0, 0,
		0, sy, 0,
		0, 0, 1,
	}
}

func RotationMatrix(radians float64) Matrix3 {
	s, c := math.Sincos(radians)
	return Matrix3{
		c, -s, 0,
		s, c, 0,
		0, 0, 1,
	}
}

func SkewMatrix(kx, ky float64) Matrix3 {
	return Matrix3{
		1, math.Tan(kx), 0,
		math.Tan(ky), 1, 0,
		0, 0, 1,
	}
}

func (m Matrix3) IsIdentity() bool {
	return m == IdentityMatrix()
}

func (m Matrix3) Multiply(o Matrix3) Matrix3 {
	return Matrix3{
		m[0]*o[0] + m[1]*o[3] + m[2]*o[6],
		m[0]*o[1] + m[1]*o[4] + m[2]*o[7],
		m[0]*o[2] + m[1]*o[5] + m[2]*o[8],

		m[3]*o[0] + m[4]*o[3] + m[5]*o[6],
		m[3]*o[1] + m[4]*o[4] + m[5]*o[7],
		m[3]*o[2] + m[4]*o[5] + m[5]*o[8],

		m[6]*o[0] + m[7]*o[3] + m[8]*o[6],
		m[6]*o[1] + m[7]*o[4] + m[8]*o[7],
		m[6]*o[2] + m[7]*o[5] + m[8]*o[8],
	}
}

func (m Matrix3) Translate(dx, dy float64) Matrix3 {
	return m.Multiply(TranslationMatrix(dx, dy))
}

func (m Matrix3) Scale(sx, sy float64) Matrix3 {
	return m.Multiply(ScaleMatrix(sx, sy))
}

func (m Matrix3) Rotate(radians float64) Matrix3 {
	return m.Multiply(RotationMatrix(radians))
}

func (m Matrix3) TransformPoint(p Offset) Offset {
	x := m[0]*p.X + m[1]*p.Y + m[2]
	y := m[3]*p.X + m[4]*p.Y + m[5]
	w := m[6]*p.X + m[7]*p.Y + m[8]
	if w != 1 && w != 0 {
		invW := 1.0 / w
		return Offset{X: x * invW, Y: y * invW}
	}
	return Offset{X: x, Y: y}
}

// TransformRect returns the axis-aligned bounding box of the four transformed corners.
func (m Matrix3) TransformRect(r Rect) Rect {
	p0 := m.TransformPoint(r.TopLeft())
	p1 := m.TransformPoint(r.TopRight())
	p2 := m.TransformPoint(r.BottomRight())
	p3 := m.TransformPoint(r.BottomLeft())

	minX := math.Min(math.Min(p0.X, p1.X), math.Min(p2.X, p3.X))
	maxX := math.Max(math.Max(p0.X, p1.X), math.Max(p2.X, p3.X))
	minY := math.Min(math.Min(p0.Y, p1.Y), math.Min(p2.Y, p3.Y))
	maxY := math.Max(math.Max(p0.Y, p1.Y), math.Max(p2.Y, p3.Y))

	return Rect{Left: minX, Top: minY, Right: maxX, Bottom: maxY}
}

func (m Matrix3) Determinant() float64 {
	return m[0]*(m[4]*m[8]-m[5]*m[7]) -
		m[1]*(m[3]*m[8]-m[5]*m[6]) +
		m[2]*(m[3]*m[7]-m[4]*m[6])
}

func (m Matrix3) Invert() (Matrix3, bool) {
	det := m.Determinant()
	if math.Abs(det) < 1e-12 || math.IsNaN(det) || math.IsInf(det, 0) {
		return Matrix3{}, false
	}
	invDet := 1.0 / det
	return Matrix3{
		(m[4]*m[8] - m[5]*m[7]) * invDet,
		(m[2]*m[7] - m[1]*m[8]) * invDet,
		(m[1]*m[5] - m[2]*m[4]) * invDet,

		(m[5]*m[6] - m[3]*m[8]) * invDet,
		(m[0]*m[8] - m[2]*m[6]) * invDet,
		(m[2]*m[3] - m[0]*m[5]) * invDet,

		(m[3]*m[7] - m[4]*m[6]) * invDet,
		(m[1]*m[6] - m[0]*m[7]) * invDet,
		(m[0]*m[4] - m[1]*m[3]) * invDet,
	}, true
}
