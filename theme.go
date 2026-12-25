package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var themeNames = []string{"Camplight", "Starry", "Unicorn"}

type palette struct{ lightInk, lightBg, lightAccent, darkInk, darkBg, darkAccent uint32 }

var hues = map[string]palette{
	"Camplight": {0x3A2618, 0xFBEBD7, 0xB85A12, 0xFCE8C8, 0x241710, 0xFF9F43},
	// Starry stays dark blue in both modes; dark mode is deeper.
	"Starry":  {0xF0F3FF, 0x2A3770, 0x9DB8FF, 0xE6ECFF, 0x0E1230, 0x8FAEFF},
	"Unicorn": {0x4A2340, 0xFFEAF4, 0xC2337A, 0xFFE6F3, 0x2A1424, 0xFF8CC6},
}

var (
	darkMode                                         bool
	ink, surface, mist, faint, accent, onAccent, sky color.NRGBA
	soft, muted                                      color.NRGBA
	red                                              = rgb(0xE5383B)
)

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xFF}
}

// mix blends share (0 to 1) of b into a.
func mix(a, b color.NRGBA, share float32) color.NRGBA {
	f := func(x, y uint8) uint8 { return uint8(float32(x)*(1-share) + float32(y)*share) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 0xFF}
}

func applyTheme(a fyne.App, dark bool, name string) {
	h, ok := hues[name]
	if !ok {
		name = "Camplight"
		h = hues[name]
	}
	themeName = name
	darkMode = dark || name == "Starry"
	tint := float32(0.09)
	if darkMode {
		tint = 0.14
	}
	ink, sky, accent, onAccent = rgb(h.lightInk), rgb(h.lightBg), rgb(h.lightAccent), rgb(0xFFFFFF)
	if dark {
		ink, sky, accent, onAccent = rgb(h.darkInk), rgb(h.darkBg), rgb(h.darkAccent), rgb(h.darkBg)
	} else if name == "Starry" {
		onAccent = sky
	}
	surface = sky
	soft = mix(sky, accent, tint) // the light theme colour: resting cards
	muted = mix(ink, sky, 0.42)   // secondary text
	mist, faint = mix(soft, accent, 0.14), mix(sky, ink, 0.04)
	a.Settings().SetTheme(look{theme.DefaultTheme()})
}

type look struct{ fyne.Theme }

func (l look) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return sky
	case theme.ColorNameForeground:
		return ink
	case theme.ColorNamePrimary:
		return accent
	case theme.ColorNameButton:
		return mist
	case theme.ColorNameInputBackground, theme.ColorNameInputBorder:
		return color.Transparent
	case theme.ColorNameScrollBar:
		return mix(sky, accent, 0.7)
	case theme.ColorNameMenuBackground:
		return surface
	case theme.ColorNameOverlayBackground:
		return sky
	case theme.ColorNameHover, theme.ColorNamePressed, theme.ColorNameFocus:
		return color.Transparent
	case theme.ColorNameError:
		return red
	case theme.ColorNameForegroundOnError:
		return rgb(0xFFFFFF)
	case theme.ColorNameForegroundOnPrimary:
		return onAccent
	}
	if darkMode {
		return l.Theme.Color(n, theme.VariantDark)
	}
	return l.Theme.Color(n, theme.VariantLight)
}

func (l look) Font(s fyne.TextStyle) fyne.Resource {
	if s.Bold {
		return boldFont
	}
	return regularFont
}

func (l look) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius, theme.SizeNameScrollBarRadius:
		return 0
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 11
	case theme.SizeNameText:
		return 19
	}
	return l.Theme.Size(n)
}