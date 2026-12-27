# Changelog

All notable changes to Anhe Player will be documented in this file.

## [0.1.0] - 2026-12-26

### Added
- Borderless obsidian monochrome UI with smoked-glass overlays, continuous corners, integrated hidden title bar, and drag-to-move from open surfaces.
- Unified right-click context menus across Welcome, Video, and Music Mode, plus per-item history and playlist menus (with Reveal in Folder).
- Instant bilingual UI and OSD support (`Auto / English / 简体中文`).
- IINA-aligned Preferences dialog (`Mod+,`) with General, UI & Controls, Playback, Subtitles, and customizable Shortcuts with duplicate-key detection.
- Detailed Media Inspector (`Mod+I`) with General, Video, Audio, and Tracks tabs.
- Real-time video aspect ratio overrides, `90°` rotation, horizontal/vertical flip, and brightness/contrast/saturation/hue adjustments with reset.
- Real-time `SRT`/`VTT` subtitle delay shifting with unique temp files and cleanup, plus automatic legacy encoding detection (`GB18030` / `Big5` / `Shift-JIS` / UTF-8 BOM → UTF-8).
- Natural-sorted sibling episode loading and `M3U`/`M3U8` playlist import/export.
- Compact Music Mode with pin-on-top and collapsible inline playlist drawer.
- Layered `Escape` dismissal (modals → sidebar → fullscreen → maximized).
- Procedural high-resolution app icon (`assets/icon.png`, `assets/icon.ico`) and Windows PerMonitorV2 DPI manifest.
- Windows FFmpeg 9 runtime presence check and atomic SHA-256-verified downloader.
- Windows release packager (`scripts/build_release.ps1`), Inno Setup script (`scripts/installer.iss`), and per-user file association script (`scripts/register_file_assoc.ps1`).
- GitHub Actions CI & Release workflows.
