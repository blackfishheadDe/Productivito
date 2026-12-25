package main

import (
	"image"
	"image/color"
	imgdraw "image/draw"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// 3x5 digits, one string per digit, read row by row.
var digits = [10]string{
	"111101101101111", "010110010010111", "111001111100111", "111001111001111", "101101111001001",
	"111100111001111", "111100111101111", "111001001001001", "111101111101111", "111101111001111",
}

func paint(img *image.NRGBA, art image.Image, x, y int) {
	imgdraw.Draw(img, art.Bounds().Add(image.Pt(x, y)), art, image.Point{}, imgdraw.Over)
}

func number(img *image.NRGBA, n, x, y int, c color.NRGBA) {
	for _, d := range strconv.Itoa(n) {
		for i, bit := range digits[d-'0'] {
			if bit == '1' {
				img.SetNRGBA(x+i%3, y+i/3, c)
			}
		}
		x += 4
	}
}

// grid draws the whole year as ONE image; thousands of separate objects were slow.
func (u *ui) grid() fyne.CanvasObject {
	const (
		unit  = 2 // screen units per image pixel
		pitch = 9 // image pixels per day and per task
		head  = 16
		nameW = 140
	)
	first := time.Date(u.year, 1, 1, 12, 0, 0, 0, time.Local)
	days := time.Date(u.year, 12, 31, 12, 0, 0, 0, time.Local).YearDay()
	w, h := days*pitch, head+len(u.data.Tasks)*pitch+7 // room for the scrollbar

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	check, cross := stamp(checkArt, accent), stamp(crossArt, mix(sky, ink, 0.4))
	blank := image.NewUniform(faint)
	months, names := container.NewWithoutLayout(), container.NewWithoutLayout()
	label := func(c *fyne.Container, s string, x, y float32) {
		t := text(s, 14, false, ink)
		t.Move(fyne.NewPos(x, y))
		t.Resize(t.MinSize())
		c.Add(t)
	}
	for i, t := range u.data.Tasks {
		r := []rune(t.Name)
		if len(r) > 18 {
			r = append(r[:17], '…')
		}
		label(names, string(r), 0, float32((head+i*pitch)*unit))
	}
	now, todayX := today(), 0
	for col := range days {
		d := first.AddDate(0, 0, col)
		x, k := col*pitch, d.Format(dayFmt)
		if d.Day() == 1 {
			label(months, d.Format("Jan"), float32(x*unit), 0)
		}
		shade := ink
		if col%2 == 1 { // alternate, so neighbouring days stay apart
			shade = mix(sky, ink, 0.55)
		}
		number(img, d.Day(), x, 9, shade)
		if k == now {
			todayX = x * unit
		}
		for i, t := range u.data.Tasks {
			y := head + i*pitch
			switch {
			case t.Done[k]:
				paint(img, check, x, y)
			case k >= u.data.FirstUse && k <= now:
				paint(img, cross, x, y)
			default: // before first use, or still to come
				imgdraw.Draw(img, image.Rect(x, y, x+7, y+7), blank, image.Point{}, imgdraw.Src)
			}
		}
	}
	picture := canvas.NewImageFromImage(img)
	picture.ScaleMode = canvas.ImageScalePixels
	size := fyne.NewSize(float32(w*unit), float32(h*unit))
	scroll := container.NewHScroll(container.NewGridWrap(size, container.NewStack(picture, months)))
	scroll.Offset.X = float32(max(todayX-400, 0)) // keep today in view
	return container.NewBorder(nil, nil, container.NewGridWrap(fyne.NewSize(nameW, size.Height), names), nil, scroll)
}