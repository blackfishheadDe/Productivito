package main

import (
	"image/color"
	"slices"
	"strings"
	"strconv"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

var yellow, lightRed, lightGreen = rgb(0xFFE066), rgb(0xFFB3B3), rgb(0xB5F0BC)

// tbtn is a pixel button with its own text size. Light fills get dark text.
func tbtn(label string, fill color.NRGBA, size float32, tap func()) fyne.CanvasObject {
	fg := ink
	if int(fill.R)*3+int(fill.G)*6+int(fill.B) > 1500 {
		fg = rgb(0x2F2433)
	}
	b := &hoverButton{glow: panel(mix(fill, accent, 0.3), false)}
	b.OnTapped, b.Importance = tap, widget.LowImportance
	b.ExtendBaseWidget(b)
	b.glow.Hide()
	t := text(label, size, false, fg)
	t.Alignment = fyne.TextAlignCenter
	return container.NewStack(panel(fill, false), b.glow, b, container.NewPadded(container.NewPadded(t)))
}

func pbtn(label string, fill color.NRGBA, tap func()) fyne.CanvasObject {
	return tbtn(label, fill, 18, tap)
}

func centre(o ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewCenter(container.NewHBox(o...))
}

// ---- tutorial: each step waits for the person to try it ----
var steps = []struct{ title, text, action string }{
	{"Welcome", "Let's set up your cozy corner. You do the clicking!", ""},
	{"Add a daily task", "In Edit, type something you do every day and press Add.", "add-tasks"},
	{"Add a goal", "Now type a long-term goal and press Add.", "add-goals"},
	{"Go to Work", "Open the Work tab.", "tab1"},
	{"Finish a task", "Tap the picture next to your task.", "tick"},
	{"Start the timer", "Press Start on your goal.", "start"},
	{"Stop the timer", "Watch it count, then press Stop.", "stop"},
	{"See your progress", "Open Overview.", "tab2"},
	{"Make it yours", "Press the gear for themes and backups.", "gear"},
	{"All set!", "What you added is real. You can change it in Edit.", ""},
}

// hint paints the button the tutorial is waiting for yellow.
func (u *ui) hint(action string, fill color.NRGBA) color.NRGBA {
	if u.step >= 0 && steps[u.step].action == action {
		return yellow
	}
	return fill
}

func (u *ui) rebuild() {
	u.win.SetContent(withBackground(u.content()))
	u.refreshEdit()
	u.refreshViews()
}

func (u *ui) advance() {
	if u.step++; u.step >= len(steps) {
		u.endTour()
		return
	}
	u.rebuild()
}

func (u *ui) endTour() {
	u.step, u.data.Toured = -1, true
	u.persist()
	u.rebuild()
}

// did moves the tutorial on when the awaited action happens.
func (u *ui) did(action string) {
	if u.step >= 0 && steps[u.step].action == action {
		u.advance()
	}
}

func (u *ui) coach() fyne.CanvasObject {
	s := steps[u.step]
	dark := rgb(0x2F2433)
	line := func(v string, size float32) fyne.CanvasObject {
		t := text(v, size, false, dark)
		t.Alignment = fyne.TextAlignCenter
		return t
	}
	next := pbtn("Skip step", mist, u.advance)
	if u.step == len(steps)-1 {
		next = pbtn("Finish", lightGreen, u.endTour)
	} else if s.action == "" {
		next = pbtn("Let's go", mist, u.advance)
	}
	row := []fyne.CanvasObject{next}
	if u.step < len(steps)-1 {
		row = append(row, pbtn("End tour", mist, u.endTour))
	}
	return container.NewStack(panel(rgb(0xFFFFFF), true), container.NewPadded(container.NewPadded(
		container.NewVBox(line(s.title, 24), line(s.text, 17), centre(row...)))))
}

// ---- window content ----
func (u *ui) content() fyne.CanvasObject {
	u.count, u.date = text("", 18, false, ink), text("", 14, false, muted)
	title := text("Daily Focus", 34, false, ink)
	pages := []fyne.CanvasObject{container.NewVScroll(u.edit), container.NewVScroll(u.tasks), container.NewVScroll(u.overview)}
	bar := container.NewGridWithColumns(3)
	var choose func(int)
	choose = func(i int) {
		changed := i != u.tab
		u.tab, bar.Objects = i, nil
		for j, n := range []string{"Edit", "Work", "Overview"} {
			fill, size := mist, float32(17)
			if j == i {
				fill, size = chosen(), 28
			}
			bar.Add(tbtn(n, u.hint("tab"+strconv.Itoa(j), fill), size, func() {
				choose(j)
				u.did("tab" + strconv.Itoa(j))
			}))
			pages[j].Hide()
		}
		pages[i].Show()
		bar.Refresh()
		if changed {
			turnBackground()
			u.refreshOverview()
		}
	}
	choose(u.tab)
	gearBtn := container.NewStack(tbtn("     ", u.hint("gear", mist), 18, func() {
		u.did("gear")
		u.showSettings()
	}), container.NewCenter(sprite(gear(), 2)))
	header := container.NewPadded(container.NewBorder(nil, nil, container.NewVBox(title, u.date),
		container.NewCenter(container.NewHBox(sprite(token(true), 2), u.count, gearBtn))))
	var bottom fyne.CanvasObject
	if u.step >= 0 {
		bottom = u.coach()
	}
	return container.NewPadded(container.NewBorder(header, bottom, nil, nil,
		container.NewBorder(bar, nil, nil, nil, container.NewStack(pages...))))
}

func entry(value string) (*widget.Entry, fyne.CanvasObject) {
	e := widget.NewEntry()
	e.SetText(value)
	return e, container.NewStack(panel(sky, false), e)
}

func (u *ui) refreshEdit() {
	d := u.data
	var objs []fyne.CanvasObject
	row := func(name *string, remove func()) {
		e, box := entry(*name)
		rename := func() {
			if s := strings.TrimSpace(e.Text); s != "" {
				*name = s
				u.changed()
			}
		}
		e.OnSubmitted = func(string) { rename() }
		del := pbtn("Remove", lightRed, func() {
			u.popup("Remove "+*name+"?", message("Its history is deleted too."), "Remove", func() {
				remove()
				u.changed()
			})
		})
		objs = append(objs, card(container.NewBorder(nil, nil, nil, container.NewHBox(pbtn("Rename", mist, rename), del), box)))
	}
	adder := func(kind, hint string, add func(string)) {
		e, box := entry("")
		e.SetPlaceHolder(hint)
		submit := func() {
			if s := strings.TrimSpace(e.Text); s != "" {
				d.NextID++
				add(s)
				u.changed()
				u.did("add-" + kind)
			}
		}
		e.OnSubmitted = func(string) { submit() }
		objs = append(objs, card(container.NewBorder(nil, nil, nil, pbtn("Add", u.hint("add-"+kind, chosen()), submit), box)))
	}
	objs = append(objs, heading("Daily tasks", "Repeat every day"))
	for _, t := range d.Tasks {
		row(&t.Name, func() { d.Tasks = slices.DeleteFunc(d.Tasks, func(x *Task) bool { return x == t }) })
	}
	adder("tasks", "New daily task", func(n string) {
		d.Tasks = append(d.Tasks, &Task{ID: d.NextID, Name: n, Done: map[string]bool{}})
	})
	objs = append(objs, heading("Long-term goals", "Track the time you put in"))
	for _, g := range d.Goals {
		row(&g.Name, func() {
			if u.active == g {
				u.stop()
			}
			d.Goals = slices.DeleteFunc(d.Goals, func(x *Goal) bool { return x == g })
		})
	}
	adder("goals", "New long-term goal", func(n string) {
		d.Goals = append(d.Goals, &Goal{ID: d.NextID, Name: n, Seconds: map[string]int64{}})
	})
	show(u.edit, objs)
}

func (u *ui) refreshTasks() {
	u.live, u.liveJar = nil, nil
	objs := []fyne.CanvasObject{heading("Daily tasks", hint())}
	for _, t := range u.data.Tasks {
		day := u.day
		tap := widget.NewButton("", func() {
			if day != today() { // midnight passed: never edit a past date
				u.tick()
				return
			}
			if t.Done[day] {
				delete(t.Done, day)
			} else {
				t.Done[day], u.justDone = true, t.ID
			}
			u.persist()
			u.refreshViews()
			u.did("tick")
		})
		tap.Importance = widget.LowImportance
		picture := sprite(token(t.Done[day]), 3)
		if t.ID == u.justDone && themeName == "Starry" {
			rise(picture)
		}
		back := canvas.NewRectangle(u.hint("tick", color.NRGBA{}))
		objs = append(objs, card(centre(container.NewStack(back, tap, picture), text("  "+t.Name, 20, false, ink))))
	}
	u.justDone = 0
	objs = append(objs, heading("Long-term goals", "A firefly for every five minutes"))
	table := container.NewVBox(container.NewGridWithColumns(3, text("Goal", 15, false, muted),
		centre(text("Time today", 15, false, muted)), container.NewHBox(layout.NewSpacer(), text("Timer", 15, false, muted))))
	for _, g := range u.data.Goals {
		spent := text(u.todayTime(g), 22, false, ink)
		glass := sprite(jar(u.fireflyCount(g)), 3)
		label, fill, action := "Start", chosen(), "start"
		if g == u.active {
			label, fill, action = "Stop", mix(sky, red, 0.6), "stop"
			u.live, u.liveJar, u.jarCount = spent, glass, u.fireflyCount(g)
		}
		b := pbtn(label, u.hint(action, fill), func() {
			same := u.active == g
			u.stop() // one timer at a time
			if !same {
				u.active, u.start = g, time.Now().Round(0)
			}
			u.persist()
			u.refreshViews()
			u.did(action)
		})
		table.Add(widget.NewSeparator())
		table.Add(container.NewGridWithColumns(3, container.NewVBox(layout.NewSpacer(), text(g.Name, 18, false, ink), layout.NewSpacer()),
			centre(glass, spent), container.NewHBox(layout.NewSpacer(), container.NewCenter(b))))
	}
	if len(u.data.Goals) > 0 {
		objs = append(objs, card(table))
	}
	if len(u.data.Tasks)+len(u.data.Goals) == 0 {
		objs = append(objs, centre(text("Nothing here yet. Add tasks and goals in the Edit tab.", 17, false, ink)))
	}
	show(u.tasks, objs)
}

// streak counts days in a row with a task done or time on a goal.
// An empty today does not break it until the day is over.
func (u *ui) streak() (n int) {
	did := func(k string) bool {
		return slices.ContainsFunc(u.data.Tasks, func(t *Task) bool { return t.Done[k] }) ||
			slices.ContainsFunc(u.data.Goals, func(g *Goal) bool { return g.Seconds[k] > 0 || (g == u.active && k == today()) })
	}
	d := time.Now()
	if !did(d.Format(dayFmt)) {
		d = d.AddDate(0, 0, -1)
	}
	for did(d.Format(dayFmt)) {
		n, d = n+1, d.AddDate(0, 0, -1)
	}
	return n
}

// pctColor runs from light red over orange to light green.
func pctColor(p int) color.NRGBA {
	low, mid, high := rgb(0xFF9090), rgb(0xFFB55C), rgb(0x8CE99A)
	if !darkMode {
		low, mid, high = rgb(0xC84646), rgb(0xB86A14), rgb(0x2F8F46)
	}
	if p < 50 {
		return mix(low, mid, float32(p)/50)
	}
	return mix(mid, high, float32(p-50)/50)
}

func (u *ui) refreshOverview() {
	if u.tab != 2 { // the calendar is big: build it only when visible
		u.overview.Objects = nil
		return
	}
	year := strconv.Itoa(u.year)
	objs := []fyne.CanvasObject{heading("Overview", fmt.Sprintf("You got a %dx streak", u.streak())),
		heading("Time spent on goals", year)}
	for _, g := range u.data.Goals {
		var sum int64
		for day, s := range g.Seconds {
			if strings.HasPrefix(day, year+"-") {
				sum += s
			}
		}
		objs = append(objs, card(container.NewHBox(text(g.Name, 16, false, ink), layout.NewSpacer(), text(clock(sum), 16, false, muted))))
	}
	pick := u.dropdown([]string{"2026", "2027", "2028"}, year, func(s string) {
		u.year, _ = strconv.Atoi(s)
		u.refreshOverview()
	})
	title := text("Tasks completed", 26, false, ink)
	title.Alignment = fyne.TextAlignCenter
	objs = append(objs, title, centre(pick))
	if len(u.data.Tasks) > 0 {
		summary := container.NewVBox()
		for _, t := range u.data.Tasks {
			done, total := progress(t, u.data.FirstUse, u.year)
			pct := 0
			if total > 0 {
				pct = (done*100 + total/2) / total
			}
			summary.Add(centre(text(fmt.Sprintf("%d%%", pct), 24, false, pctColor(pct)),
				text(fmt.Sprintf("%d/%d", done, total), 13, false, muted), text(t.Name, 16, false, ink)))
		}
		objs = append(objs, card(summary), card(u.grid()))
	}
	show(u.overview, objs)
}