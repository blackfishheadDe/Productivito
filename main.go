package main

import (
	"fmt"
	"image/color"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const autosaveEvery = 5 * time.Minute

type ui struct {
	app      fyne.App
	tab      int
	win      fyne.Window
	data     *Data
	path     string
	day      string
	year     int
	active   *Goal
	start    time.Time
	live     *canvas.Text // time label of the running goal
	lastSave time.Time
	count    *canvas.Text
	liveJar  *canvas.Image
	jarCount int // fireflies currently drawn in the running jar
	justDone int // task ticked just now, for its animation
	date     *canvas.Text

	edit, tasks, overview *fyne.Container
}

func main() {
	a := app.New()
	applyTheme(a, false, "")
	w := a.NewWindow("Daily Focus")
	w.SetPadded(false) // let the gradient reach the window edges
	w.Resize(fyne.NewSize(900, 640))

	path, err := dataPath()
	var data *Data
	if err == nil {
		data, err = load(path)
	}
	if err != nil {
		msg := widget.NewLabel("Could not open data.json. It was left unchanged.\n\n" + err.Error())
		msg.Wrapping = fyne.TextWrapWord
		w.SetContent(msg)
		w.ShowAndRun()
		return
	}

	applyTheme(a, data.Dark, data.Theme)
	u := &ui{app: a, tab: 1, win: w, data: data, path: path, day: today(), lastSave: time.Now(),
		year: min(max(time.Now().Year(), 2026), 2028),
		edit: container.NewVBox(), tasks: container.NewVBox(), overview: container.NewVBox()}
	body := u.content()
	u.refreshEdit()
	u.refreshViews()

	root, intro := withIntro(body)
	w.SetContent(root)
	stopSound := func() {}
	a.Lifecycle().SetOnStarted(func() {
		intro.Start()
		stopSound = playStartup(filepath.Dir(path))
	})

	quit := make(chan struct{})
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				fyne.Do(u.tick)
			case <-quit:
				return
			}
		}
	}()

	w.SetCloseIntercept(func() {
		u.stop()
		if err := save(u.path, u.data); err != nil {
			u.popup("Could not save", message(err.Error()+"\n\nQuit anyway?"), "Quit", a.Quit)
			return
		}
		a.Quit()
	})
	// Also covers quitting without closing the window (e.g. Ctrl+C).
	a.Lifecycle().SetOnStopped(func() {
		u.stop()
		_ = save(u.path, u.data)
	})
	w.ShowAndRun()
	close(quit)
	stopSound()
}

func (u *ui) content() fyne.CanvasObject {
	u.count, u.date = text("", 18, true, ink), text("", 14, false, muted)
	title := text("Daily Focus", 34, true, ink)
	names := []string{"Edit", "Tasks", "Overview"}
	pages := []fyne.CanvasObject{container.NewVScroll(u.edit), container.NewVScroll(u.tasks), container.NewVScroll(u.overview)}
	bar := container.NewGridWithColumns(len(names))
	var choose func(int)
	choose = func(i int) {
		changed := i != u.tab
		u.tab, bar.Objects = i, nil
		if changed {
			turnBackground()
			if i == 2 {
				u.refreshOverview()
			}
		}
		for j, n := range names {
			fill := mist
			if j == i {
				fill = chosen()
			}
			bar.Add(pbtn(n, fill, func() { choose(j) }))
			pages[j].Hide()
		}
		pages[i].Show()
		bar.Refresh()
	}
	choose(u.tab)
	tabs := container.NewBorder(bar, nil, nil, nil, container.NewStack(pages...))
	gear := container.NewStack(pbtn("     ", mist, u.showSettings), container.NewCenter(sprite(gear(), 2)))
	header := container.NewPadded(container.NewBorder(nil, nil, container.NewVBox(title, u.date),
		container.NewCenter(container.NewHBox(sprite(token(true), 2), u.count, gear))))
	return container.NewPadded(container.NewBorder(header, nil, nil, nil, tabs))
}

func (u *ui) flush() {
	if u.active != nil {
		u.start = addTime(u.active, u.start, time.Now().Round(0))
	}
}

func (u *ui) stop() {
	u.flush()
	u.active = nil
}

func (u *ui) persist() {
	u.flush()
	u.lastSave = time.Now()
	if err := save(u.path, u.data); err != nil {
		u.popup("Could not save", message(err.Error()), "", nil)
	}
}

func (u *ui) tick() {
	if u.day != today() { // local midnight: fresh checkboxes
		u.day = today()
		u.persist()
		u.refreshViews()
	}
	if time.Since(u.lastSave) >= autosaveEvery {
		u.persist()
		u.refreshOverview()
	}
	if u.active != nil && u.live != nil {
		u.live.Text = u.todayTime(u.active)
		u.live.Refresh()
		if n := u.fireflyCount(u.active); n != u.jarCount {
			u.jarCount = n
			u.liveJar.Image = jar(n)
			u.liveJar.Refresh()
		}
	}
}

func (u *ui) todayTime(g *Goal) string {
	s := g.Seconds[today()]
	if g == u.active {
		s += int64(time.Now().Round(0).Sub(u.start) / time.Second)
	}
	return clock(s)
}

func clock(s int64) string {
	return fmt.Sprintf("%dh %02dm %02ds", s/3600, s/60%60, s%60)
}

func text(s string, size float32, bold bool, c color.Color) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize, t.TextStyle.Bold = size, bold
	return t
}

// card puts content in a pixel frame.
func card(o fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(frame(), container.NewPadded(container.NewPadded(o)))
}

func show(c *fyne.Container, objs []fyne.CanvasObject) {
	c.Objects = objs
	c.Refresh()
}

// changed saves and redraws after the lists were edited.
func (u *ui) changed() {
	u.persist()
	u.refreshEdit()
	u.refreshViews()
}

func (u *ui) refreshHeader() {
	done := 0
	for _, t := range u.data.Tasks {
		if t.Done[u.day] {
			done++
		}
	}
	u.date.Text = time.Now().Format("Monday 2 January")
	u.date.Refresh()
	u.count.Text = fmt.Sprintf("%d/%d %s", done, len(u.data.Tasks), doneWord())
	u.count.Refresh()
}

func (u *ui) refreshViews() {
	u.refreshHeader()
	u.refreshTasks()
	u.refreshOverview()
}

func (u *ui) addRow(hint string, add func(string)) fyne.CanvasObject {
	e := widget.NewEntry()
	e.SetPlaceHolder(hint)
	submit := func() {
		if name := strings.TrimSpace(e.Text); name != "" {
			u.data.NextID++
			add(name)
			u.changed()
		}
	}
	e.OnSubmitted = func(string) { submit() }
	return card(container.NewBorder(nil, nil, nil, pbtn("Add", chosen(), submit), container.NewStack(panel(sky, false), e)))
}

func (u *ui) editRow(name *string, remove func()) fyne.CanvasObject {
	e := widget.NewEntry()
	e.SetText(*name)
	rename := func() {
		if s := strings.TrimSpace(e.Text); s != "" {
			*name = s
			u.changed()
		}
	}
	e.OnSubmitted = func(string) { rename() }
	del := pbtn("Remove", mist, func() {
		u.popup("Remove "+*name+"?", message("Its history is deleted too."), "Remove", func() {
			remove()
			u.changed()
		})
	})
	return card(container.NewBorder(nil, nil, nil, container.NewHBox(pbtn("Rename", mist, rename), del), container.NewStack(panel(sky, false), e)))
}

func (u *ui) refreshEdit() {
	d := u.data
	objs := []fyne.CanvasObject{heading("Daily tasks", "Repeat every day")}
	for _, t := range d.Tasks {
		objs = append(objs, u.editRow(&t.Name, func() {
			d.Tasks = slices.DeleteFunc(d.Tasks, func(x *Task) bool { return x == t })
		}))
	}
	objs = append(objs, u.addRow("New daily task", func(n string) {
		d.Tasks = append(d.Tasks, &Task{ID: d.NextID, Name: n, Done: map[string]bool{}})
	}), heading("Long-term goals", "Track the time you put in"))
	for _, g := range d.Goals {
		objs = append(objs, u.editRow(&g.Name, func() {
			if u.active == g {
				u.stop()
			}
			d.Goals = slices.DeleteFunc(d.Goals, func(x *Goal) bool { return x == g })
		}))
	}
	objs = append(objs, u.addRow("New long-term goal", func(n string) {
		d.Goals = append(d.Goals, &Goal{ID: d.NextID, Name: n, Seconds: map[string]int64{}})
	}))
	show(u.edit, objs)
}

// fireflyCount: one on starting, then one per five minutes today.
func (u *ui) fireflyCount(g *Goal) int {
	secs := g.Seconds[today()]
	if g == u.active {
		return 1 + int((secs+int64(time.Now().Round(0).Sub(u.start)/time.Second))/300)
	}
	return int((secs + 299) / 300)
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
				t.Done[day] = true
				u.justDone = t.ID
			}
			u.persist()
			u.refreshViews()
		})
		tap.Importance = widget.LowImportance
		picture := sprite(token(t.Done[day]), 3)
		if t.ID == u.justDone && themeName == "Starry" {
			rise(picture)
		}
		icon := container.NewStack(tap, picture)
		objs = append(objs, card(container.NewBorder(nil, nil, icon, nil, text("  "+t.Name, 20, true, ink))))
	}
	u.justDone = 0
	objs = append(objs, heading("Long-term goals", "A firefly for every five minutes"))
	for _, g := range u.data.Goals {
		spent := text(u.todayTime(g), 26, true, ink)
		glass := sprite(jar(u.fireflyCount(g)), 4)
		toggle := func() {
			same := u.active == g
			u.stop() // one timer at a time
			if !same {
				u.active, u.start = g, time.Now().Round(0)
			}
			u.persist()
			u.refreshViews()
		}
		b := pbtn("Start", chosen(), toggle)
		if g == u.active {
			b = pbtn("Stop", mix(sky, red, 0.6), toggle)
			u.live, u.liveJar = spent, glass
			u.jarCount = u.fireflyCount(g)
		}
		objs = append(objs, card(container.NewBorder(nil, nil, glass, container.NewCenter(b),
			container.NewVBox(text("  "+g.Name, 15, false, muted), container.NewHBox(text(" ", 26, false, ink), spent)))))
	}
	if len(u.data.Tasks)+len(u.data.Goals) == 0 {
		objs = append(objs, widget.NewLabel("Nothing here yet. Add tasks and goals in the Edit tab."))
	}
	show(u.tasks, objs)
}

func (u *ui) refreshOverview() {
	if u.tab != 2 { // the yearly grid is big: build it only when visible
		u.overview.Objects = nil
		return
	}
	pick := u.dropdown([]string{"2026", "2027", "2028"}, strconv.Itoa(u.year), func(s string) {
		u.year, _ = strconv.Atoi(s)
		u.refreshOverview()
	})
	summary := container.NewVBox()
	for _, t := range u.data.Tasks {
		done, total := progress(t, u.data.FirstUse, u.year)
		pct := 0
		if total > 0 {
			pct = (done*100 + total/2) / total
		}
		summary.Add(container.NewHBox(
			text(fmt.Sprintf("%d%%", pct), 24, true, ink),
			text(fmt.Sprintf("%d/%d", done, total), 13, false, muted),
			text(t.Name, 16, true, ink)))
	}
	totals := container.NewGridWithColumns(2)
	prefix := strconv.Itoa(u.year) + "-"
	for _, g := range u.data.Goals {
		var sum int64
		for day, s := range g.Seconds {
			if strings.HasPrefix(day, prefix) {
				sum += s
			}
		}
		totals.Add(card(container.NewVBox(text(clock(sum), 26, true, ink), text(g.Name, 13, false, muted))))
	}
	done := 0
	list := container.NewVBox()
	for _, t := range u.data.Tasks {
		if t.Done[u.day] {
			done++
		}
		list.Add(container.NewHBox(sprite(token(t.Done[u.day]), 2), text(t.Name, 16, false, ink)))
	}
	title := container.NewPadded(text("Overview", 34, true, ink))
	objs := []fyne.CanvasObject{title,
		heading("Today", fmt.Sprintf("%d of %d daily tasks done", done, len(u.data.Tasks))),
		card(list),
		container.NewBorder(nil, nil, nil, container.NewCenter(pick),
			heading("Tasks done in "+strconv.Itoa(u.year), "Days completed since you started")),
	}
	if len(u.data.Tasks) > 0 {
		objs = append(objs, card(summary), card(u.grid()))
	}
	show(u.overview, append(objs, heading("Time on goals", "Total for "+strconv.Itoa(u.year)), card(totals)))
}