package main

import (
	"math/rand/v2"
	"reflect"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/gmath"
)

var body = RigidBody{}

func draw(dc *gogpu.Context) {
	if reflect.DeepEqual(body, RigidBody{}) {
		body = create_regular_RigidBody(rand.IntN(4)+3, float64(rand.IntN(50)+20), vector{300, 400})
	}

	main_screen.start_frame(dc)

	dc.ClearColor(gmath.Black)
	body.draw(*main_screen)

	main_screen.end_frame(dc)
}
