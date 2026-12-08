package main

import (
	"encoding/json"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func nativeSSID(t *testing.T, name string) wlanSSID {
	t.Helper()
	var ssid wlanSSID
	if len(name) > 32 {
		t.Fatal("overlong fixture")
	}
	ssid.Length = uint32(len(name))
	copy(ssid.Bytes[:], name)
	return ssid
}

func TestWLANWindowsABILayoutAMD64(t *testing.T) {
	var n wlanNetwork
	var b wlanRadio
	var iface wlanInterface
	if unsafe.Sizeof(n) != 628 || unsafe.Offsetof(n.SSID) != 512 || unsafe.Offsetof(n.Signal) != 604 || unsafe.Offsetof(n.Flags) != 620 {
		t.Fatalf("WLAN_AVAILABLE_NETWORK layout: size=%d fields=%d,%d,%d", unsafe.Sizeof(n), unsafe.Offsetof(n.SSID), unsafe.Offsetof(n.Signal), unsafe.Offsetof(n.Flags))
	}
	if unsafe.Sizeof(b) != 360 || unsafe.Offsetof(b.Capabilities) != 88 || unsafe.Offsetof(b.CenterKHz) != 92 || unsafe.Offsetof(b.IEOffset) != 352 {
		t.Fatalf("WLAN_BSS_ENTRY layout: size=%d fields=%d,%d,%d", unsafe.Sizeof(b), unsafe.Offsetof(b.Capabilities), unsafe.Offsetof(b.CenterKHz), unsafe.Offsetof(b.IEOffset))
	}
	if unsafe.Sizeof(iface) != 532 || unsafe.Offsetof(iface.State) != 528 {
		t.Fatal("WLAN_INTERFACE_INFO layout")
	}
}

func TestWLANInventoryAvoidsNetshLocaleAndSensitiveValues(t *testing.T) {
	home := nativeSSID(t, "خانه")
	open := nativeSSID(t, "Café")
	ambiguous := nativeSSID(t, "Same Name")
	invalid := wlanSSID{Length: 33}
	aps := buildWindowsInventory([]wlanNetwork{
		{SSID: home, BSSType: 1, NumberBSSIDs: 2, Secured: 1, Auth: 9, Signal: 55, Flags: 1},
		{SSID: home, BSSType: 1, NumberBSSIDs: 2, Secured: 1, Auth: 9, Signal: 67},
		{SSID: open, BSSType: 1, NumberBSSIDs: 1, Auth: 1, Signal: 42},
		{SSID: ambiguous, BSSType: 1, NumberBSSIDs: 1, Secured: 1, Auth: 6, Signal: 73},
		{SSID: ambiguous, BSSType: 1, NumberBSSIDs: 1, Secured: 1, Auth: 9, Signal: 81},
		{SSID: invalid, BSSType: 1, Secured: 1, Auth: 9, Signal: 99},
	}, []wlanRadio{
		{SSID: home, BSSType: 1, Capabilities: 0x10, Quality: 88, CenterKHz: 5975000, BSSID: [6]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
		{SSID: home, BSSType: 1, Capabilities: 0x10, Quality: 55, CenterKHz: 2412000},
		{SSID: open, BSSType: 1, Quality: 51, CenterKHz: 2437000},
		{SSID: ambiguous, BSSType: 1, Capabilities: 0x10, Quality: 91, CenterKHz: 5180000},
	})
	if len(aps) != 4 {
		t.Fatalf("%+v", aps)
	}
	if a := aps[0]; a.SSID != "خانه" || a.Security != "WPA3-Personal" || a.Channel != 5 || a.Band != "6 GHz" || a.FrequencyMHz != 5975 || a.Signal != 88 || a.APs != 2 || !a.Active {
		t.Fatalf("%+v", a)
	}
	if a := aps[1]; a.SSID != "Café" || a.Security != "OPEN" || a.Channel != 6 || a.Band != "2.4 GHz" || a.APs != 1 {
		t.Fatalf("%+v", a)
	}
	if aps[2].Band != "" || aps[3].Channel != 0 || aps[2].Signal != 73 || aps[3].Signal != 81 {
		t.Fatalf("ambiguous BSS must not publish guessed radio: %+v", aps[2:])
	}
	j, e := json.Marshal(aps)
	if e != nil || strings.Contains(strings.ToLower(string(j)), "bssid") || strings.Contains(string(j), "aa:bb:cc") {
		t.Fatalf("raw identifier exposed: %s (%v)", j, e)
	}
}

func TestWLANPermissionAndRadioDiagnostics(t *testing.T) {
	checks := map[windows.Errno]string{
		windows.ERROR_ACCESS_DENIED:                  "wifi_permission",
		windows.ERROR_NDIS_DOT11_POWER_STATE_INVALID: "wifi_disabled",
		windows.ERROR_NOT_FOUND:                      "wifi_adapter_unavailable",
		windows.ERROR_SERVICE_NOT_ACTIVE:             "wifi_unavailable",
	}
	for status, want := range checks {
		if got := wifiErrorCode(wlanFailure(uintptr(status))); got != want {
			t.Errorf("%v mapped to %q (%q expected)", status, got, want)
		}
	}
}
