package main

import (
	"context"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	wlanAPI       = windows.NewLazySystemDLL("wlanapi.dll")
	wlanOpen      = wlanAPI.NewProc("WlanOpenHandle")
	wlanClose     = wlanAPI.NewProc("WlanCloseHandle")
	wlanEnums     = wlanAPI.NewProc("WlanEnumInterfaces")
	wlanFree      = wlanAPI.NewProc("WlanFreeMemory")
	wlanAvailable = wlanAPI.NewProc("WlanGetAvailableNetworkList")
	wlanBSS       = wlanAPI.NewProc("WlanGetNetworkBssList")
	wlanScan      = wlanAPI.NewProc("WlanScan")
	wlanRegister  = wlanAPI.NewProc("WlanRegisterNotification")
)

const (
	maxWLANInterfaces = 64
	maxWLANEntries    = 2048
	maxWLANListBytes  = 8 << 20
	wlanACM           = 8
	wlanScanComplete  = 7
	wlanScanFailed    = 8
)

// Native WLAN ABI, Microsoft WLAN_INTERFACE_INFO, DOT11_SSID,
// WLAN_AVAILABLE_NETWORK and WLAN_BSS_ENTRY. Direct parsing avoids localized
// netsh column labels and does not need stored profiles or their credentials.
type wlanSSID struct {
	Length uint32
	Bytes  [32]byte
}

func (s wlanSSID) key() string {
	if s.Length == 0 || s.Length > 32 {
		return ""
	}
	return string(s.Bytes[:s.Length])
}

type wlanInterface struct {
	ID          windows.GUID
	Description [256]uint16
	State       uint32
}

type wlanNetwork struct {
	ProfileName                                                       [256]uint16
	SSID                                                              wlanSSID
	BSSType, NumberBSSIDs, Connectable, Reason, PhyCount              uint32
	PhysicalTypes                                                     [8]uint32
	MorePhysicalTypes, Signal, Secured, Auth, Cipher, Flags, Reserved uint32
}

type wlanRadio struct {
	SSID                     wlanSSID
	PhyID                    uint32
	BSSID                    [6]byte
	_                        [2]byte
	BSSType, PhyType         uint32
	RSSI                     int32
	Quality                  uint32
	InRegDomain              byte
	_                        byte
	BeaconPeriod             uint16
	_                        uint32
	Timestamp, HostTimestamp uint64
	Capabilities             uint16
	_                        [2]byte
	CenterKHz                uint32
	RateLength               uint32
	Rates                    [126]uint16
	IEOffset, IESize         uint32
}

type wlanListHeader struct{ Count, Index uint32 }
type wlanBSSHeader struct{ TotalSize, Count uint32 }
type wlanNotice struct {
	Source, Code uint32
	ID           windows.GUID
}

var wlanScanWaiters sync.Map
var wlanScanSequence atomic.Uint64
var wlanScanCallback = windows.NewCallback(func(addr unsafe.Pointer, key uintptr) uintptr {
	if addr == nil {
		return 0
	}
	slot, ok := wlanScanWaiters.Load(key)
	if !ok {
		return 0
	}
	// Only the fixed prefix of the notification is used; its data payload is
	// not read. The memory belongs to wlanapi during the callback.
	n := *(*wlanNotice)(addr)
	if n.Source != wlanACM || (n.Code != wlanScanComplete && n.Code != wlanScanFailed) {
		return 0
	}
	select {
	case slot.(chan wlanNotice) <- n:
	default:
	}
	return 0
})

func wlanFailure(n uintptr) error {
	switch windows.Errno(n) {
	case windows.ERROR_ACCESS_DENIED:
		return wifiPermission
	case windows.ERROR_NDIS_DOT11_POWER_STATE_INVALID:
		return wifiDisabled
	case windows.ERROR_NOT_FOUND:
		return wifiNoAdapter
	default:
		return wifiUnavailable
	}
}

func osWiFiInventory(ctx context.Context, refresh bool) ([]wifi, error) {
	for _, p := range []*windows.LazyProc{wlanOpen, wlanClose, wlanEnums, wlanFree, wlanAvailable} {
		if p.Find() != nil {
			return nil, wifiUnavailable
		}
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	var version uint32
	var handle uintptr
	status, _, _ := wlanOpen.Call(2, 0, uintptr(unsafe.Pointer(&version)), uintptr(unsafe.Pointer(&handle)))
	if status != 0 {
		return nil, wlanFailure(status)
	}
	defer wlanClose.Call(handle, 0)
	var list unsafe.Pointer
	status, _, _ = wlanEnums.Call(handle, 0, uintptr(unsafe.Pointer(&list)))
	if status != 0 {
		return nil, wlanFailure(status)
	}
	if list == nil {
		return nil, wifiUnavailable
	}
	defer wlanFree.Call(uintptr(list))
	count := (*wlanListHeader)(list).Count
	if count == 0 {
		return nil, wifiNoAdapter
	}
	if count > maxWLANInterfaces {
		return nil, wifiUnavailable
	}
	ifaces := unsafe.Slice((*wlanInterface)(unsafe.Add(list, 8)), int(count))
	if refresh {
		if err := refreshNativeWLAN(ctx, handle, ifaces); err != nil {
			return nil, err
		}
	}
	byNetwork := map[[2]string]int{}
	result := []wifi{}
	seenStatus, disabled, denied := 0, 0, false
	bssAvailable := wlanBSS.Find() == nil
	for i := range ifaces {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		iface := ifaces[i]
		var listPtr unsafe.Pointer
		status, _, _ := wlanAvailable.Call(handle, uintptr(unsafe.Pointer(&iface.ID)), 0, 0, uintptr(unsafe.Pointer(&listPtr)))
		if status != 0 {
			if wlanFailure(status) == wifiPermission {
				denied = true
			}
			if wlanFailure(status) == wifiDisabled {
				disabled++
			}
			continue
		}
		if listPtr == nil {
			continue
		}
		count := (*wlanListHeader)(listPtr).Count
		if count <= maxWLANEntries {
			seenStatus++
			available := unsafe.Slice((*wlanNetwork)(unsafe.Add(listPtr, 8)), int(count))
			var radios []wlanRadio
			if count > 0 && bssAvailable {
				radios = nativeWLANRadios(handle, &iface.ID)
			}
			for _, w := range buildWindowsInventory(available, radios) {
				key := [2]string{w.SSID, w.Security}
				if old, ok := byNetwork[key]; ok {
					existing := result[old]
					if w.Signal > existing.Signal {
						result[old] = w
					}
					result[old].Active = w.Active || existing.Active
					// Two adapters may see some of the same access points. Never sum counts.
					if w.APs > existing.APs {
						result[old].APs = w.APs
					} else {
						result[old].APs = existing.APs
					}
				} else if len(result) < 120 {
					byNetwork[key] = len(result)
					result = append(result, w)
				}
			}
		}
		wlanFree.Call(uintptr(listPtr))
	}
	if len(result) == 0 {
		if denied {
			return nil, wifiPermission
		}
		if disabled == len(ifaces) {
			return nil, wifiDisabled
		}
		if seenStatus > 0 {
			return nil, wifiNone
		}
		return nil, wifiUnavailable
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Active != result[j].Active {
			return result[i].Active
		}
		return result[i].Signal > result[j].Signal
	})
	return result, nil
}

func refreshNativeWLAN(ctx context.Context, handle uintptr, ifaces []wlanInterface) error {
	if wlanScan.Find() != nil || wlanRegister.Find() != nil {
		return wifiUnavailable
	}
	notifications := make(chan wlanNotice, maxWLANInterfaces*2)
	key := uintptr(wlanScanSequence.Add(1))
	wlanScanWaiters.Store(key, notifications)
	defer wlanScanWaiters.Delete(key)
	status, _, _ := wlanRegister.Call(handle, wlanACM, 1, wlanScanCallback, key, 0, 0)
	if status != 0 {
		return wlanFailure(status)
	}
	defer wlanRegister.Call(handle, 0, 0, 0, 0, 0, 0)
	pending := map[windows.GUID]bool{}
	denied, disabled := false, 0
	for i := range ifaces {
		if e := ctx.Err(); e != nil {
			return e
		}
		// Standard OS-wide available-network refresh, never targeted at an SSID.
		result, _, _ := wlanScan.Call(handle, uintptr(unsafe.Pointer(&ifaces[i].ID)), 0, 0, 0)
		switch wlanFailure(result) {
		case wifiPermission:
			denied = true
		case wifiDisabled:
			disabled++
		}
		if result == 0 {
			pending[ifaces[i].ID] = true
		}
	}
	if len(pending) == 0 {
		if denied {
			return wifiPermission
		}
		if disabled == len(ifaces) {
			return wifiDisabled
		}
		return wifiUnavailable
	}
	deadline := time.NewTimer(4 * time.Second)
	defer deadline.Stop()
	completed := false
	for len(pending) > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			// Microsoft's documented alternative to notification is to read the
			// ordinary available-network list after a four-second timeout.
			return nil
		case n := <-notifications:
			if pending[n.ID] {
				delete(pending, n.ID)
				completed = completed || n.Code == wlanScanComplete
			}
		}
	}
	if !completed {
		return wifiUnavailable
	}
	return nil
}

func nativeWLANRadios(handle uintptr, id *windows.GUID) []wlanRadio {
	var ptr unsafe.Pointer
	// With a nil SSID, return the whole BSS list; DOT11_BSS_TYPE_any is 3.
	result, _, _ := wlanBSS.Call(handle, uintptr(unsafe.Pointer(id)), 0, 3, 0, 0, uintptr(unsafe.Pointer(&ptr)))
	if result != 0 || ptr == nil {
		return nil
	}
	defer wlanFree.Call(uintptr(ptr))
	header := (*wlanBSSHeader)(ptr)
	stride := uint32(unsafe.Sizeof(wlanRadio{}))
	if header.TotalSize < 8 || header.TotalSize > maxWLANListBytes || header.Count > maxWLANEntries || header.Count > (header.TotalSize-8)/stride {
		return nil
	}
	// Copy only the documented fixed-size entries. Do not follow IE offsets or
	// store any raw monitored frame data.
	return append([]wlanRadio(nil), unsafe.Slice((*wlanRadio)(unsafe.Add(ptr, 8)), int(header.Count))...)
}

func windowsSecurity(n wlanNetwork) string {
	switch n.Auth {
	case 1:
		// 802.11 open-system authentication does not rule out WEP encryption.
		if n.Secured == 0 && n.Cipher == 0 {
			return "OPEN"
		}
		if n.Cipher == 1 || n.Cipher == 5 || n.Cipher == 0x101 {
			return "WEP"
		}
	case 2:
		return "WEP"
	case 3:
		return "WPA-Enterprise"
	case 4:
		return "WPA-Personal"
	case 5:
		return "WPA"
	case 6:
		return "WPA2-Enterprise"
	case 7:
		return "WPA2-Personal"
	case 8, 11:
		return "WPA3-Enterprise"
	case 9:
		return "WPA3-Personal"
	case 10:
		return "OWE"
	}
	return ""
}

func signalFromWLAN(q uint32) int {
	if q > 100 {
		return -1
	}
	return int(q)
}

func wlanChannel(f int) int {
	switch {
	case f == 2484:
		return 14
	case f >= 2412 && f <= 2472 && (f-2407)%5 == 0:
		return (f - 2407) / 5
	case f >= 4910 && f <= 4980 && (f-4000)%5 == 0:
		return (f - 4000) / 5
	case f >= 5000 && f < 5925 && f%5 == 0:
		return parseChannelFromInt((f - 5000) / 5)
	case f == 5935:
		return 2
	case f >= 5955 && f <= 7115 && (f-5950)%5 == 0:
		return (f - 5950) / 5
	case f >= 58320 && f <= 69120 && (f-56160)%2160 == 0:
		return (f - 56160) / 2160
	}
	return 0
}

func parseChannelFromInt(n int) int {
	if n < 1 || n > 233 {
		return 0
	}
	return n
}

func buildWindowsInventory(available []wlanNetwork, radios []wlanRadio) []wifi {
	type label struct {
		ssid      string
		typ       uint32
		protected bool
	}
	type rfKey struct {
		label
		auth string
	}
	// Only associate radio metadata where an SSID, BSS type and protection
	// flag map to exactly one security classification.
	families := map[label]map[string]bool{}
	fromRadio := map[label][]wlanRadio{}
	for _, b := range radios {
		ssid := b.SSID.key()
		if ssid == "" {
			continue
		}
		l := label{ssid, b.BSSType, b.Capabilities&0x10 != 0}
		fromRadio[l] = append(fromRadio[l], b)
	}
	for _, n := range available {
		ssid := n.SSID.key()
		if ssid == "" {
			continue
		}
		l := label{ssid, n.BSSType, n.Secured != 0}
		if families[l] == nil {
			families[l] = map[string]bool{}
		}
		families[l][windowsSecurity(n)] = true
	}
	seen := map[rfKey]int{}
	out := []wifi{}
	for _, n := range available {
		raw := n.SSID.key()
		if raw == "" {
			continue
		}
		ssid := strings.ToValidUTF8(raw, "�")
		if strings.TrimSpace(ssid) == "" {
			continue
		}
		security := windowsSecurity(n)
		l := label{raw, n.BSSType, n.Secured != 0}
		w := wifi{SSID: ssid, Signal: signalFromWLAN(n.Signal), Security: security, Active: n.Flags&1 != 0}
		if n.NumberBSSIDs <= maxWLANEntries {
			w.APs = int(n.NumberBSSIDs)
		}
		if len(families[l]) == 1 {
			strongest := -1
			var best wlanRadio
			for _, b := range fromRadio[l] {
				if signalFromWLAN(b.Quality) > strongest {
					strongest = signalFromWLAN(b.Quality)
					best = b
				}
			}
			if strongest >= 0 {
				w.Signal = strongest
				if best.CenterKHz%1000 == 0 {
					frequency := int(best.CenterKHz / 1000)
					if band := frequencyBand(frequency); band != "" {
						w.Band = band
						w.FrequencyMHz = frequency
						w.Channel = wlanChannel(frequency)
					}
				}
			}
		}
		k := rfKey{l, security}
		if i, ok := seen[k]; ok {
			old := out[i]
			if w.Signal > old.Signal {
				out[i] = w
			}
			out[i].Active = old.Active || w.Active
			if old.APs > w.APs {
				out[i].APs = old.APs
			} else {
				out[i].APs = w.APs
			}
		} else if len(out) < 120 {
			seen[k] = len(out)
			out = append(out, w)
		}
	}
	return out
}
