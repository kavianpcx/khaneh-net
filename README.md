# خانه‌نت · Khaneh Net

A bilingual desktop-style Wi-Fi dashboard for viewing nearby Wi-Fi and checking your **own** currently connected home router. English is the default for new profiles; Settings can switch to right-to-left Persian and preserves your choice. It reads the operating system's Wi-Fi inventory and, after explicit confirmation, checks a few common TCP services on the current private Wi-Fi gateway. The interface opens in an independent desktop window. It uses a private loopback address only, with an embedded web renderer; it does not open a tab in your everyday browser.

## پیش‌نمایش / Screenshot

![داشبورد فارسی خانه‌نت با اطلاعات نمونه](docs/survey-en.webp)

تصویر از خود برنامه با داده‌های آزمایشی گرفته شده است؛ شبکه و نتیجهٔ واقعی نیستند.

## اجرا / Getting started

- **Windows x64 (Windows 10/11):** Download the standalone `khaneh-net-windows-amd64.exe` from [Releases](https://github.com/kavianpcx/khaneh-net/releases) and run it. A ZIP containing `Khaneh-Net.exe` is also available. The app uses the Microsoft WebView2 Runtime, Windows WLAN and built-in PowerShell networking commands. If WebView2 is missing, install the Microsoft runtime first. Windows may require **Settings → Privacy & security → Location → Let desktop apps access your location** for the Wi-Fi inventory. Some localized Windows installations may not report the security field or may supply network names in a different code page.
- **Linux x86_64:** Extract the binary, then run `chmod +x khaneh-net && ./khaneh-net`. The system needs GTK3 and WebKitGTK 4.1 to show the desktop window, plus `ip` (iproute2) and `nmcli` (NetworkManager) for Wi-Fi data; `xdg-open` is optional for opening a staged update folder. No root privileges are required. Linux installations that manage Wi-Fi without NetworkManager are not supported.
- Close the app window to stop the app. For automated QA, `--no-browser` starts the same interface on an ephemeral loopback port without creating a desktop window.

۱. از تنظیمات سیستم به وای‌فای خانه وصل شو.  
۲. برنامه را اجرا کن و دروازهٔ فعال را بررسی کن. شبکه‌های دیگر فقط برای مشاهده‌اند.  
۳. در فهرست، شبکهٔ متصل را انتخاب کن، مالکیت یا اجازهٔ بررسی را تأیید کن و «شروع بررسی» را بزن. برای بررسی شبکه‌ای دیگر، اول از تنظیمات سیستم به وای‌فای خودت وصل شو.  
۴. نتیجهٔ هر سرویس به‌محض آماده‌شدن کنار فهرست ظاهر می‌شود. پیشنهادهای بازبینی را در همان پنل ببین. تنظیمات مودم به‌صورت خودکار تغییر نمی‌کنند.

## If nearby Wi-Fi is missing

The version appears at the top of the desktop window. After updating, close the previous copy and open the new executable. Press **Refresh** to request a normal operating-system Wi-Fi refresh; the app never associates with a nearby network. On Windows, the app uses the Windows WLAN inventory and distinguishes a missing/disabled Wi-Fi adapter from location permission. If permission is denied, **Open Location settings** opens Windows Settings without changing any controls. See [Microsoft’s Wi-Fi access and location policy](https://learn.microsoft.com/en-us/windows/win32/nativewifi/wi-fi-access-location-changes). Linux needs Wi-Fi managed by NetworkManager.

## Nearby Wi-Fi without connecting

Select a visible network to see its reported signal, security mode, channel, band and frequency, and a distinct access-point count where the OS supplies enough information. Choose **Analyze Wi-Fi signal** for a local summary, including how many other reported network names share the same primary channel and band. It is not a detection of traffic or a vulnerability. Windows uses ordinary WLAN inventory and may require Location access; Linux starts from the cached NetworkManager list and refreshes it only when requested. Missing or ambiguous radio data is shown as unavailable. The dashboard adds plain-language tips about weak signal and open/older security. No raw access-point identifiers are shown or saved. It does not associate with, send tests to, or check ports on an unconnected network. Nearby Wi-Fi radio details are not evidence of IP reachability or security vulnerabilities.

## Scope and interpretation

- Displays SSIDs, signal and security information reported by the OS, when available. It does not connect to, sniff, or audit neighboring networks.
- Probes only the current on-link RFC1918 IPv4 **default gateway on an active Wi-Fi interface**. Ethernet, public addresses, user-supplied hosts/ports, ambiguous routes, and unsupported or changed Wi-Fi routes are rejected. VPN or multiple active adapters may prevent a check.
- Performs one sequential TCP connect attempt each to ports 80, 443, 22, 23 and 53, binding the Wi-Fi interface's source IP. No credentials, application payloads or banner collection. Each attempt is capped at 450 ms; attempts are spaced at least 300 ms apart, with one active run and at least 15 seconds between starts. The app does not perform volume testing, DDoS, exploits, or firmware/CVE identification.
- **Open** means the TCP handshake succeeded. An explicit refusal and no conclusive response are shown separately. This doesn't determine WAN exposure, UDP reachability, service identity or whether a router is secure. Displayed timing applies only to a successful local TCP connection; it is not throughput or a load test. Firmware, Wi-Fi encryption and admin settings appear as manual checks.
- No account, telemetry, or saved SSID/report history. The only application-initiated internet requests are explicitly requested update checks/downloads from GitHub. The UI assets are embedded; the localhost server rejects non-local requests, cross-origin requests, forged hosts/tokens and stale gateway previews.

## تنظیمات و به‌روزرسانی / Settings and updates

![تنظیمات زبان و به‌روزرسانی](docs/settings-fa.webp)

- در **تنظیمات / Settings** زبان فارسی یا English را انتخاب کن. انتخاب زبان روی همین دستگاه ذخیره می‌شود.
- «بررسی به‌روزرسانی» فقط با کلیک شما نسخه‌های عمومی همین مخزن را در GitHub بررسی می‌کند. اگر نسخهٔ سازگار جدیدتری باشد، دکمهٔ دانلود ظاهر می‌شود. فایل با SHA-256 ثبت‌شده در GitHub بررسی و در پوشهٔ محلی آماده می‌شود. برنامهٔ فعلی را ببند و فایل جدید را جایگزین کن. برنامه خودش چیزی را اجرا یا جایگزین نمی‌کند.
- Open **Settings** to choose Persian or English. The preference persists across launches. **Check for updates** contacts only the official GitHub repository when clicked. **Download update** verifies the release asset's SHA-256 and stages the verified executable. Open its folder, close Khaneh Net and replace the old executable yourself. The old executable is never overwritten automatically.
- If you're using v0.1.0, download a newer version from [Releases](https://github.com/kavianpcx/khaneh-net/releases) once; v0.1.0 did not have an update checker.

## Development

Requires Go 1.24 or newer for development. Windows uses a pinned WebView2 integration; Linux uses GTK3/WebKitGTK 4.1 development libraries and cgo for its desktop build. To reproduce the release executables, check out the matching release tag and use **Go 1.27.5**, with `GOAMD64=v1`. Use CGO on for the Linux desktop build and off for Windows. The commands below use a POSIX shell and can build both targets locally. For byte comparisons use the same OS as the release build: cross-compiled Windows binaries can differ from native ones, and archive timestamps can vary. Verify the downloaded archives with the release checksum file.

```sh
go test ./...
go vet ./...
CGO_ENABLED=1 GOAMD64=v1 GOOS=linux GOARCH=amd64 go build -tags native -trimpath -buildvcs=false -o khaneh-net .
CGO_ENABLED=0 GOAMD64=v1 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-H windowsgui" -o Khaneh-Net.exe .
```

Tests use synthetic OS output, mocked home routers and one real local TCP listener. No external/router probes are run by the test suite. See the release notes for the platforms and hardware actually exercised for any build.

## Design and licenses

The layout and color accents are inspired by [LinkSunder](https://github.com/kavianpcx/linksunder). Home Net has its own icon and UI assets. The Windows icon is embedded in the EXE via the checked-in Windows x64 COFF resource; regenerate it from `artwork/khaneh-net.ico` with `rsrc -arch amd64 -ico artwork/khaneh-net.ico -o app_icon_windows_amd64.syso` ([rsrc v0.10.2](https://github.com/akavel/rsrc/releases/tag/v0.10.2)). The Persian typeface is the bundled [Vazirmatn v33.003](https://github.com/rastikerdar/vazirmatn/tree/v33.003) under the [SIL Open Font License](OFL-Vazirmatn.txt); it makes no external network request. The app code is [MIT](LICENSE).
