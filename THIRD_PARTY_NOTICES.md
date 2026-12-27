# Third-Party Notices

Anhe Player builds upon or dynamically loads the following open-source projects:

- **NSGo** (`github.com/nsgo-dev/nsgo`) — Cross-platform native Go UI framework.
- **NSGo Media** (`github.com/nsgo-dev/nsgo-media`) — Pure-Go FFmpeg media playback engine via `purego`.
- **FFmpeg 9** (dynamically loaded at runtime, **not** bundled in this Git repository) — Licensed under **LGPL v2.1** (or later). Prebuilt binaries downloaded by `nsgo` / `scripts/fetch_ffmpeg_windows.go` come from the official `nsgo-dev/nsgo-media` release `ffmpeg-9.0.2-4` and may include `libvpx`, `opus`, `lame`, `libxml2`, and `libvpl` under their respective permissive/LGPL licenses.
- **Lucide Icons** (via `github.com/nsgo-dev/nsgo/icons/lucide`) — ISC License.
- **golang.org/x/text** — BSD-3-Clause License (used for legacy subtitle encoding conversion).
- **IINA** (`https://github.com/iina/iina`) — Design and UX inspiration only; no source code is copied.

Refer to each upstream project's repository for full license texts and notices.
