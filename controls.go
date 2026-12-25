package main

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var gearArt = []string{
	"....oo....",
	".oo.oo.oo.",
	".oooooooo.",
	"..oo..oo..",
	"ooo....ooo",
	"ooo....ooo",
	"..oo..oo..",
	".oooooooo.",
	".oo.oo.oo.",
	"....oo....",
}

// hoverButton lights up its pixel panel instead of Fyne's square highlight.
type hoverButton struct {
	widget.Button
	glow fyne.CanvasObject
}

func (b *hoverButton) MouseIn(*desktop.MouseEvent) { b.glow.Show() }
func (b *hoverButton) MouseOut()                   { b.glow.Hide() }

// pbtn is a transparent button on a pixel panel.
func pbtn(label string, fill color.NRGBA, tap func()) fyne.CanvasObject {
	b := &hoverButton{glow: panel(mix(fill, accent, 0.3), false)}
	b.Text, b.OnTapped, b.Importance = label, tap, widget.LowImportance
	b.ExtendBaseWidget(b)
	b.glow.Hide()
	return container.NewStack(panel(fill, false), b.glow, b)
}

func chosen() color.NRGBA { return mix(soft, accent, 0.45) }

func (u *ui) popup(title string, body fyne.CanvasObject, yes string, onYes func()) *widget.PopUp {
	var p *widget.PopUp
	row := container.NewHBox(layout.NewSpacer(), pbtn("Close", mist, func() { p.Hide() }))
	if onYes != nil {
		row.Add(pbtn(yes, chosen(), func() { p.Hide(); onYes() }))
	}
	row.Add(layout.NewSpacer())
	box := card(container.NewVBox(text(title, 22, true, ink), body, row))
	p = widget.NewModalPopUp(box, u.win.Canvas())
	p.Resize(fyne.NewSize(440, box.MinSize().Height))
	p.Show()
	return p
}

func message(s string) fyne.CanvasObject {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// dropdown is a pixel button that opens a list of pixel buttons.
func (u *ui) dropdown(options []string, current string, pick func(string)) fyne.CanvasObject {
	var anchor fyne.CanvasObject
	anchor = pbtn(current+"  ▼", mist, func() {
		var p *widget.PopUp
		list := container.NewVBox()
		for _, o := range options {
			fill := mist
			if o == current {
				fill = chosen()
			}
			list.Add(pbtn(o, fill, func() { p.Hide(); pick(o) }))
		}
		p = widget.NewPopUp(card(list), u.win.Canvas())
		// Open below the button, or higher if it would leave the window.
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor)
		y := min(pos.Y+anchor.Size().Height, u.win.Canvas().Size().Height-p.MinSize().Height)
		p.ShowAtPosition(fyne.NewPos(pos.X, max(y, 0)))
	})
	return anchor
}

func (u *ui) showSettings() {
	var p *widget.PopUp
	apply := func(dark bool, name string) {
		p.Hide()
		u.data.Dark, u.data.Theme = dark, name
		u.edit.Objects, u.tasks.Objects, u.overview.Objects = nil, nil, nil
		u.live, u.liveJar = nil, nil
		applyTheme(u.app, dark, name)
		u.win.SetContent(withBackground(u.content()))
		u.persist()
		u.refreshEdit()
		u.refreshViews()
		u.showSettings()
	}
	mode := func(label string, dark bool) fyne.CanvasObject {
		fill := mist
		if u.data.Dark == dark {
			fill = chosen()
		}
		return pbtn(label, fill, func() { apply(dark, u.data.Theme) })
	}
	name := u.data.Theme
	if _, ok := hues[name]; !ok {
		name = "Camplight"
	}
	p = u.popup("Settings", container.NewVBox(
		text("Mode", 15, false, muted),
		container.NewGridWithColumns(2, mode("Light", false), mode("Dark", true)),
		text("Color theme", 15, false, muted),
		u.dropdown(themeNames, name, func(n string) { apply(u.data.Dark, n) }),
	), "", nil)
}

// gear is drawn in the text colour so it shows on dark and light panels.
func gear() image.Image {
	img := draw(gearArt, "")
	for y := range gearArt {
		for x, r := range gearArt[y] {
			if r == 'o' {
				img.SetNRGBA(x, y, ink)
			}
		}
	}
	return img
}