package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Windows' own media player, started through PowerShell.
const winPlay = `Add-Type -AssemblyName PresentationCore
$p = New-Object System.Windows.Media.MediaPlayer
$p.Open([uri]$env:DF_SOUND)
for ($i = 0; $i -lt 50 -and -not $p.NaturalDuration.HasTimeSpan; $i++) { Start-Sleep -Milliseconds 100 }
$p.Play()
if ($p.NaturalDuration.HasTimeSpan) { Start-Sleep -Milliseconds ($p.NaturalDuration.TimeSpan.TotalMilliseconds + 300) }`

// The name is case-sensitive on Linux.
const soundFile = "startupSound.mp3"

func player(file string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", winPlay)
		c.Env = append(os.Environ(), "DF_SOUND="+file)
		return c
	}
	options := [][]string{
		{"ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet"},
		{"mpv", "--no-video", "--really-quiet"},
		{"pw-play"},
		{"paplay"},
	}
	for _, o := range options {
		if _, err := exec.LookPath(o[0]); err == nil {
			return exec.Command(o[0], append(o[1:], file)...)
		}
	}
	return nil
}

// playStartup plays the sound in the background and returns a way to stop it.
// A missing file or player never stops the app from opening.
func playStartup(dir string) (stop func()) {
	stop = func() {}
	file := filepath.Join(dir, "sounds", soundFile)
	if _, err := os.Stat(file); err != nil {
		log.Println("no startup sound:", err)
		return
	}
	c := player(file)
	if c == nil {
		log.Println("no audio player found")
		return
	}
	hide(c)
	if err := c.Start(); err != nil {
		log.Println("could not play sound:", err)
		return
	}
	go c.Wait()
	return func() { _ = c.Process.Kill() }
}