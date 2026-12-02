package job

import (
	"os/exec"
	"syscall"
)

const (
	createNewProcessGroup  = 0x00000200
	createNoWindow         = 0x08000000
	createBreakawayFromJob = 0x01000000
	stillActive            = 259
	processQueryLimited    = 0x1000
)

// startDetached starts name with args in dir, in its own process group with a hidden console and
// outside the caller's job object when the job allows it, so it outlives the Bash call. A job that
// forbids breakaway gets a second try without it, and a note.
func startDetached(name string, args []string, dir string) (*exec.Cmd, string, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNewProcessGroup | createNoWindow | createBreakawayFromJob,
		HideWindow:    true,
	}
	if err := c.Start(); err == nil {
		return c, "", nil
	}
	c = exec.Command(name, args...)
	c.Dir = dir
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | createNoWindow, HideWindow: true}
	if err := c.Start(); err != nil {
		return nil, "", err
	}
	return c, "the caller's job object forbids breakaway: the job may stop when this shell ends", nil
}

// Alive reports whether the process is still running.
func Alive(pid int) bool {
	h, err := syscall.OpenProcess(processQueryLimited, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == stillActive
}
