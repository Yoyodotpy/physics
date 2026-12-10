package main

import (
	"image/color"
	"math/rand/v2"

	"github.com/gogpu/gg"
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/gmath"
)

type screen struct {
	canvas  *ggcanvas.Canvas
	context *gg.Context
	app     *gogpu.App
	width   int
	height  int
}

func init_screen(app *gogpu.App, w int, h int) *screen {
	return &screen{
		width:  w,
		height: h,
		app:    app,
	}
}

func (scr *screen) start_frame(dc *gogpu.Context) {
	if scr.canvas == nil {
		var err error
		scr.canvas, err = ggcanvas.New(app.GPUContextProvider(), scr.width, scr.height)
		checkerr(err)
	}
	scr.context = scr.canvas.Context()
	dc.ClearColor(gmath.Black)
	scr.context.SetRGB(0, 0, 0)
	scr.context.Clear()
}

func (scr *screen) end_frame(dc *gogpu.Context) {
	scr.canvas.RenderTo(dc.AsTextureDrawer())
}

func (scr *screen) draw_triangle(vertices [3]vector, clr color.Color) {
	scr.context.SetColor(clr)
	scr.context.MoveTo(vertices[0].x, vertices[0].y)
	scr.context.LineTo(vertices[1].x, vertices[1].y)
	scr.context.LineTo(vertices[2].x, vertices[2].y)
	scr.context.ClosePath()
	scr.context.Fill()
}

func random_clr() color.Color {
	cols := []uint8{
		uint8(rand.IntN(50) + 200),
		uint8(rand.IntN(50) + 50),
		uint8(rand.IntN(50) + 50),
	}
	rand.Shuffle(3, func(i, j int) {
		cols[i], cols[j] = cols[j], cols[i]
	})
	return color.RGBA{
		R: cols[0],
		G: cols[1],
		B: cols[2],
		A: 255,
	}
}
