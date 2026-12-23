package main

type body interface {
	is_body()
	predict(h float64)
	update_vel(h float64)
	draw(scr screen)
}

var World []body
var Gravity = vector{0, 980}

func step_physics(delta float64, substeps int) {
	h := delta / float64(substeps)
	for range substeps {
		for _, b := range World {
			b.predict(h)
		}
		solve_constraints(World, h)
		for _, b := range World {
			b.update_vel(h)
		}
	}
}

func solve_constraints(w []body, h float64) []body {
	return w
}

func draw_world(w []body, scr screen) {
	for _, b := range w {
		b.draw(scr)
	}
}
