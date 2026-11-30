package main

import (
	"fmt"

	"github.com/fogleman/gg"
)

func main() {
	const W, H = 1024, 600
	const R = 220.0
	dc := gg.NewContext(W, H)

	dc.SetRGB(0.1, 0.1, 0.1)
	dc.Clear()

	circles := []struct{ cx, cy float64 }{
		{180, 300},
		{512, 300},
		{844, 300},
	}

	// left: base circle clip only (reference)
	drawCase(dc, circles[0].cx, circles[0].cy, R, false)

	// middle: push; invert; draw-red; pop; draw-blue (the fix scenario)
	drawCase(dc, circles[1].cx, circles[1].cy, R, true)

	// right: invert without push/pop (reference)
	dc.DrawCircle(circles[2].cx, circles[2].cy, R)
	dc.Clip()
	dc.InvertMask()
	dc.DrawRectangle(0, 0, W, H)
	dc.SetRGB(0.0, 1.0, 1.0)
	dc.Fill()
	dc.ResetClip()

	dc.SetRGB(1, 1, 1)
	if err := dc.LoadFontFace("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", 20); err != nil {
	}
	labels := []struct {
		text string
		x, y float64
	}{
		{"base circle", 130, 560},
		{"push->invert->pop", 390, 560},
		{"invert only", 790, 560},
	}
	for _, l := range labels {
		dc.DrawStringAnchored(l.text, l.x, l.y, 0.5, 0.5)
	}

	fmt.Println("Saving push-invert-pop-fixed.png...")
	dc.SavePNG("push-invert-pop-fixed.png")
}

func drawCase(dc *gg.Context, cx, cy, r float64, pushInvert bool) {
	dc.DrawCircle(cx, cy, r)
	dc.Clip()

	if pushInvert {
		dc.Push()
		dc.InvertMask()
		dc.DrawRectangle(0, 0, float64(dc.Width()), float64(dc.Height()))
		dc.SetRGB(1.0, 0.0, 0.0)
		dc.Fill()
		dc.Pop()
		dc.DrawRectangle(0, 0, float64(dc.Width()), float64(dc.Height()))
		dc.SetRGB(0.0, 0.0, 1.0)
		dc.Fill()
	} else {
		dc.DrawRectangle(0, 0, float64(dc.Width()), float64(dc.Height()))
		dc.SetRGB(0.0, 0.0, 1.0)
		dc.Fill()
	}

	dc.ResetClip()
}
