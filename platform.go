package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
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
	return osOutputWait(ctx, 3500*time.Millisecond, name, args...)
}

func osOutputWait(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	configureSubprocess(cmd)
	b, e := cmd.Output()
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

type wifiInventoryError struct{ code, detail string }

func (e wifiInventoryError) Error() string { return e.detail }

var (
	wifiPermission  = wifiInventoryError{"wifi_permission", "The operating system denied access to the Wi-Fi list."}
	wifiNoAdapter   = wifiInventoryError{"wifi_adapter_unavailable", "No Wi-Fi adapter was reported."}
	wifiDisabled    = wifiInventoryError{"wifi_disabled", "The operating system reports Wi-Fi is turned off."}
	wifiNone        = wifiInventoryError{"wifi_none", "No nearby networks have been reported yet."}
	wifiUnavailable = wifiInventoryError{"wifi_unavailable", "The operating system Wi-Fi service is unavailable."}
)

func wifiErrorCode(err error) string {
	var e wifiInventoryError
	if errors.As(err, &e) {
		return e.code
	}
	return wifiUnavailable.code
}

func findWiFi(ctx context.Context) ([]wifi, error)        { return osWiFiInventory(ctx, false) }
func findWiFiRefresh(ctx context.Context) ([]wifi, error) { return osWiFiInventory(ctx, true) }

func linuxWiFiInventory(ctx context.Context, refresh bool) ([]wifi, error) {
	return linuxInventoryWith(ctx, refresh, osOutputWait)
}

func linuxInventoryWith(ctx context.Context, refresh bool,
	run func(context.Context, time.Duration, string, ...string) (string, error)) ([]wifi, error) {
	rescan, duration := "no", 3500*time.Millisecond
	if refresh {
		rescan, duration = "yes", 10*time.Second
	}
	out, err := run(ctx, duration, "env", "LC_ALL=C", "nmcli", "-t", "-e", "yes", "-f",
		"IN-USE,SSID,SIGNAL,SECURITY,BSSID,CHAN,FREQ", "device", "wifi", "list", "--rescan", rescan)
	nets := linuxWiFi(out)
	if err == nil && len(nets) > 0 {
		return nets, nil
	}
	if linuxWiFiPermission(err) {
		return nil, wifiPermission
	}

	radio, radioErr := run(ctx, 2500*time.Millisecond, "env", "LC_ALL=C", "nmcli", "-t", "radio", "wifi")
	if radioErr == nil && strings.TrimSpace(radio) == "disabled" {
		return nil, wifiDisabled
	}
	devices, devErr := run(ctx, 2500*time.Millisecond, "env", "LC_ALL=C", "nmcli", "-t", "-e", "yes",
		"-f", "DEVICE,TYPE,STATE", "device", "status")
	if devErr == nil {
		wireless := false
		for _, line := range strings.Split(devices, "\n") {
			f := splitNM(strings.TrimSuffix(line, "\r"))
			if len(f) == 3 && f[1] == "wifi" {
				wireless = true
				break
			}
		}
		if !wireless {
			return nil, wifiNoAdapter
		}
	}
	if err != nil {
		return nil, wifiUnavailable
	}
	return nil, wifiNone
}

func linuxWiFiPermission(err error) bool {
	var e *exec.ExitError
	if !errors.As(err, &e) {
		return errors.Is(err, os.ErrPermission)
	}
	s := strings.ToLower(string(e.Stderr))
	return strings.Contains(s, "not authorized") || strings.Contains(s, "permission denied") ||
		strings.Contains(s, "not permitted") || strings.Contains(s, "insufficient privilege")
}

// radioObservation keeps the adapter-reported AP identity inside the parser.
// Only a count of distinct valid BSSIDs is exposed in the network list.
type radioObservation struct {
	wifi
	bssid string
}

func parseBSSID(s string) string {
	id, err := net.ParseMAC(strings.TrimSpace(s))
	if err != nil || len(id) != 6 || id[0]&1 != 0 || id.String() == "00:00:00:00:00:00" {
		return ""
	}
	return id.String()
}

func parseSignal(s string) int {
	level, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	if err != nil || level < 0 || level > 100 {
		return -1
	}
	return level
}

func parseChannel(s string) int {
	channel, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || channel < 1 || channel > 233 {
		return 0
	}
	return channel
}

func parseFrequency(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), "mhz")))
	if err != nil || frequencyBand(n) == "" {
		return 0
	}
	return n
}

func frequencyBand(f int) string {
	switch {
	case f >= 2400 && f <= 2500:
		return "2.4 GHz"
	case f >= 4900 && f < 5925:
		return "5 GHz"
	case f >= 5925 && f <= 7125:
		return "6 GHz"
	case f >= 57000 && f <= 71000:
		return "60 GHz"
	}
	return ""
}

func parseBand(s string) string {
	switch strings.ToLower(strings.Join(strings.Fields(s), " ")) {
	case "2.4 ghz", "2,4 ghz", "2.4ghz":
		return "2.4 GHz"
	case "5 ghz", "5ghz":
		return "5 GHz"
	case "6 ghz", "6ghz":
		return "6 GHz"
	case "60 ghz", "60ghz":
		return "60 GHz"
	}
	return ""
}

func linuxWiFi(out string) []wifi {
	n := []radioObservation{}
	for _, line := range strings.Split(out, "\n") {
		f := splitNM(strings.TrimSuffix(line, "\r"))
		if (len(f) != 7 && len(f) != 4) || strings.TrimSpace(f[1]) == "" {
			continue
		}
		sec := strings.TrimSpace(f[3])
		if sec == "--" || sec == "" {
			sec = "OPEN"
		}
		o := radioObservation{wifi: wifi{SSID: f[1], Signal: parseSignal(f[2]), Security: sec, Active: f[0] == "*"}}
		if len(f) == 7 {
			o.bssid = parseBSSID(f[4])
			o.Channel = parseChannel(f[5])
			o.FrequencyMHz = parseFrequency(f[6])
			o.Band = frequencyBand(o.FrequencyMHz)
		}
		n = append(n, o)
	}
	return collapseRadios(n)
}

var ssidLine = regexp.MustCompile(`^\s*SSID\s+\d+\s*:\s*(.*?)\s*$`)
var ssidActive = regexp.MustCompile(`^\s*SSID\s*:\s*(.*?)\s*$`)
var bssidLine = regexp.MustCompile(`(?i)^\s*BSSID\s+\d+\s*:\s*(.*?)\s*$`)
var radioField = regexp.MustCompile(`^\s*([A-Za-z ]+)\s*:\s*(.*?)\s*$`)

func windowsWiFi(out string) []wifi {
	n := []radioObservation{}
	var ssid, security string
	var radios []radioObservation
	var current radioObservation
	foundRadio := false
	flushRadio := func() {
		if foundRadio {
			if current.FrequencyMHz != 0 {
				observed := frequencyBand(current.FrequencyMHz)
				if current.Band == "" {
					current.Band = observed
				} else if observed != current.Band {
					// Conflicting fields are not a basis for a guessed band/frequency.
					current.Band = ""
					current.FrequencyMHz = 0
				}
			}
			radios = append(radios, current)
		}
	}
	flushNetwork := func() {
		if ssid == "" {
			return
		}
		flushRadio()
		if len(radios) == 0 {
			radios = append(radios, current)
		}
		if strings.EqualFold(security, "open") {
			security = "OPEN"
		}
		for _, o := range radios {
			o.SSID, o.Security = ssid, security
			n = append(n, o)
		}
	}
	for _, l := range strings.Split(out, "\n") {
		if m := ssidLine.FindStringSubmatch(l); m != nil {
			flushNetwork()
			ssid, security, radios = m[1], "", nil
			current, foundRadio = radioObservation{wifi: wifi{Signal: -1}}, false
			continue
		}
		if ssid == "" {
			continue
		}
		if m := bssidLine.FindStringSubmatch(l); m != nil {
			flushRadio()
			current = radioObservation{wifi: wifi{Signal: -1}, bssid: parseBSSID(m[1])}
			foundRadio = true
			continue
		}
		m := radioField.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(m[1])) {
		case "authentication":
			security = m[2]
		case "signal":
			current.Signal = parseSignal(m[2])
		case "channel":
			if foundRadio {
				current.Channel = parseChannel(m[2])
			}
		case "frequency":
			if foundRadio {
				current.FrequencyMHz = parseFrequency(m[2])
			}
		case "band":
			if foundRadio {
				current.Band = parseBand(m[2])
			}
		}
	}
	flushNetwork()
	return collapseRadios(n)
}

func collapseRadios(n []radioObservation) []wifi {
	type group struct {
		wifi
		bssids       map[string]bool
		unknownBSSID bool
	}
	groups := []group{}
	seen := map[[2]string]int{}
	for _, r := range n {
		key := [2]string{r.SSID, r.Security}
		k, ok := seen[key]
		if !ok {
			if len(groups) == 120 {
				continue
			}
			k = len(groups)
			seen[key] = k
			groups = append(groups, group{wifi: r.wifi, bssids: map[string]bool{}})
		}
		g := &groups[k]
		active := g.Active || r.Active
		if g.Signal < r.Signal {
			g.wifi = r.wifi
		}
		g.Active = active
		if r.bssid == "" {
			g.unknownBSSID = true
		} else {
			g.bssids[r.bssid] = true
		}
	}
	out := make([]wifi, 0, len(groups))
	for _, g := range groups {
		if !g.unknownBSSID {
			g.APs = len(g.bssids)
		}
		out = append(out, g.wifi)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Active != out[j].Active {
			return out[i].Active
		}
		return out[i].Signal > out[j].Signal
	})
	return out
}
