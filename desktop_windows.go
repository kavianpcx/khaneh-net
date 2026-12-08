package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

type desktopWndClass struct {
	size, style                        uint32
	wndProc                            uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	smallIcon                          uintptr
}

type desktopMsg struct {
	window         uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	point          struct{ x, y int32 }
	private        uint32
}

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func runDesktop(address string) error {
	if !sameDesktopOrigin(address, address) {
		return fmt.Errorf("Khaneh Net: invalid desktop service origin")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	user := windows.NewLazySystemDLL("user32.dll")
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	ole := windows.NewLazySystemDLL("ole32.dll")
	// WebView2 requires a single-threaded COM apartment and a message pump.
	code, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0x2|0x4)
	if int32(code) < 0 {
		return fmt.Errorf("Khaneh Net: could not initialize COM: %#x", code)
	}
	defer ole.NewProc("CoUninitialize").Call()

	defWindow := user.NewProc("DefWindowProcW")
	postQuit := user.NewProc("PostQuitMessage")
	loadIcon := user.NewProc("LoadIconW")
	module, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	icon, _, _ := loadIcon.Call(module, 1)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512) // IDC_ARROW
	var hwnd uintptr
	var ready bool
	browser := edge.NewChromium()
	proc := windows.NewCallback(func(window uintptr, message uint32, wParam, lParam uintptr) uintptr {
		switch message {
		case 0x0002: // WM_DESTROY
			if ready {
				browser.ShuttingDown()
			}
			hwnd = 0
			postQuit.Call(0)
			return 0
		case 0x0005: // WM_SIZE
			if ready {
				browser.Resize()
			}
			return 0
		case 0x0003: // WM_MOVE
			if ready {
				_ = browser.NotifyParentWindowPositionChanged()
			}
		case 0x0007: // WM_SETFOCUS
			if ready {
				browser.Focus()
			}
		}
		r, _, _ := defWindow.Call(window, uintptr(message), wParam, lParam)
		return r
	})
	className := wide("KhanehNetDesktop")
	class := desktopWndClass{wndProc: proc, instance: module, icon: icon, smallIcon: icon, cursor: cursor, className: className}
	class.size = uint32(unsafe.Sizeof(class))
	if atom, _, err := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return fmt.Errorf("Khaneh Net: could not register the desktop window: %w", err)
	}
	const wsOverlappedWindow = 0x00cf0000
	const defaultPosition = 0x80000000
	var err error
	hwnd, _, err = user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(wide("Khaneh Net"))), wsOverlappedWindow, defaultPosition, defaultPosition, 1160, 780, 0, 0, module, 0)
	if hwnd == 0 {
		return fmt.Errorf("Khaneh Net: could not create the desktop window: %w", err)
	}
	defer func() {
		if hwnd != 0 {
			user.NewProc("DestroyWindow").Call(hwnd)
		}
	}()

	cache, err := os.UserCacheDir()
	if err != nil {
		return fmt.Errorf("Khaneh Net: cannot determine WebView2 profile directory: %w", err)
	}
	browser.DataPath = filepath.Join(cache, "Khaneh Net", "WebView2")
	// The loader exits on a missing runtime; give GUI users a clear native error.
	browser.SetErrorCallback(func(error) {
		user.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(wide("Khaneh Net could not start Microsoft Edge WebView2. Install or repair the Microsoft Edge WebView2 Runtime and try again."))), uintptr(unsafe.Pointer(wide("Khaneh Net"))), 0x10)
	})
	browser.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	if !browser.Embed(hwnd) || hwnd == 0 {
		return fmt.Errorf("Khaneh Net: could not initialize WebView2")
	}
	ready = true
	settings, err := browser.GetSettings()
	if err != nil {
		return fmt.Errorf("Khaneh Net: WebView2 settings unavailable: %w", err)
	}
	for _, set := range []func(bool) error{settings.PutAreHostObjectsAllowed, settings.PutIsWebMessageEnabled,
		settings.PutAreDefaultContextMenusEnabled, settings.PutAreDevToolsEnabled, settings.PutAreBrowserAcceleratorKeysEnabled,
		settings.PutAreDefaultScriptDialogsEnabled, settings.PutIsStatusBarEnabled} {
		if err := set(false); err != nil {
			return fmt.Errorf("Khaneh Net: could not restrict WebView2: %w", err)
		}
	}
	// Disable accepting external dropped links/files where the runtime supports it.
	_ = browser.AllowExternalDrag(false)
	browser.WebResourceRequestedCallback = func(r *edge.ICoreWebView2WebResourceRequest, args *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		raw, e := r.GetUri()
		if e == nil && sameDesktopOrigin(raw, address) {
			if raw == address+"/api/settings" && os.Getenv("KHANEH_DESKTOP_QA") == "1" {
				fmt.Fprintln(os.Stdout, "Khaneh Net embedded dashboard executed")
			}
			return
		}
		denied, e := browser.Environment().CreateWebResourceResponse([]byte("Blocked"), 403, "Forbidden", "Content-Type: text/plain\r\nCache-Control: no-store")
		if e == nil {
			defer denied.Release()
			if args.PutResponse(denied) == nil {
				return
			}
		}
		// Fail closed rather than continuing an unapproved network request.
		os.Exit(1)
	}
	browser.AddWebResourceRequestedFilter("*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	user.NewProc("ShowWindow").Call(hwnd, 5) // SW_SHOW
	user.NewProc("UpdateWindow").Call(hwnd)
	browser.Resize()
	if err := browser.Show(); err != nil {
		return fmt.Errorf("Khaneh Net: could not show the WebView2 controller: %w", err)
	}
	browser.Navigate(address + "/")
	browser.Focus()

	getMessage := user.NewProc("GetMessageW")
	translate := user.NewProc("TranslateMessage")
	dispatch := user.NewProc("DispatchMessageW")
	var msg desktopMsg
	for {
		pointer := uintptr(unsafe.Pointer(&msg))
		result, _, lastErr := getMessage.Call(pointer, 0, 0, 0)
		switch int32(result) {
		case 0:
			return nil
		case -1:
			return fmt.Errorf("Khaneh Net: Windows message loop failed: %w", lastErr)
		default:
			translate.Call(pointer)
			dispatch.Call(pointer)
		}
	}
}
