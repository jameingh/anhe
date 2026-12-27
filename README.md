# Anhe Player

[![CI](https://github.com/jameingh/anhe/actions/workflows/ci.yml/badge.svg)](https://github.com/jameingh/anhe/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/jameingh/anhe)](https://github.com/jameingh/anhe/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev/)

A modern, cross-platform native media player built with **NSGo (`github.com/nsgo-dev/nsgo`)** and **NSGo Media (`github.com/nsgo-dev/nsgo-media`)**. Inspired by [IINA](https://github.com/iina/iina), Anhe reimagines a quiet, cinema-grade player experience in pure Go with zero cgo.

## Download

Prebuilt binaries for **Windows (`amd64`)**, **macOS (`arm64`)**, and **Linux (`amd64`)** — along with `SHA256SUMS.txt` — are available on the [Releases page](https://github.com/jameingh/anhe/releases).

- **Windows**: download `anhe-windows-amd64.exe`. On first launch, if FFmpeg 9 DLLs are missing, the welcome screen offers a one-click verified downloader.

## Target Platforms

- **macOS** (`arm64` / `x64`, AppKit + VideoToolbox + CoreAudio)
- **Windows** (`x64`, Win32/Direct2D + D3D11VA + WASAPI)
- **Linux** (`x64`, GTK 4 + VAAPI + PulseAudio/PipeWire)
- **iOS** (`arm64` / Simulator, UIKit + VideoToolbox + AudioQueue)

## Features

- **Borderless Obsidian UI & Context Menus**: Smoked-glass overlays, continuous corners, integrated hidden title bar, drag-to-move from empty surfaces, and full right-click context menus across Welcome, Video, and Music Mode.
- **Bilingual Interface (English / Simplified Chinese)**: Instant reactive language switching (`Auto / English / 简体中文`) from Preferences.
- **Playback & Controls**:
  - Hardware-accelerated decoding via `nsgo-media/player` (FFmpeg 9 + purego).
  - Floating and bottom-docked On-Screen Controller (OSC) with buffer bar, chapter markers, remaining-time toggle, frame stepping, and speed control (`0.25×`–`4×` pitch-preserved).
  - A-B loop, persistent playback history with resume position, and transient glass OSD badges.
  - Double-click fullscreen toggle and layered `Escape` dismissal (modals → sidebar → fullscreen → maximized).
- **Video Adjustments & Transforms**: Real-time aspect ratio overrides (`Default`, `16:9`, `4:3`, `21:9`, `1:1`), `90°` rotation, horizontal/vertical flip, and brightness/contrast/saturation/hue sliders with one-click reset.
- **Audio & Subtitles**:
  - Multi-track audio switching, HDMI / S/PDIF passthrough, and output signal telemetry.
  - Text subtitles (`SRT`, `WebVTT`, `ASS`) and bitmap subtitles (`PGS`, `DVD`, `DVB`, `VobSub`).
  - Automatic sibling subtitle discovery, legacy encoding detection (`GB18030` / `Big5` / `Shift-JIS` / UTF-8 BOM → UTF-8), real-time `SRT`/`VTT` delay shifting, and customizable color/size/background/shadow/offset.
- **Playlist, Chapters & Music Mode**:
  - Natural-sorted sibling episode loading (`EP01`, `EP02`, `EP10`), playlist search filter, shuffle/repeat, move-to-top, and `M3U`/`M3U8` import & export.
  - Compact Music Mode with pin-on-top and collapsible inline playlist drawer.
- **Preferences & Media Inspector**:
  - Categorized Preferences dialog (`Mod+,`) including UI, Playback, Subtitles, Language, and customizable keyboard shortcuts with conflict detection.
  - Detailed Media Inspector (`Mod+I`) with General, Video, Audio, and Tracks tabs.
- **FFmpeg Runtime Helper**: Missing Windows FFmpeg 9 DLLs are detected at startup with an in-app one-click SHA-256-verified downloader.

## Architecture

| Module | Responsibility |
| :--- | :--- |
| `main.go` | App entrypoint, dark appearance, window sizing, hidden title bar |
| `internal/engine/controller.go` | Reactive `PlayerCore` wrapping `nsgo-media/player`, playlist, A-B loop, OSD, history, KeepAwake, and Now Playing |
| `internal/engine/ffmpeg_check.go` | Windows FFmpeg DLL presence check and SHA-256-verified downloader |
| `internal/state/store.go` | Persisted preferences, keybindings, and playback history |
| `internal/media/` | Format helpers, sibling media/subtitle discovery, `M3U` I/O, encoding conversion, and `SRT`/`VTT` timestamp shifting |
| `internal/app/` | NSGo views: Welcome, Video Stage, OSC, OSD, Sidebar, Music Mode, Preferences, Media Inspector, Context Menu, Subtitles, Shortcuts, Theme, and i18n |
| `scripts/` | Windows FFmpeg fetcher, release packager, Inno Setup installer script, and per-user file association script |

## Default Keyboard Shortcuts

| Action | Shortcut |
| :--- | :--- |
| Play / Pause | `Space` / `K` |
| Seek ±5s / ±30s | `←` / `→` (`Shift+←` / `Shift+→`) |
| Seek ±10s | `J` / `L` |
| Previous / Next Frame | `,` / `.` |
| Previous / Next Chapter | `Shift+P` / `Shift+N` |
| Volume ±5% / Mute | `↑` / `↓` / `M` |
| Speed Slower / Faster / Reset `1×` | `[` / `]` / `Backspace` |
| Subtitle Delay `-0.1s` / `+0.1s` / Reset | `Z` / `X` / `Shift+Z` |
| Rotate `90°` / Mirror Horizontal / Reset Video | `Mod+R` / `Mod+Alt+H` / `Shift+0` |
| A-B Loop / Save Snapshot | `Shift+L` / `Mod+S` |
| Playlist / Video / Audio / Subtitle Sidebar | `P` / `V` / `A` / `U` |
| Preferences / Media Inspector | `Mod+,` / `Mod+I` |
| Music Mode / Float on Top / Fullscreen | `Mod+M` / `T` / `F` |
| Open File / Close Media | `Mod+O` / `Mod+W` |
| Dismiss Modal / Sidebar / Fullscreen / Maximized | `Escape` |

## Development & Build

Requires Go `1.27.5+` (or `GOTOOLCHAIN=auto`) and FFmpeg 9 shared libraries.

```bash
# Run unit, headless UI, and format playback tests
go test -v ./...

# Run locally
go run . [media-file-or-url]

# Windows GUI build (no console window, stripped binary)
go build -ldflags="-H=windowsgui -s -w" -o anhe.exe .

# Cross-platform dev / packaging via NSGo CLI
go run github.com/nsgo-dev/nsgo/cmd/nsgo@latest dev
go run github.com/nsgo-dev/nsgo/cmd/nsgo@latest build
```

### FFmpeg Native Libraries

FFmpeg binaries (`*.dll`, `*.dylib`, `*.so`, `*.so.*`) and build artifacts (`anhe.exe`, `dist/`) are excluded from Git via `.gitignore`:

- Recommended: let `nsgo dev` / `nsgo build` fetch and bundle them automatically, or let the in-app prompt download them on Windows.
- Manual Windows fetch:
  ```powershell
  go run scripts/fetch_ffmpeg_windows.go <path-to-nsgo-natives.yaml> .
  ```

### Windows Release & File Associations

```powershell
# Package stripped GUI executable (add -IncludeFFmpeg to copy local DLLs)
.\scripts\build_release.ps1

# Register per-user media file associations (no admin required)
.\scripts\register_file_assoc.ps1
# Remove associations
.\scripts\register_file_assoc.ps1 -Unregister
```
