package main

import "golang.org/x/sys/windows"

func openLocationSettings() error {
	verb, _ := windows.UTF16PtrFromString("open")
	uri, _ := windows.UTF16PtrFromString("ms-settings:privacy-location")
	return windows.ShellExecute(0, verb, uri, nil, nil, 1)
}
