package main

import (
	"math/rand/v2"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/gmath"
)

func draw(dc *gogpu.Context) {
	if len(World) == 0 {
		for range 5 {
			World = append(World, create_regular_RigidBody(
				rand.IntN(6)+3,
				float64(rand.IntN(50)+20),
				vector{
					float64(rand.IntN(800)),
					float64(rand.IntN(600)),
				},
			))
		}
	}

	main_screen.start_frame(dc)

	dc.ClearColor(gmath.Black)

	draw_world(World, *main_screen)

	main_screen.end_frame(dc)
}
