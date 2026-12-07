package main

import (
	"os"
	"os/exec"
	"strconv"
)

// gotestPrepare readies go test to be ended with its children; on Windows taskkill /T finds them.
func gotestPrepare(c *exec.Cmd) {}

// gotestKill ends go test and every process it started (the test binaries) with taskkill /T /F,
// or go test alone when taskkill fails.
func gotestKill(p *os.Process) error {
	if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run(); err != nil {
		if kerr := p.Kill(); kerr != nil {
			return err
		}
	}
	return nil
}
