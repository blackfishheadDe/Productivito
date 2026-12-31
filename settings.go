package main

import (
	"encoding/json"
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var exportArt = []string{"....oo....", "...oooo...", "..oooooo..", ".oooooooo.", "....oo....", "....oo....", "....oo....", "o........o", "o........o", "oooooooooo"}
var importArt = []string{"....oo....", "....oo....", "....oo....", ".oooooooo.", "..oooooo..", "...oooo...", "....oo....", "o........o", "o........o", "oooooooooo"}

func iconButton(art []string, tap func()) fyne.CanvasObject {
	return container.NewStack(pbtn("      ", mist, tap), container.NewCenter(sprite(stamp(art, ink), 2)))
}

func (u *ui) showSettings() {
	var p *widget.PopUp
	apply := func(dark bool, name string) {
		p.Hide()
		u.data.Dark, u.data.Theme = dark, name
		u.edit.Objects, u.tasks.Objects, u.overview.Objects = nil, nil, nil
		u.live, u.liveJar = nil, nil
		applyTheme(u.app, dark, name)
		u.persist()
		u.rebuild()
		u.showSettings()
	}
	mode := func(label string, dark bool) fyne.CanvasObject {
		fill := mist
		if u.data.Dark == dark {
			fill = chosen()
		}
		return pbtn(label, fill, func() { apply(dark, u.data.Theme) })
	}
	themes := container.NewGridWithColumns(3)
	for _, n := range themeNames {
		fill := mist
		if n == themeName {
			fill = chosen()
		}
		themes.Add(pbtn(n, fill, func() { apply(u.data.Dark, n) }))
	}
	warn := rgb(0xFF9E9E)
	if !darkMode {
		warn = rgb(0xC94F4F)
	}
	head := container.NewBorder(nil, nil, nil, pbtn(" X ", red, func() { p.Hide() }), text("Settings", 26, false, ink))
	box := card(container.NewVBox(head,
		container.NewHBox(text("!", 24, false, red), text("Your data lives in data.json next to the app.", 16, false, warn)),
		text("Export a backup now and then.", 16, false, warn),
		container.NewHBox(layout.NewSpacer(), iconButton(exportArt, func() { p.Hide(); u.exportData() }),
			iconButton(importArt, func() { p.Hide(); u.importData() }), layout.NewSpacer()),
		text("Mode", 15, false, muted),
		container.NewGridWithColumns(2, mode("Light", false), mode("Dark", true)),
		text("Color theme", 15, false, muted), themes,
	))
	p = widget.NewModalPopUp(box, u.win.Canvas())
	p.Resize(fyne.NewSize(440, box.MinSize().Height))
	p.Show()
}

func (u *ui) exportData() {
	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if w == nil || err != nil {
			return
		}
		u.flush()
		b, err := json.MarshalIndent(u.data, "", "  ")
		if err == nil {
			_, err = w.Write(b)
		}
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			u.popup("Could not export", message(err.Error()), "", nil)
		}
	}, u.win)
	d.SetFileName("dailyfocus-backup.json")
	d.Show()
}

func (u *ui) importData() {
	dialog.ShowFileOpen(func(r fyne.URIReadCloser, err error) {
		if r == nil || err != nil {
			return
		}
		defer r.Close()
		next := &Data{FirstUse: today(), Toured: true}
		b, err := io.ReadAll(r)
		if err == nil {
			err = json.Unmarshal(b, next)
		}
		if err != nil {
			u.popup("Could not read that file", message(err.Error()), "", nil)
			return
		}
		u.popup("Replace your data?", message("Everything here is replaced by this file."), "Replace", func() {
			repair(next)
			u.active, u.data = nil, next
			applyTheme(u.app, next.Dark, next.Theme)
			u.persist()
			u.rebuild()
		})
	}, u.win)
}