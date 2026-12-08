package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLinuxCachedAndExplicitRefresh(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		calls := 0
		r, e := linuxInventoryWith(context.Background(), refresh, func(_ context.Context, _ time.Duration, cmd string, args ...string) (string, error) {
			calls++
			if cmd != "env" || strings.Join(args[:2], " ") != "LC_ALL=C nmcli" || args[len(args)-2] != "--rescan" {
				t.Fatal(cmd, args)
			}
			want := "no"
			if refresh {
				want = "yes"
			}
			if args[len(args)-1] != want {
				t.Fatalf("%v != %q", args, want)
			}
			return `*:خانه:91:WPA2:02\:aa\:cc\:44\:55\:02:36:5180 MHz`, nil
		})
		if e != nil || len(r) != 1 || r[0].SSID != "خانه" || calls != 1 {
			t.Fatalf("%+v %v %d", r, e, calls)
		}
	}
}

func TestLinuxInventoryDistinguishesUnavailableAndNoNetworks(t *testing.T) {
	cases := []struct {
		listErr              error
		radio, devices, want string
	}{
		{nil, "enabled", "wlan0:wifi:disconnected", "wifi_none"},
		{nil, "disabled", "wlan0:wifi:disconnected", "wifi_disabled"},
		{nil, "enabled", "eth0:ethernet:connected", "wifi_adapter_unavailable"},
		{os.ErrPermission, "enabled", "wlan0:wifi:disconnected", "wifi_permission"},
		{os.ErrNotExist, "enabled", "wlan0:wifi:unavailable", "wifi_unavailable"},
	}
	for _, c := range cases {
		_, e := linuxInventoryWith(context.Background(), true, func(_ context.Context, _ time.Duration, _ string, args ...string) (string, error) {
			tail := strings.Join(args, " ")
			switch {
			case strings.Contains(tail, "wifi list"):
				return "", c.listErr
			case strings.HasSuffix(tail, "radio wifi"):
				return c.radio, nil
			case strings.HasSuffix(tail, "device status"):
				return c.devices, nil
			}
			t.Fatalf("unexpected call %s", tail)
			return "", nil
		})
		if got := wifiErrorCode(e); got != c.want {
			t.Errorf("%+v gave %q", c, got)
		}
	}
}
