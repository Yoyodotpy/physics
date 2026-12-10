package main

import "math"

const DegToRad = math.Pi / 180

type vector struct {
	x float64
	y float64
}

func (v1 vector) add(v2 vector) vector {
	return vector{
		v1.x + v2.x,
		v1.y + v2.y,
	}
}

func (v1 vector) sub(v2 vector) vector {
	return vector{
		v1.x - v2.x,
		v1.y - v2.y,
	}
}

func (v vector) scale(a float64) vector {
	return vector{
		a * v.x,
		a * v.y,
	}
}

func (v1 vector) dot(v2 vector) float64 {
	return (v1.x * v2.x) + (v1.y * v2.y)
}

func (v vector) length() float64 {
	return math.Sqrt(v.len_sqr())
}

func (v vector) len_sqr() float64 {
	return v.dot(v)
}

func (v vector) normalize() vector {
	ZERO := vector{0, 0}
	if v == ZERO {
		return ZERO
	}

	l := v.length()
	return vector{
		v.x / l,
		v.y / l,
	}
}

func (v vector) neg() vector {
	return v.scale(-1)
}

func (v1 vector) distance(v2 vector) float64 {
	v := v1.sub(v2)
	return v.length()
}
func (v1 vector) dist_sqr(v2 vector) float64 {
	v := v1.sub(v2)
	return v.len_sqr()
}

func (v1 vector) cross(v2 vector) float64 {
	return (v1.x * v2.y) - (v1.y * v2.x)
}

func (v vector) perp() vector {
	return vector{-v.y, v.x}
}

func (v vector) rotate(rad float64) vector {
	sin, cos := math.Sincos(rad)
	x := (v.x * cos) - (v.y * sin)
	y := (v.x * sin) + (v.y * cos)
	return vector{x, y}
}

func (v vector) rotate_degree(deg float64) vector {
	return v.rotate(DegToRad * deg)
}
