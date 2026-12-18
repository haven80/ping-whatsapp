//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

func lowPriority(cmd *exec.Cmd) {}

// afterStart abbassa la priorità (nice 10), per non rallentare il resto del PC.
func afterStart(cmd *exec.Cmd) {
	if cmd.Process != nil {
		syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, 10)
	}
}
