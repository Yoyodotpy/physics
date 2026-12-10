package main

import (
	"image/color"
	"math"
)

type RigidBody struct {
	points []vector
	pos    vector
	clr    color.Color
}

func create_RigidBody(points []vector, pos vector) RigidBody {
	return RigidBody{
		points: points,
		pos:    pos,
		clr:    random_clr(),
	}
}

func create_regular_RigidBody(n int, r float64, pos vector) RigidBody {
	base := vector{float64(r), 0}
	rad := (2 * math.Pi) / float64(n)
	points := []vector{}
	for i := range n {
		points = append(points, base.rotate(float64(i)*rad))
	}
	return create_RigidBody(points, pos)
}

func (r RigidBody) get_global_points() []vector {
	points := []vector{}
	for i := range r.points {
		p := vector{
			x: r.points[i].x + r.pos.x,
			y: r.points[i].y + r.pos.y,
		}
		points = append(points, p)
	}
	return points
}

func (r RigidBody) draw(scr screen) {
	scr.context.SetColor(r.clr)
	points := r.get_global_points()
	scr.context.MoveTo(points[0].x, points[0].y)
	for i := range len(points) {
		scr.context.LineTo(points[i].x, points[i].y)
	}
	scr.context.ClosePath()
	scr.context.Fill()
}
