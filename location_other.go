//go:build !windows

package main

import "errors"

func openLocationSettings() error {
	return errors.New("location settings shortcut is only available on Windows")
}
