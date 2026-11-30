// +build ignore

package main

import (
	"fmt"
	"io/ioutil"
	"log"

	"github.com/fogleman/gg"
)

func main() {
	const (
		W           = 600
		H           = 500
		margin      = 40
		cardW       = 240
		cardH       = 150
		lineSpacing = 1.8
		fontSize    = 24
	)

	text := "你好世界 Hello\n第二行 Line 2"

	dc := gg.NewContext(W, H)
	dc.SetRGB(1, 1, 1)
	dc.Clear()

	if err := dc.LoadFontFace("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", fontSize); err != nil {
		log.Fatalf("cannot load font: %v", err)
	}

	vh := dc.FontAscent() + dc.FontDescent()
	fmt.Printf("Font metrics: ascent=%.2f descent=%.2f vh=%.2f fontHeight=%.2f\n",
		dc.FontAscent(), dc.FontDescent(), vh, dc.FontHeight())

	// --- Card 1: Top-anchored ---
	x1 := float64(margin)
	y1 := float64(margin)

	dc.SetRGB(0.9, 0.9, 0.9)
	dc.DrawRectangle(x1, y1, cardW, cardH)
	dc.Fill()

	dc.SetRGB(0, 0, 0)
	dc.DrawRectangle(x1, y1, cardW, cardH)
	dc.SetLineWidth(1)
	dc.Stroke()

	mw, mh := dc.MeasureMultilineString(text, lineSpacing)
	fmt.Printf("MeasureMultiline: width=%.2f height=%.2f\n", mw, mh)

	dc.SetRGB(0, 0, 0)
	dc.DrawStringWrapped(text, x1, y1, 0, 0, cardW, lineSpacing, gg.AlignLeft)

	// Red line at card top
	dc.SetRGB(1, 0, 0)
	dc.SetLineWidth(1)
	dc.DrawLine(x1, y1, x1+cardW, y1)
	dc.Stroke()

	// --- Card 2: Bottom-anchored ---
	x2 := margin + cardW + 40.0
	y2 := margin + cardH

	dc.SetRGB(0.9, 0.9, 0.9)
	dc.DrawRectangle(x2, y2-cardH, cardW, cardH)
	dc.Fill()

	dc.SetRGB(0, 0, 0)
	dc.DrawRectangle(x2, y2-cardH, cardW, cardH)
	dc.SetLineWidth(1)
	dc.Stroke()

	dc.SetRGB(0, 0, 0)
	dc.DrawStringWrapped(text, x2+cardW, y2, 1, 1, cardW, lineSpacing, gg.AlignLeft)

	// Red line at card bottom
	dc.SetRGB(1, 0, 0)
	dc.DrawLine(x2, y2, x2+cardW, y2)
	dc.Stroke()

	// --- Pixel scan ---
	img := dc.Image()

	// Top card: scan down from card top for first dark pixel
	topDist := -1
	for dy := 0; dy < cardH; dy++ {
		r, g, b, _ := img.At(int(x1+20), int(y1)+dy).RGBA()
		if r>>8 < 200 || g>>8 < 200 || b>>8 < 200 {
			topDist = dy
			break
		}
	}

	// Bottom card: scan up from card bottom for last dark pixel
	botDist := -1
	for dy := 0; dy < cardH; dy++ {
		py := int(y2) - dy
		if py < 0 {
			break
		}
		r, g, b, _ := img.At(int(x2+20), py).RGBA()
		if r>>8 < 200 || g>>8 < 200 || b>>8 < 200 {
			botDist = dy
			break
		}
	}

	fmt.Printf("Top-anchored: text top edge distance from card top = %d px\n", topDist)
	fmt.Printf("Bottom-anchored: text bottom edge distance from card bottom = %d px\n", botDist)

	sw, sh := dc.MeasureString("你好世界 Hello")
	fmt.Printf("MeasureString single: width=%.2f height=%.2f\n", sw, sh)

	if err := dc.SavePNG("verify_anchor.png"); err != nil {
		log.Fatalf("save png: %v", err)
	}
	fmt.Println("Saved verify_anchor.png")

	results := fmt.Sprintf(`{"fontAscent": %.2f, "fontDescent": %.2f, "visualHeight": %.2f, "fontHeight": %.2f, "multiWidth": %.2f, "multiHeight": %.2f, "singleWidth": %.2f, "singleHeight": %.2f, "topDistPx": %d, "botDistPx": %d}`,
		dc.FontAscent(), dc.FontDescent(), vh, dc.FontHeight(), mw, mh, sw, sh, topDist, botDist)
	ioutil.WriteFile("artifacts/result.json", []byte(results), 0644)
}
