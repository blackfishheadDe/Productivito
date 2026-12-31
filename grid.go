package main

import (
	"image"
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

// grid: days run down the left, tasks across the top. It is one image for speed.
func (u *ui) grid() fyne.CanvasObject {
	const (
		unit  = 2  // screen units per image pixel
		row   = 10 // image pixels per day
		dateW = 30 // image pixels for the date column
	)
	n := len(u.data.Tasks)
	col := min(60, 340/n) // narrower columns instead of sideways scrolling
	first := time.Date(u.year, 1, 1, 12, 0, 0, 0, time.Local)
	days := time.Date(u.year, 12, 31, 12, 0, 0, 0, time.Local).YearDay()
	w, h := dateW+n*col, days*row
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	stampAt := func(art image.Image, x, y int) {
		imgdraw.Draw(img, art.Bounds().Add(image.Pt(x, y)), art, image.Point{}, imgdraw.Over)
	}
	check, cross := stamp(checkArt, rgb(0x6FD980)), stamp(crossArt, mix(sky, ink, 0.4))
	blank := image.NewUniform(faint)
	months := container.NewWithoutLayout()
	now, todayY := today(), 0
	for i := range days {
		d := first.AddDate(0, 0, i)
		y, k := i*row, d.Format(dayFmt)
		if k == now {
			todayY = y * unit
		}
		if d.Day() == 1 {
			t := text(d.Format("Jan"), 15, false, ink)
			t.Move(fyne.NewPos(0, float32(y*unit)))
			t.Resize(t.MinSize())
			months.Add(t)
		}
		x := dateW - 9
		for _, c := range strconv.Itoa(d.Day()) {
			for p, bit := range digits[c-'0'] {
				if bit == '1' {
					img.SetNRGBA(x+p%3, y+2+p/3, ink)
				}
			}
			x += 4
		}
		for j, t := range u.data.Tasks {
			x := dateW + j*col + (col-7)/2
			switch {
			case t.Done[k]:
				stampAt(check, x, y+1)
			case k >= u.data.FirstUse && k <= now:
				stampAt(cross, x, y+1)
			default:
				imgdraw.Draw(img, image.Rect(x, y+1, x+7, y+8), blank, image.Point{}, imgdraw.Src)
			}
		}
	}
	names := container.NewHBox()
	cell := func(width int, s string) {
		r := []rune(s)
		if limit := width / 8; len(r) > limit && limit > 1 {
			r = append(r[:limit-1], '…')
		}
		t := text(string(r), 15, false, ink)
		t.Alignment = fyne.TextAlignCenter
		names.Add(container.NewGridWrap(fyne.NewSize(float32(width), 24), t))
	}
	cell(dateW*unit-6, "")
	for _, t := range u.data.Tasks {
		cell(col*unit-6, t.Name)
	}
	picture := canvas.NewImageFromImage(img)
	picture.ScaleMode = canvas.ImageScalePixels
	size := fyne.NewSize(float32(w*unit), float32(h*unit))
	scroll := container.NewVScroll(container.NewCenter(container.NewGridWrap(size, container.NewStack(picture, months))))
	scroll.Offset.Y = float32(max(todayY-150, 0)) // keep today in view
	return container.NewBorder(container.NewCenter(names), nil, nil, nil,
		container.NewCenter(container.NewGridWrap(fyne.NewSize(size.Width, 360), scroll)))
}