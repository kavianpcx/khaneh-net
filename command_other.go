//go:build !windows

package main

import "os/exec"

func configureSubprocess(*exec.Cmd) {}
