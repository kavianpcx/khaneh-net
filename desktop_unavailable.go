//go:build !windows && (!linux || !native || !cgo)

package main

import "errors"

func runDesktop(string) error {
	return errors.New("Khaneh Net: this build has no desktop engine; use a Windows or native Linux release, or use explicit --no-browser CLI mode")
}
