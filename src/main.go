package main

import (
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/gmath"
)

var color uint32 = 0

func main() {
	app := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("GoGPU Minimal Test").
		WithSize(800, 600))

	go tick_color()

	app.OnDraw(func(dc *gogpu.Context) {
		dc.ClearColor(gmath.Black)
		dc.DrawTriangleColor(gmath.Hex(color))
	})

	app.Run()
}

func tick_color() {
	for {
		color++
	}
}
