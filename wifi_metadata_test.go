package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLinuxMetadataGroupsBySSIDAndSecurity(t *testing.T) {
	input := `*:Home\:lab:51:WPA2:02\:aa\:cc\:44\:55\:01:6:2437 MHz
:Home\:lab:91:WPA2:02\:aa\:cc\:44\:55\:02:36:5180 MHz
:Home\:lab:70:WPA2:02\:AA\:CC\:44\:55\:02:36:5180 MHz
:Home\:lab:91:WPA2:02\:aa\:cc\:44\:55\:03:5:5975 MHz
:Home\:lab:58:WPA3:02\:aa\:cc\:44\:55\:04:5:5975 MHz
:bad\\name:151:--:malformed:999:bogus
::91:WPA2:02\:aa\:cc\:44\:55\:12:6:2437 MHz
:mixed:21:WPA2:02\:aa\:cc\:44\:55\:05:1:2412 MHz
:mixed:19:WPA2:--:1:2412 MHz
:truncated:3:WPA2:missing
`
	got := linuxWiFi(input)
	want := []wifi{
		{SSID: "Home:lab", Signal: 91, Security: "WPA2", Active: true, Channel: 36, Band: "5 GHz", FrequencyMHz: 5180, APs: 3},
		{SSID: "Home:lab", Signal: 58, Security: "WPA3", Channel: 5, Band: "6 GHz", FrequencyMHz: 5975, APs: 1},
		{SSID: "mixed", Signal: 21, Security: "WPA2", Channel: 1, Band: "2.4 GHz", FrequencyMHz: 2412},
		{SSID: `bad\name`, Signal: -1, Security: "OPEN"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("row %d: got %+v; want %+v", i, got[i], want[i])
		}
	}
	raw, e := json.Marshal(got)
	if e != nil || strings.Contains(strings.ToLower(string(raw)), "02:aa:cc") || strings.Contains(string(raw), "bssid") {
		t.Fatalf("radio identifiers exposed: %s (%v)", raw, e)
	}
}

func TestWindowsMetadataKeepsOneStrongestRadioAndNeverGuessesBand(t *testing.T) {
	raw := `Interface name : Wi-Fi

SSID 1 : Mixed
    Authentication : WPA3-Personal
    BSSID 1 : 02:aa:cc:44:55:01
         Signal : 81%
         Band : 6 GHz
         Channel : 5
         Frequency : 5975 MHz
    BSSID 2 : 02:aa:cc:44:55:02
         Signal : 50%
         Band : 2.4 GHz
         Channel : 5
    BSSID 3 : 02:AA:CC:44:55:02
         Signal : 49%
         Band : 5 GHz
         Channel : 36
    BSSID 4 : 02:aa:cc:44:55:03
         Signal : 81%
         Band : 5 GHz
         Channel : 149
SSID 2 : Ambiguous
    Authentication : WPA2-Personal
    BSSID 1 : 02:aa:cc:44:55:04
         Signal : 67%
         Channel : 5
         Channel utilization : 98%
SSID 3 : Conflict
    Authentication : Open
    BSSID 1 : 02:aa:cc:44:55:05
         Signal : 31%
         Channel : 5
         Band : 2.4 GHz
         Frequency: 5975 MHz
SSID 4 : Missing radio
    Authentication : Open
    Signal : 23%
SSID 5 : 
    Authentication : WPA3-Personal
    BSSID 1 : 02:aa:cc:44:55:06
         Signal : 99%
`
	got := windowsWiFi(strings.ReplaceAll(raw, "\n", "\r\n"))
	want := []wifi{
		{SSID: "Mixed", Signal: 81, Security: "WPA3-Personal", Channel: 5, Band: "6 GHz", FrequencyMHz: 5975, APs: 3},
		{SSID: "Ambiguous", Signal: 67, Security: "WPA2-Personal", Channel: 5, APs: 1},
		{SSID: "Conflict", Signal: 31, Security: "OPEN", Channel: 5, APs: 1},
		{SSID: "Missing radio", Signal: 23, Security: "OPEN"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("row %d: got %+v; want %+v", i, got[i], want[i])
		}
	}
}

func TestWindowsLocalizedLabelsOmitUnrecognizedMetadata(t *testing.T) {
	raw := `SSID 1 : Cafe
 BSSID 1 : 02:aa:cc:44:55:01
 Canal : 5
 Auslastung : 85%
 Signalstärke : 40%
 Frequency : 7777 MHz
 Authentication : WPA2-Personal
SSID 2 : No valid radio
 BSSID 1 : ff:ff:ff:ff:ff:ff
 Signal : 101%
 Channel : -1
 Band : 7 GHz
`
	got := windowsWiFi(raw)
	want := []wifi{
		{SSID: "Cafe", Signal: -1, Security: "WPA2-Personal", APs: 1},
		{SSID: "No valid radio", Signal: -1},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("row %d: got %+v; want %+v", i, got[i], want[i])
		}
	}
}
