//go:build !windows

package osu

import "os/exec"

func hideConsoleWindow(_ *exec.Cmd) {}
