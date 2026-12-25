package app

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/state"
)

// withAppContextMenu wraps content so right-clicking any empty area opens a unified
// dark-themed context menu for opening files, adjusting settings, and controlling playback.
func withAppContextMenu(cx *core.Scope, c *engine.Controller, content core.Node) core.Node {
	hasMedia := c.HasMedia
	noMedia := func() bool { return !c.HasMedia() }

	return ui.ContextMenu{
		TestID:  "app-context-menu",
		Style:   core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
		Trigger: content,
		Children: []core.Node{
			ui.MenuItem{
				TestID:   "ctx-open-file",
				TextFunc: func() string { return tr(c, "Open File…", "打开文件…") },
				Icon:     lucide.FolderOpen,
				Shortcut: "mod+o",
				OnSelect: c.PickAndOpenMedia,
			},
			ui.MenuItem{
				TestID:   "ctx-load-sub",
				TextFunc: func() string { return tr(c, "Load External Subtitle…", "加载外挂字幕…") },
				Icon:     lucide.FileText,
				Disabled: noMedia,
				OnSelect: c.PickAndLoadSubtitle,
			},
			ui.MenuItem{
				TestID:   "ctx-close-media",
				TextFunc: func() string { return tr(c, "Close Media", "关闭当前媒体") },
				Icon:     lucide.X,
				Shortcut: "mod+w",
				Disabled: noMedia,
				OnSelect: c.CloseMedia,
			},
			ui.MenuSeparator{},
			ui.MenuItem{
				TestID: "ctx-play",
				TextFunc: func() string {
					if hasMedia() && c.IsPlaying() {
						return tr(c, "Pause", "暂停")
					}
					return tr(c, "Play", "播放")
				},
				Icon: func() *core.SVG {
					if hasMedia() && c.IsPlaying() {
						return lucide.Pause()
					}
					return lucide.Play()
				},
				Shortcut: "space",
				Disabled: noMedia,
				OnSelect: c.TogglePlay,
			},
			ui.MenuItem{
				TestID:   "ctx-rotate",
				TextFunc: func() string { return tr(c, "Rotate 90° Clockwise", "顺时针旋转 90°") },
				Icon:     lucide.RotateCw,
				Shortcut: "mod+r",
				Disabled: noMedia,
				OnSelect: c.RotateVideoCW,
			},
			ui.MenuItem{
				TestID:   "ctx-snapshot",
				TextFunc: func() string { return tr(c, "Save Snapshot", "保存截图") },
				Icon:     lucide.Camera,
				Shortcut: "mod+s",
				Disabled: noMedia,
				OnSelect: c.SaveSnapshot,
			},
			ui.MenuSeparator{},
			ui.MenuItem{
				TestID:   "ctx-playlist",
				TextFunc: func() string { return tr(c, "Playlist & Chapters", "播放列表与章节") },
				Icon:     lucide.ListVideo,
				Shortcut: "p",
				Checked:  func() bool { return c.Sidebar.Get() == state.SidebarPlaylist },
				OnSelect: func() { c.ToggleSidebar(state.SidebarPlaylist) },
			},
			ui.MenuItem{
				TestID:   "ctx-settings-video",
				TextFunc: func() string { return tr(c, "Video Settings", "视频设置") },
				Icon:     lucide.SlidersHorizontal,
				Shortcut: "v",
				Checked: func() bool {
					return c.Sidebar.Get() == state.SidebarSettings && c.SettingsTab.Get() == state.TabVideo
				},
				OnSelect: func() { c.OpenSettingsTab(state.TabVideo) },
			},
			ui.MenuItem{
				TestID:   "ctx-settings-audio",
				TextFunc: func() string { return tr(c, "Audio Settings", "音频设置") },
				Icon:     lucide.Volume2,
				Shortcut: "a",
				Checked: func() bool {
					return c.Sidebar.Get() == state.SidebarSettings && c.SettingsTab.Get() == state.TabAudio
				},
				OnSelect: func() { c.OpenSettingsTab(state.TabAudio) },
			},
			ui.MenuItem{
				TestID:   "ctx-settings-subtitle",
				TextFunc: func() string { return tr(c, "Subtitle Settings", "字幕设置") },
				Icon:     lucide.Captions,
				Shortcut: "u",
				Checked: func() bool {
					return c.Sidebar.Get() == state.SidebarSettings && c.SettingsTab.Get() == state.TabSubtitle
				},
				OnSelect: func() { c.OpenSettingsTab(state.TabSubtitle) },
			},
			ui.MenuSeparator{},
			ui.MenuItem{
				TestID:   "ctx-inspector",
				TextFunc: func() string { return tr(c, "Media Inspector", "媒体检查器") },
				Icon:     lucide.Info,
				Shortcut: "mod+i",
				Disabled: noMedia,
				Checked:  c.InspectorOpen.Get,
				OnSelect: c.ToggleInspector,
			},
			ui.MenuItem{
				TestID:   "ctx-preferences",
				TextFunc: func() string { return tr(c, "Preferences…", "偏好设置…") },
				Icon:     lucide.Settings,
				Shortcut: "mod+,",
				Checked:  c.PreferencesOpen.Get,
				OnSelect: c.TogglePreferences,
			},
			ui.MenuSeparator{},
			ui.MenuItem{
				TestID:   "ctx-music-mode",
				TextFunc: func() string { return tr(c, "Music Mode", "音乐模式") },
				Icon:     lucide.Music,
				Shortcut: "mod+m",
				Disabled: noMedia,
				Checked:  c.MusicMode.Get,
				OnSelect: c.ToggleMusicMode,
			},
			ui.MenuItem{
				TestID:   "ctx-ontop",
				TextFunc: func() string { return tr(c, "Float on Top", "窗口置顶") },
				Icon:     lucide.Pin,
				Shortcut: "t",
				Checked:  c.AlwaysOnTop.Get,
				OnSelect: c.ToggleAlwaysOnTop,
			},
			ui.MenuItem{
				TestID:   "ctx-fullscreen",
				TextFunc: func() string { return tr(c, "Fullscreen", "全屏") },
				Icon:     lucide.Maximize2,
				Shortcut: "f",
				Checked:  func() bool { return desktop.FullScreen(cx) },
				OnSelect: c.ToggleFullScreen,
			},
		},
	}
}
