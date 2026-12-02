//go:build !windows

package job

import (
	"errors"
	"os/exec"
	"syscall"
)

// startDetached starts name with args in dir, in a session of its own, so it outlives the caller's shell.
func startDetached(name string, args []string, dir string) (*exec.Cmd, string, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return nil, "", err
	}
	return c, "", nil
}

// Alive reports whether the process is still running.
func Alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
