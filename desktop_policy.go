package main

import (
	"net"
	"net/url"
)

// sameDesktopOrigin restricts the native engine to its own numeric loopback
// listener. The HTTP handler still independently enforces Host, same-origin
// and per-process CSRF for requests, just as in explicit CLI mode.
func sameDesktopOrigin(raw, expected string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.User != nil || u.Scheme != "http" {
		return false
	}
	base, err := url.Parse(expected)
	if err != nil || base.Scheme != "http" || base.User != nil || u.Host != base.Host {
		return false
	}
	host, port, err := net.SplitHostPort(u.Host)
	return err == nil && host == "127.0.0.1" && port != ""
}
