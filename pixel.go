package main

import (
	_ "embed"
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// Jersey 15, SIL Open Font License (see font/OFL.txt).
// One weight only: headings stand out by size, and digits stay clear.
//
//go:embed font/Jersey15.ttf
var fontTTF []byte

var pixelFont = fyne.NewStaticResource("Jersey15.ttf", fontTTF)

var ramp = map[rune]uint32{
	'o': 0x4A3350, 'c': 0xF3DFC0, 'C': 0xFFF8E7, 'w': 0x2B1E2F, 'f': 0xF2802E,
	'y': 0xFFE066, 'h': 0xA9714B, 'g': 0x8FB8C9, 'n': 0x3A3560,
}

var candleArt = []string{
	".....f......",
	"....ff......",
	"....fyf.....",
	"...fyyf.....",
	"....ff......",
	".....w......",
	"...oooooo...",
	"...oCcccoo..",
	"...oCcccco..",
	"...oCcccco..",
	"...oCcccco..",
	"...oCcccco..",
	".oooooooooo.",
	".ohhhhhhhho.",
	"..oooooooo..",
}

var jarArt = []string{
	"...oooooo...",
	"...ohhhho...",
	"..oooooooo..",
	"..gnnnnnng..",
	".gnnnnnnnng.",
	".gCnnnnnnng.",
	".gCnnnnnnng.",
	".gCnnnnnnng.",
	".gnnnnnnnng.",
	".gnnnnnnnng.",
	".gnnnnnnnng.",
	".gnnnnnnnng.",
	".gnnnnnnnng.",
	"..gnnnnnng..",
	"...gggggg...",
}

var fireflies = []image.Point{{4, 11}, {8, 9}, {5, 7}, {7, 12}, {3, 9}, {8, 5}, {5, 4}, {6, 10}}

func draw(art []string, skip string) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, len(art[0]), len(art)))
	for y, row := range art {
		for x, r := range row {
			if v, ok := ramp[r]; ok && !(y < 5 && skip == "flame" && (r == 'f' || r == 'y')) {
				img.SetNRGBA(x, y, rgb(v))
			}
		}
	}
	return img
}

func sprite(img image.Image, scale float32) *canvas.Image {
	s := canvas.NewImageFromImage(img)
	s.ScaleMode = canvas.ImageScalePixels
	b := img.Bounds()
	s.SetMinSize(fyne.NewSize(float32(b.Dx())*scale, float32(b.Dy())*scale))
	return s
}

func candle(lit bool) image.Image {
	if lit {
		return draw(candleArt, "")
	}
	return draw(candleArt, "flame")
}

func jar(count int) image.Image {
	img := draw(jarArt, "")
	for _, p := range fireflies[:min(count, len(fireflies))] {
		img.SetNRGBA(p.X, p.Y, rgb(0xFFD23F))
	}
	return img
}

// panel is a pixel box with notched corners and a darker bottom lip.
func panel(fill color.NRGBA, stitched bool) fyne.CanvasObject {
	edge, stitch, lip := mix(fill, accent, 0.7), mix(fill, accent, 0.35), mix(fill, accent, 0.25)
	at := func(x, y, w, h int) color.NRGBA {
		dx, dy := min(x, w-1-x), min(y, h-1-y)
		switch {
		case dx+dy < 2:
			return color.NRGBA{}
		case dx == 0 || dy == 0 || dx+dy == 2:
			return edge
		case stitched && ((dx == 2 && dy > 2 && y%4 < 2) || (dy == 2 && dx > 2 && x%4 < 2)):
			return stitch
		case y >= h-3:
			return lip
		}
		return fill
	}
	r := canvas.NewRaster(func(pw, ph int) image.Image {
		w, h := max(pw/3, 1), max(ph/3, 1)
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				img.SetNRGBA(x, y, at(x, y, w, h))
			}
		}
		return img
	})
	r.ScaleMode = canvas.ImageScalePixels
	return r
}

func frame() fyne.CanvasObject { return panel(soft, true) }

func heading(title, sub string) fyne.CanvasObject {
	t, s := text(title, 26, true, ink), text(sub, 14, false, muted)
	t.Alignment, s.Alignment = fyne.TextAlignCenter, fyne.TextAlignCenter
	return container.NewPadded(container.NewVBox(t, s))
}