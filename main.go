package main

import (
	"fmt"
	"image/color"
	"path/filepath"
	"strconv"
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
	step     int // tutorial step, -1 when off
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
	u := &ui{step: -1, app: a, tab: 1, win: w, data: data, path: path, day: today(), lastSave: time.Now(),
		year: min(max(time.Now().Year(), 2026), 2028),
		edit: container.NewVBox(), tasks: container.NewVBox(), overview: container.NewVBox()}
	if !data.Toured {
		u.step = 0
	}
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
		if was, _ := strconv.Atoi(u.day[:4]); u.year == min(max(was, 2026), 2028) {
			u.year = min(max(time.Now().Year(), 2026), 2028) // follow New Year
		}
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




// fireflyCount: one on starting, then one per five minutes today.
func (u *ui) fireflyCount(g *Goal) int {
	secs := g.Seconds[today()]
	if g == u.active {
		return 1 + int((secs+int64(time.Now().Round(0).Sub(u.start)/time.Second))/300)
	}
	return int((secs + 299) / 300)
}