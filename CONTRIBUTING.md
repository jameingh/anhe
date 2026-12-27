# Contributing to Anhe Player

Thank you for helping improve Anhe Player!

## Development Setup

- Go **1.27.5+** (or enable `GOTOOLCHAIN=auto`)
- FFmpeg 9 shared libraries (automatically managed by `nsgo dev` / `nsgo build`, or fetched on Windows via `scripts/fetch_ffmpeg_windows.go`)

## Running Tests & Checks

```bash
go vet ./...
go test -v ./...
```

On headless CI runners without FFmpeg DLLs, you can run the pure unit packages directly:

```bash
go test ./internal/media ./internal/state
```

## Guidelines

1. Keep the project **pure Go with zero cgo**.
2. Keep changes focused and well-scoped; follow existing `internal/app`, `internal/engine`, `internal/media`, and `internal/state` boundaries.
3. Follow the unified obsidian monochrome + smoked-glass design tokens in `internal/app/theme.go`.
4. Add unit or headless `nsgotest` UI tests for new behavior.
5. Keep user-facing text localized with `tr(c, en, zh)` / `c.tr(en, zh)`.
6. Do not commit build artifacts (`anhe.exe`, `dist/`) or FFmpeg shared libraries (`*.dll`, `*.dylib`, `*.so`).
