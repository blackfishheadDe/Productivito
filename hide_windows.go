package main

import (
	"os/exec"
	"syscall"
)

// hide stops a console window from flashing up.
func hide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }