package main

import (
	"os/exec"
	"syscall"
)

// lowPriority: processo senza finestra della console e con priorità bassa,
// così Ping e il resto del PC restano reattivi mentre trascrive.
func lowPriority(cmd *exec.Cmd) {
	const createNoWindow, belowNormal = 0x08000000, 0x00004000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | belowNormal}
}

func afterStart(cmd *exec.Cmd) {}
