package main

import (
	"image"
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	turnStep  = 45 // degrees per tab switch
	pixelSize = 5  // screen pixels per background "pixel"
	bands     = 9  // number of colour steps
)

// bayer is the ordered-dither pattern that blends neighbouring bands.
var bayer = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

var (
	bgAngle, bgTarget float64 // 0 = top to bottom
	bgRaster          *canvas.Raster
	bgTurn            *fyne.Animation
)

// withBackground puts content on a gradient of the theme colour.
// Dark mode uses a much weaker mix, so it is simply a darker version.
func withBackground(content fyne.CanvasObject) *fyne.Container {
	top, bottom := float32(0.40), float32(0.08)
	if darkMode {
		top, bottom = 0.22, 0.02
	}
	from, to := mix(sky, accent, top), mix(sky, accent, bottom)
	// Drawn here in big pixels; Fyne's own gradient is smooth and only
	// supports a few angles.
	bgRaster = canvas.NewRaster(func(w, h int) image.Image {
		return gradient(from, to, bgAngle, max(w/pixelSize, 1), max(h/pixelSize, 1))
	})
	bgRaster.ScaleMode = canvas.ImageScalePixels
	return container.NewStack(bgRaster, content)
}

func gradient(from, to color.NRGBA, angle float64, w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	sin, cos := math.Sincos(angle * math.Pi / 180)
	span := math.Abs(sin) + math.Abs(cos)
	for y := range h {
		for x := range w {
			dx, dy := float64(x)/float64(max(w-1, 1))-0.5, float64(y)/float64(max(h-1, 1))-0.5
			t := min(max(0.5+(dx*sin+dy*cos)/span, 0), 1)
			// Snap to a band; the pattern decides which side of the step.
			step := math.Floor(t*(bands-1) + (bayer[y%4][x%4]+0.5)/16)
			img.SetNRGBA(x, y, mix(from, to, float32(min(step/(bands-1), 1))))
		}
	}
	return img
}

// turnBackground glides the gradient one step further round.
func turnBackground() {
	if bgTurn != nil {
		bgTurn.Stop()
	}
	start := bgAngle
	bgTarget += turnStep
	bgTurn = fyne.NewAnimation(600*time.Millisecond, func(f float32) {
		bgAngle = start + (bgTarget-start)*float64(f)
		bgRaster.Refresh()
	})
	bgTurn.Start()
}