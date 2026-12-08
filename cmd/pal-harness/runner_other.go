//go:build !windows

package main

// localPasswordInfo reads local accounts on Windows only.
func localPasswordInfo(user string) (runnerPw, error) {
	return runnerPw{}, errNotWindows
}
