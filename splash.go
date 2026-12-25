package main

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// withIntro lays content over the gradient and returns the start-up animation.
func withIntro(content fyne.CanvasObject) (fyne.CanvasObject, *fyne.Animation) {
	cover := canvas.NewRectangle(sky)
	title := canvas.NewText("Daily Focus", ink)
	title.TextSize, title.TextStyle.Bold, title.Alignment = 44, true, fyne.TextAlignCenter
	line := canvas.NewRectangle(accent)
	line.CornerRadius = 3
	track := container.NewGridWrap(fyne.NewSize(240, 6), container.NewWithoutLayout(line))
	splash := container.NewStack(cover, container.NewCenter(container.NewVBox(title, container.NewCenter(track))))
	root := withBackground(content)
	root.Add(splash)

	anim := fyne.NewAnimation(1600*time.Millisecond, func(f float32) {
		// First 70%: the line fills. Last 30%: everything fades out.
		line.Resize(fyne.NewSize(240*min(f/0.7, 1), 6))
		canvas.Refresh(line)
		if f <= 0.7 {
			return
		}
		a := uint8(255 * max(1-(f-0.7)/0.3, 0))
		cover.FillColor = color.NRGBA{sky.R, sky.G, sky.B, a}
		title.Color = color.NRGBA{ink.R, ink.G, ink.B, a}
		line.FillColor = color.NRGBA{accent.R, accent.G, accent.B, a}
		cover.Refresh()
		title.Refresh()
		line.Refresh()
		if f >= 1 {
			root.Remove(splash)
		}
	})
	anim.Curve = fyne.AnimationLinear
	return root, anim
}