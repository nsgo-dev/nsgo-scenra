//go:build !windows

package main

import "os/exec"

// hideConsole does nothing where programs open no console window.
func hideConsole(*exec.Cmd) {}
