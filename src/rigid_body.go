package main

import (
	"image/color"
	"math"
)

type RigidBody struct {
	points   []vector
	pos      vector
	clr      color.Color
	rotation float64

	vel    vector
	rotvel float64

	prevpos vector
	prevrot float64
}

func (n *RigidBody) is_body() {}

func create_RigidBody(points []vector, pos vector) *RigidBody {
	return &RigidBody{
		points:   points,
		pos:      pos,
		prevpos:  pos,
		rotation: 0,
		prevrot:  0,
		clr:      random_clr(),
	}
}

func create_regular_RigidBody(n int, r float64, pos vector) *RigidBody {
	base := vector{float64(r), 0}
	rad := (2 * math.Pi) / float64(n)
	points := []vector{}
	for i := range n {
		points = append(points, base.rotate(float64(i)*rad))
	}
	return create_RigidBody(points, pos)
}

func create_rectangular_RigidBody(width, height float64, pos vector) *RigidBody {
	points := []vector{
		vector{-width / 2, -height / 2},
		vector{width / 2, -height / 2},
		vector{width / 2, height / 2},
		vector{-width / 2, height / 2},
	}
	return create_RigidBody(points, pos)
}

func (r *RigidBody) get_global_points() []vector {
	points := make([]vector, len(r.points))
	for i, p := range r.points {
		points[i] = p.rotate(r.rotation).add(r.pos)
	}
	return points
}

func (r *RigidBody) draw(scr screen) {
	scr.context.SetColor(r.clr)
	points := r.get_global_points()
	scr.context.MoveTo(points[0].x, points[0].y)
	for _, p := range points {
		scr.context.LineTo(p.x, p.y)
	}
	scr.context.ClosePath()
	scr.context.Fill()
}

func (r *RigidBody) update_physics() {

}

func (r *RigidBody) predict(h float64)    {}
func (r *RigidBody) update_vel(h float64) {}
