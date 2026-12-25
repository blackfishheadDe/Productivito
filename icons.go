package main

import (
	"image"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

var themeName = "Camplight" // set by applyTheme

var hornArt = []string{
	"......o.....",
	".....oao....",
	".....oao....",
	"....oabo....",
	"....obbao...",
	"....oaaao...",
	"...oaaabo...",
	"...oaabbo...",
	"...obbaaao..",
	"..oaaaaabo..",
	"..oaaaabbo..",
	"..obbbbaao..",
	".mmmmmmmmmm.",
	"mmmmmmmmmmmm",
	".mm.mmmm.mm.",
}

func horn(lit bool) image.Image {
	a, b := rgb(0xB9A9C9), rgb(0x9C8AAE)
	if lit {
		a, b = rgb(0xFFE066), rgb(0xFF9AD5)
	}
	img := draw(hornArt, "")
	for y, row := range hornArt {
		for x, r := range row {
			switch r {
			case 'a':
				img.SetNRGBA(x, y, a)
			case 'b':
				img.SetNRGBA(x, y, b)
			case 'm':
				img.SetNRGBA(x, y, rgb(0xC86BB0))
			}
		}
	}
	if lit { // sparkles around the glowing horn
		for _, p := range []image.Point{{2, 2}, {1, 2}, {3, 2}, {2, 1}, {2, 3}, {10, 5}, {9, 5}, {11, 5}, {10, 4}, {10, 6}, {1, 8}} {
			img.SetNRGBA(p.X, p.Y, rgb(0xFFF3A6))
		}
	}
	return img
}

// moon draws a half moon with its centre at row cy, above a horizon.
func moon(cy int, lit bool) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 12, 15))
	fill := rgb(0x7F89C4)
	if lit {
		fill = rgb(0xFFF1B8)
		for _, p := range []image.Point{{1, 2}, {2, 8}, {10, 1}} {
			img.SetNRGBA(p.X, p.Y, fill)
		}
	}
	for y := 0; y < 13; y++ {
		for x := 4; x < 10; x++ { // right half of a disc
			dx, dy := x-4, y-cy
			if dx*dx+dy*dy <= 27 {
				img.SetNRGBA(x, y, fill)
			}
		}
	}
	for x := 0; x < 12; x++ {
		img.SetNRGBA(x, 13, rgb(0x5F6FC0))
	}
	return img
}

// token is the picture for a task: unfinished or done, depending on the theme.
func token(done bool) image.Image {
	switch themeName {
	case "Starry":
		if done {
			return moon(6, true)
		}
		return moon(14, false)
	case "Unicorn":
		return horn(done)
	}
	return candle(done)
}

// rise plays the moon coming up after a task is ticked.
func rise(s *canvas.Image) {
	fyne.NewAnimation(900*time.Millisecond, func(f float32) {
		s.Image = moon(14-int(8*f), true)
		s.Refresh()
	}).Start()
}

func hint() string {
	switch themeName {
	case "Starry":
		return "Tap a horizon to raise the moon"
	case "Unicorn":
		return "Tap a horn to make it glow"
	}
	return "Tap a candle to light it"
}

func doneWord() string {
	switch themeName {
	case "Starry":
		return "risen"
	case "Unicorn":
		return "glowing"
	}
	return "lit"
}

var checkArt = []string{
	".......",
	"......o",
	".....oo",
	"o...oo.",
	"oo.oo..",
	".ooo...",
	"..o....",
}

var crossArt = []string{
	".......",
	".o...o.",
	"..o.o..",
	"...o...",
	"..o.o..",
	".o...o.",
	".......",
}

// stamp paints a one-colour piece of pixel art.
func stamp(art []string, c color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, len(art[0]), len(art)))
	for y, row := range art {
		for x, r := range row {
			if r == 'o' {
				img.SetNRGBA(x, y, c)
			}
		}
	}
	return img
}