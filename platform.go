package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func osOutput(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()
	b, e := exec.CommandContext(ctx, name, args...).Output()
	if e != nil {
		return "", e
	}
	return strings.ToValidUTF8(string(b), "�"), nil
}
func refused(e error) bool {
	if errors.Is(e, syscall.ECONNREFUSED) {
		return true
	}
	return runtime.GOOS == "windows" && errors.Is(e, syscall.Errno(10061))
}

type routeRow struct {
	Gateway string `json:"gateway"`
	Device  string `json:"dev"`
	Metric  int    `json:"metric"`
	Index   int    `json:"index"`
	Profile string `json:"profile"`
}

func findRoute(ctx context.Context) (target, error) {
	var out string
	var e error
	switch runtime.GOOS {
	case "linux":
		out, e = osOutput(ctx, "ip", "-4", "-j", "route", "show", "default")
		if e != nil {
			return target{}, noRoute
		}
	case "windows":
		out, e = osOutput(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$routes = @(
 Get-NetRoute -AddressFamily IPv4 -DestinationPrefix '0.0.0.0/0' -PolicyStore ActiveStore -ErrorAction Stop | ForEach-Object {
  $r=$_
  $i=Get-NetIPInterface -AddressFamily IPv4 -InterfaceIndex $r.InterfaceIndex -ErrorAction SilentlyContinue | Select-Object -First 1
  $a=Get-NetAdapter -ErrorAction SilentlyContinue | Where-Object ifIndex -eq $r.InterfaceIndex | Select-Object -First 1
  if ($i -and $i.ConnectionState -eq 'Connected') {
   $wifi = $a -and ($a.NdisPhysicalMedium -eq 9 -or $a.NdisPhysicalMedium -eq 1)
   @{gateway=$r.NextHop; metric=[int]$r.RouteMetric+[int]$i.InterfaceMetric; index=[int]$r.InterfaceIndex; profile=[string](Get-NetConnectionProfile -InterfaceIndex $r.InterfaceIndex -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty Name); dev=$(if($wifi){'wifi'}else{'other'})}
  }
 }
)
ConvertTo-Json -Compress -InputObject $routes
`)
		if e != nil {
			return target{}, noRoute
		}
	default:
		return target{}, noRoute
	}
	var rows []routeRow
	if json.Unmarshal([]byte(out), &rows) != nil {
		return target{}, noRoute
	}
	row, ok := chooseRow(rows)
	if !ok {
		return target{}, noRoute
	}
	g, e := netip.ParseAddr(row.Gateway)
	if e != nil || !homeIP(g) {
		return target{}, noRoute
	}
	var iface *net.Interface
	if runtime.GOOS == "windows" {
		if row.Device != "wifi" || row.Index < 1 || row.Profile == "" {
			return target{}, noRoute
		}
		iface, e = net.InterfaceByIndex(row.Index)
	} else {
		active, err := osOutput(ctx, "env", "LC_ALL=C", "nmcli", "-t", "-e", "yes", "-f", "DEVICE,TYPE,STATE,CONNECTION", "device", "status")
		if err != nil {
			return target{}, noRoute
		}
		row.Profile = wifiProfile(active, row.Device)
		if row.Profile == "" {
			return target{}, noRoute
		}
		iface, e = net.InterfaceByName(row.Device)
	}
	if e != nil || iface.Flags&net.FlagUp == 0 {
		return target{}, noRoute
	}
	addresses, e := iface.Addrs()
	if e != nil {
		return target{}, noRoute
	}
	for _, a := range addresses {
		p, e := netip.ParsePrefix(a.String())
		if e == nil && homeIP(p.Addr()) && p.Addr() != g && p.Contains(g) {
			return target{ip: g, source: p.Addr(), device: iface.Name, profile: row.Profile}, nil
		}
	}
	return target{}, noRoute
}
func chooseRow(rows []routeRow) (routeRow, bool) {
	if len(rows) == 0 {
		return routeRow{}, false
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Metric < rows[j].Metric })
	if len(rows) > 1 && rows[0].Metric == rows[1].Metric && rows[0] != rows[1] {
		return routeRow{}, false
	}
	return rows[0], true
}

// nmcli escapes both colons and backslashes in terse mode.
func splitNM(s string) []string {
	var fields []string
	var b strings.Builder
	esc := false
	for _, r := range s {
		if esc {
			b.WriteRune(r)
			esc = false
			continue
		}
		if r == '\\' {
			esc = true
			continue
		}
		if r == ':' {
			fields = append(fields, b.String())
			b.Reset()
			continue
		}
		b.WriteRune(r)
	}
	if esc {
		b.WriteByte('\\')
	}
	return append(fields, b.String())
}
func wifiProfile(out, device string) string {
	for _, line := range strings.Split(out, "\n") {
		f := splitNM(strings.TrimSuffix(line, "\r"))
		if len(f) == 4 && f[0] == device && f[1] == "wifi" && f[2] == "connected" && f[3] != "--" {
			return f[3]
		}
	}
	return ""
}
func findWiFi(ctx context.Context) ([]wifi, error) {
	switch runtime.GOOS {
	case "linux":
		out, e := osOutput(ctx, "env", "LC_ALL=C", "nmcli", "-t", "-e", "yes", "-f", "IN-USE,SSID,SIGNAL,SECURITY", "device", "wifi", "list", "--rescan", "no")
		if e != nil {
			return nil, errOS
		}
		return linuxWiFi(out), nil
	case "windows":
		out, e := osOutput(ctx, "netsh.exe", "wlan", "show", "networks", "mode=bssid")
		if e != nil {
			return nil, errOS
		}
		n := windowsWiFi(out)
		if len(n) == 0 {
			return n, errors.New("هیچ شبکهٔ قابل‌نمایشی برنگشت. در ویندوز دسترسی Location و روشن بودن Wi-Fi را بررسی کنید.")
		}
		if status, e := osOutput(ctx, "netsh.exe", "wlan", "show", "interfaces"); e == nil {
			for _, line := range strings.Split(status, "\n") {
				if m := ssidActive.FindStringSubmatch(line); m != nil {
					for i := range n {
						n[i].Active = n[i].SSID == strings.TrimSpace(m[1])
					}
					break
				}
			}
		}
		return n, nil
	default:
		return nil, errOS
	}
}
func linuxWiFi(out string) []wifi {
	n := []wifi{}
	for _, line := range strings.Split(out, "\n") {
		f := splitNM(strings.TrimSuffix(line, "\r"))
		if len(f) != 4 || strings.TrimSpace(f[1]) == "" {
			continue
		}
		level, e := strconv.Atoi(f[2])
		if e != nil || level < 0 || level > 100 {
			level = -1
		}
		sec := strings.TrimSpace(f[3])
		if sec == "--" || sec == "" {
			sec = "OPEN"
		}
		n = append(n, wifi{SSID: f[1], Signal: level, Security: sec, Active: f[0] == "*"})
	}
	return collapse(n)
}

var ssidLine = regexp.MustCompile(`^\s*SSID\s+\d+\s*:\s*(.*?)\s*$`)
var ssidActive = regexp.MustCompile(`^\s*SSID\s*:\s*(.*?)\s*$`)
var pct = regexp.MustCompile(`:\s*(\d{1,3})\s*%\s*$`)
var authLine = regexp.MustCompile(`(?i)^\s*Authentication\s*:\s*(.*?)\s*$`)

func windowsWiFi(out string) []wifi {
	n := []wifi{}
	idx := -1
	for _, l := range strings.Split(out, "\n") {
		if m := ssidLine.FindStringSubmatch(l); m != nil {
			idx = -1
			if m[1] != "" {
				n = append(n, wifi{SSID: m[1], Signal: -1})
				idx = len(n) - 1
			}
			continue
		}
		if idx < 0 {
			continue
		}
		if m := pct.FindStringSubmatch(l); m != nil {
			p, e := strconv.Atoi(m[1])
			if e == nil && p >= 0 && p <= 100 && p > n[idx].Signal {
				n[idx].Signal = p
			}
		}
		if m := authLine.FindStringSubmatch(l); m != nil {
			n[idx].Security = m[1]
		}
	}
	return collapse(n)
}
func collapse(n []wifi) []wifi {
	out := []wifi{}
	seen := map[[2]string]int{}
	for _, w := range n {
		key := [2]string{w.SSID, w.Security}
		if k, ok := seen[key]; ok {
			out[k].Active = out[k].Active || w.Active
			if out[k].Signal < w.Signal {
				out[k].Signal = w.Signal
			}
			continue
		}
		if len(out) == 120 {
			break
		}
		seen[key] = len(out)
		out = append(out, w)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Active != out[j].Active {
			return out[i].Active
		}
		return out[i].Signal > out[j].Signal
	})
	return out
}
