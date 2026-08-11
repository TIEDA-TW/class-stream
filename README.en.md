# 3D Code-Broadcaster

**Wireless screen broadcasting for kids' coding classrooms** — teachers broadcast Roblox Studio / Minecraft Education screens to 20+ student BYOD devices in real time. LAN-only, zero installation, zero terminal usage.

[中文說明](README.md)

---

## What is this

In coding classrooms, teachers need to broadcast their screen (Roblox Studio, Minecraft Education — small code text plus 3D motion) live to each student's own device (iPads, Android phones, laptops — a mix of brands and models). This project uses native browser WebRTC to do that:

- **Teacher side**: double-click the executable and start — share your screen from the browser, no app install needed.
- **Student side**: scan a QR code or type a URL, plain web playback, no app, plugin, or certificate install needed.
- **Never touches the internet**: all video stays inside the classroom LAN — the teacher's laptop is the server.

## Features

- ⚡ **Low latency**: direct WebRTC, targeting 100–150ms end-to-end
- 👥 **Multi-viewer fan-out**: a built-in SFU (Selective Forwarding Unit) forwards a single upstream feed to any number of students
- 🔒 **LAN-only, zero external calls**: empty `ICEServers`, no STUN/TURN dependency, never reaches the internet
- 📱 **Zero install across devices**: works directly on iOS Safari, Android Chrome, and desktop browsers
- 🔤 **Legible text**: `contentHint='text'` + H.264 encoding + resolution-first degradation keeps small code text readable
- 📦 **Single binary**: Go `embed` bundles all frontend assets, cross-compiled for Windows / macOS Intel / macOS Apple Silicon
- 🌐 **Bilingual UI**: one-click Chinese/English switch, no build step

## Requirements

- **Teacher**: Windows 10+ or macOS, browser must be **Chrome or Edge** (screen-capture API limitation — desktop Safari doesn't support it)
- **Students**: any modern browser with WebRTC support (iOS Safari, Android Chrome, desktop browsers all work)
- **Network**: teacher and students must be on the same LAN (same router / same subnet)

## Quick Start

### Just run it (recommended for teachers)

1. Download the executable for your OS from [Releases](../../releases) (Windows `.exe` or a macOS build)
2. Double-click it — your browser opens automatically to the teacher page
3. Click "Start Broadcast" and choose the window to share
4. Have students scan the QR code or type the shown URL to watch

On first run you may see Windows SmartScreen, macOS Gatekeeper, or a browser "not secure" warning — these are expected (unsigned executable + self-signed certificate). See the built-in **[Help page](web/help.html)** (click "Help" on the teacher page) for step-by-step screenshots per browser.

### Run from source (developers)

Requires [Go 1.21+](https://go.dev/dl/).

```bash
git clone https://github.com/TIEDA-TW/class-stream.git
cd class-stream
go run .
```

### Build binaries

```bash
# Windows
go build -ldflags "-s -w" -o dist/broadcaster-windows-amd64.exe .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o dist/broadcaster-macos-arm64 .

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o dist/broadcaster-macos-amd64 .
```

Pion (a pure-Go WebRTC implementation) has no cgo dependency, so cross-compilation needs no extra toolchain.

## Architecture

```
Teacher's Chrome/Edge (getDisplayMedia, hardware H.264 encoding)
        │ WebRTC upstream (1 track, ~2Mbps)
        ▼
Single Go executable (runs locally, not cloud)
  ├─ HTTPS static file server (go:embed bundles host.html / viewer.html)
  ├─ WebSocket signaling (offer/answer/ICE exchange)
  ├─ Pion SFU (fans one upstream track out to many downstream tracks)
  ├─ Self-signed certificate, auto-generated on first run
  └─ Auto-opens default browser → teacher page
        │ WebRTC downstream (20+ tracks, ~2Mbps each)
        ▼
20+ student browsers (iOS Safari / Android Chrome / desktop browsers)
```

## Project Layout

```
/main.go                  Entry point: HTTPS server, cert generation, browser launch, routes
/internal/certgen/        Self-signed certificate generation
/internal/sfu/sfu.go      Pion SFU hub: PeerConnection management, multi-viewer fan-out, PLI, WebSocket signaling
/web/host.html            Teacher page: QR code, start/stop broadcast, classroom label, viewer count
/web/viewer.html          Student page: fullscreen video, auto-reconnect, classroom label badge
/web/help.html            Help / troubleshooting page
/web/lang.js              Chinese/English dictionary for i18n
/SPEC.md                  Technical spec and hard constraints (source of truth)
/PROGRESS.md              Development progress log
```

## Why WebRTC, and not something else

| Decision | Rationale |
|---|---|
| WebRTC over WebSocket+JSMPEG | JSMPEG (MPEG1) can't render legible 1080p code text within bandwidth limits; software-decoding on many tablets causes overheating and dropped frames |
| Custom Go+Pion SFU over MediaMTX | Need full control over bitrate, keyframes, and `degradationPreference` to hit the text-legibility target |
| Browser `getDisplayMedia` over a native capture app | Avoids writing separate OS permission code per platform; the browser itself drives hardware encoding with no quality loss |
| H.264 over VP8/VP9 | iOS Safari has hardware decoding for H.264; VP9 + `contentHint='detail'` has a known bug that locks framerate to 5fps |
| Self-signed certificate over a public CA | `getDisplayMedia` requires a secure context; a LAN-only, offline-first design can't use a public CA, which requires internet-based domain validation |

Full technical rationale, hard constraints, and acceptance criteria live in [SPEC.md](SPEC.md).

## Privacy & Data Flow

- Video path: teacher's laptop → classroom Wi-Fi router → student devices. **Never touches any internet node.**
- Media transport is always DTLS-SRTP encrypted (mandated by the WebRTC spec, cannot be disabled)
- `ICEServers` is left empty — no connection ever attempts to reach anything outside the classroom network
- No audio is transmitted, video only

## Known Limitations

- Students see a browser "not secure" warning on first connection (due to the self-signed certificate); one tap through "Proceed anyway" and it won't reappear on that device
- If multiple classrooms share the same physical Wi-Fi AP, bandwidth stacks up — each classroom should ideally have its own AP
- The macOS builds are currently cross-compiled and verified to run, but not yet tested on real Mac hardware in depth

## License

Released under the [MIT License](LICENSE) — free to use, modify, and distribute (including commercial use), provided the original copyright notice is retained. See [NOTICE.md](NOTICE.md).

## Acknowledgments

Developed by **Taiwan Information Education Development Association**, with development assistance from [Claude Code](https://claude.com/claude-code) (Anthropic).
