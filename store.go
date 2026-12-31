package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const dayFmt = "2006-01-02"

type Task struct {
	ID   int             `json:"id"`
	Name string          `json:"name"`
	Done map[string]bool `json:"done"` // local date -> done
}

type Goal struct {
	ID      int              `json:"id"`
	Name    string           `json:"name"`
	Seconds map[string]int64 `json:"seconds"` // local date -> time spent
}

type Data struct {
	FirstUse string  `json:"first_use"`
	NextID   int     `json:"next_id"`
	Tasks    []*Task `json:"tasks"`
	Goals    []*Goal `json:"goals"`
	Dark     bool    `json:"dark_mode"`
	Theme    string  `json:"palette"`
	Toured   bool    `json:"toured"`
}

func today() string { return time.Now().Format(dayFmt) }

func dataPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "data.json"), nil
}

// load never replaces a file it cannot read or parse.
func load(path string) (*Data, error) {
	d := &Data{FirstUse: today()}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return d, save(path, d)
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, err
	}
	repair(d)
	return d, nil
}

// save writes a temp file first, so a crash cannot leave half a data.json.
func save(path string, d *Data) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// addTime books whole seconds per local day and returns the new start point.
func addTime(g *Goal, start, now time.Time) time.Time {
	for start.Before(now) {
		y, m, day := start.Date()
		midnight := time.Date(y, m, day+1, 0, 0, 0, 0, time.Local)
		if now.Before(midnight) {
			n := int64(now.Sub(start) / time.Second)
			g.Seconds[start.Format(dayFmt)] += n
			return start.Add(time.Duration(n) * time.Second)
		}
		g.Seconds[start.Format(dayFmt)] += int64(midnight.Sub(start) / time.Second)
		start = midnight
	}
	return start
}

// progress counts from Jan 1 or first use (whichever is later) to today or Dec 31.
func progress(t *Task, firstUse string, year int) (done, total int) {
	now := today()
	for d := time.Date(year, 1, 1, 12, 0, 0, 0, time.Local); d.Year() == year; d = d.AddDate(0, 0, 1) {
		k := d.Format(dayFmt)
		if k < firstUse || k > now {
			continue
		}
		total++
		if t.Done[k] {
			done++
		}
	}
	return
}

// repair fills in maps that a hand-edited or older file may lack.
func repair(d *Data) {
	for _, t := range d.Tasks {
		if t.Done == nil {
			t.Done = map[string]bool{}
		}
	}
	for _, g := range d.Goals {
		if g.Seconds == nil {
			g.Seconds = map[string]int64{}
		}
	}
}