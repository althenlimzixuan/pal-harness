//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// gotestPrepare starts go test in a process group of its own, so its children can be ended with it.
func gotestPrepare(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.Setpgid = true
}

// gotestKill ends go test's process group: go test and the test binaries it started.
func gotestKill(p *os.Process) error {
	return syscall.Kill(-p.Pid, syscall.SIGKILL)
}
