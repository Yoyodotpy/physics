package main

import (
	"github.com/gogpu/gogpu"
)

var app *gogpu.App
var main_screen *screen

const (
	width  = 800
	height = 600
)

func main() {
	app = gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("Physics Simulator").
		WithSize(width, height).
		WithContinuousRender(true))
	main_screen = init_screen(app, width, height)

	app.OnDraw(draw)
	app.Run()
}

func checkerr(err error) {
	if err != nil {
		panic(err)
	}
}
