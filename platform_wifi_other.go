//go:build !linux && !windows

package main

import "context"

func osWiFiInventory(context.Context, bool) ([]wifi, error) { return nil, wifiUnavailable }
