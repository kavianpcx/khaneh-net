package main

import "context"

func osWiFiInventory(ctx context.Context, refresh bool) ([]wifi, error) {
	return linuxWiFiInventory(ctx, refresh)
}
