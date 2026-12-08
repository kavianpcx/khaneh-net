# خانه‌نت · Khaneh Net

A Persian, right-to-left desktop Wi-Fi dashboard for checking your **own** currently connected home router. It reads the operating system's Wi-Fi inventory and, after explicit confirmation, checks a few common TCP services on the current private Wi-Fi gateway. The interface opens in your browser and is served only to your own device on an ephemeral IPv4 loopback port.

## پیش‌نمایش / Screenshot

![داشبورد فارسی خانه‌نت با اطلاعات نمونه](docs/dashboard.webp)

تصویر از خود برنامه با داده‌های آزمایشی گرفته شده است؛ شبکه و نتیجهٔ واقعی نیستند.

## اجرا / Getting started

- **Windows x64 (Windows 10/11):** Run `Khaneh-Net.exe`. The app uses Windows WLAN and built-in PowerShell networking commands. Windows may require **Settings → Privacy & security → Location → Let desktop apps access your location** for the Wi-Fi inventory. Some localized Windows installations may not report the security field or may supply network names in a different code page.
- **Linux x86_64:** Extract the binary, then run `chmod +x khaneh-net && ./khaneh-net`. The system needs `ip` (iproute2) and `nmcli` (NetworkManager); `xdg-open` is optional. No root privileges are required. Linux installations that manage Wi-Fi without NetworkManager are not supported.
- If the browser does not open, copy the `http://127.0.0.1:…` link shown in the terminal. Use `--no-browser` to skip automatic browser launch. Close the program console or press Ctrl+C to stop the server. Closing only the browser tab does not stop it.

۱. از تنظیمات سیستم به وای‌فای خانه وصل شو.  
۲. برنامه را اجرا کن و دروازهٔ فعال را بررسی کن. شبکه‌های دیگر فقط برای مشاهده‌اند.  
۳. مالکیت یا اجازهٔ بررسی را تأیید کن و «شروع بررسی» را بزن.  
۴. نتیجه و پیشنهادهای بازبینی را ببین. تنظیمات مودم به‌صورت خودکار تغییر نمی‌کنند.

## Scope and interpretation

- Displays SSIDs, signal and security information reported by the OS, when available. It does not connect to, sniff, or audit neighboring networks.
- Probes only the current on-link RFC1918 IPv4 **default gateway on an active Wi-Fi interface**. Ethernet, public addresses, user-supplied hosts/ports, ambiguous routes, and unsupported or changed Wi-Fi routes are rejected. VPN or multiple active adapters may prevent a check.
- Performs one sequential TCP connect attempt each to ports 80, 443, 22, 23 and 53, binding the Wi-Fi interface's source IP. No credentials, application payloads or banner collection. Each attempt is capped at 450 ms; attempts are spaced at least 300 ms apart, with one active run and at least 15 seconds between starts. The app does not perform volume testing, DDoS, exploits, or firmware/CVE identification.
- **Open** means the TCP handshake succeeded. An explicit refusal and no conclusive response are shown separately. This doesn't determine WAN exposure, UDP reachability, service identity or whether a router is secure. Displayed timing applies only to a successful local TCP connection; it is not throughput or a load test. Firmware, Wi-Fi encryption and admin settings appear as manual checks.
- No account, telemetry, external services, or saved SSID/report history. The UI assets are embedded; the localhost server rejects non-local requests, cross-origin requests, forged hosts/tokens and stale gateway previews.

## Development

Requires Go 1.24 or newer for development. This project has no third-party Go dependencies. To reproduce the release executables, check out the matching release tag and use **Go 1.27.5**, with CGO disabled and `GOAMD64=v1`. The commands below use a POSIX shell and can build both targets locally. Archive timestamps may differ; compare the executable bytes or verify the downloaded archives with the release checksum file.

```sh
go test ./...
go vet ./...
CGO_ENABLED=0 GOAMD64=v1 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -o khaneh-net .
CGO_ENABLED=0 GOAMD64=v1 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o Khaneh-Net.exe .
```

Tests use synthetic OS output, mocked home routers and one real local TCP listener. No external/router probes are run by the test suite. See the release notes for the platforms and hardware actually exercised for any build.

## License

[MIT](LICENSE).
