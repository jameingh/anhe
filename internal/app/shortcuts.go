package app

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"anhe/internal/engine"
	"anhe/internal/state"
)

// keyFor returns a user-overridden keybinding from Preferences if set, otherwise fallback.
func keyFor(c *engine.Controller, action, fallback string) string {
	if m := c.Store.Prefs.GetUntracked().KeyBindings; m != nil {
		if k := m[action]; k != "" {
			return k
		}
	}
	return fallback
}

// bindShortcuts wires IINA / mpv-compatible keyboard shortcuts onto cx.
// Playback shortcuts are automatically suppressed while Preferences or Inspector modals are open
// so typing in text inputs never accidentally toggles playback or seeks.
func bindShortcuts(cx *core.Scope, c *engine.Controller) {
	modalOpen := func() bool {
		return c.PreferencesOpen.GetUntracked() || c.InspectorOpen.GetUntracked()
	}
	guard := func(fn func()) func() {
		return func() {
			if modalOpen() {
				return
			}
			fn()
		}
	}

	// Playback
	cx.OnKey(keyFor(c, "toggle_play", "space"), guard(c.TogglePlay))
	cx.OnKey("k", guard(c.TogglePlay))

	// Seeking (±5s, Shift ±30s, J/L ±10s)
	cx.OnKeyWith("left", core.KeyOptions{Repeat: true}, guard(func() { c.SeekRelative(-5 * time.Second) }))
	cx.OnKeyWith("right", core.KeyOptions{Repeat: true}, guard(func() { c.SeekRelative(5 * time.Second) }))
	cx.OnKeyWith("shift+left", core.KeyOptions{Repeat: true}, guard(func() { c.SeekRelative(-30 * time.Second) }))
	cx.OnKeyWith("shift+right", core.KeyOptions{Repeat: true}, guard(func() { c.SeekRelative(30 * time.Second) }))
	cx.OnKeyWith("j", core.KeyOptions{Repeat: true}, guard(func() { c.SeekRelative(-10 * time.Second) }))
	cx.OnKeyWith("l", core.KeyOptions{Repeat: true}, guard(func() { c.SeekRelative(10 * time.Second) }))

	// Frame stepping & chapter navigation
	cx.OnKey(".", guard(c.StepForward))
	cx.OnKey(",", guard(c.StepBackward))
	cx.OnKey("shift+n", guard(c.NextChapter))
	cx.OnKey("shift+p", guard(c.PrevChapter))

	// Volume & Mute
	cx.OnKeyWith("up", core.KeyOptions{Repeat: true}, guard(func() { c.AdjustVolume(0.05) }))
	cx.OnKeyWith("down", core.KeyOptions{Repeat: true}, guard(func() { c.AdjustVolume(-0.05) }))
	cx.OnKey("m", guard(c.ToggleMute))

	// Speed control
	cx.OnKey("]", guard(func() { c.StepRate(1) }))
	cx.OnKey("[", guard(func() { c.StepRate(-1) }))
	cx.OnKey("backspace", guard(func() { c.SetRate(1.0) }))

	// Subtitle delay
	cx.OnKey("z", guard(func() { c.AdjustSubtitleDelay(-100 * time.Millisecond) }))
	cx.OnKey("x", guard(func() { c.AdjustSubtitleDelay(100 * time.Millisecond) }))
	cx.OnKey("shift+z", guard(c.ResetSubtitleDelay))

	// Video transforms & reset
	cx.OnKey("mod+r", guard(c.RotateVideoCW))
	cx.OnKey("mod+alt+h", guard(c.ToggleFlipH))
	cx.OnKey("shift+0", guard(c.ResetVideoAdjustments))

	// Window & View modes
	cx.OnKey(keyFor(c, "fullscreen", "f"), guard(c.ToggleFullScreen))
	cx.OnKey("mod+ctrl+f", guard(c.ToggleFullScreen))
	cx.OnKey(keyFor(c, "ontop", "t"), guard(c.ToggleAlwaysOnTop))
	cx.OnKey(keyFor(c, "music_mode", "mod+m"), guard(c.ToggleMusicMode))

	// Sidebars, Quick Settings, Preferences & Inspector (IINA defaults)
	cx.OnKey(keyFor(c, "playlist", "p"), guard(func() { c.ToggleSidebar(state.SidebarPlaylist) }))
	cx.OnKey("v", guard(func() { c.OpenSettingsTab(state.TabVideo) }))
	cx.OnKey("a", guard(func() { c.OpenSettingsTab(state.TabAudio) }))
	cx.OnKey("u", guard(func() { c.OpenSettingsTab(state.TabSubtitle) }))
	cx.OnKey("mod+,", c.TogglePreferences)
	cx.OnKey("mod+i", c.ToggleInspector)

	// A-B Loop & Snapshot
	cx.OnKey("shift+l", guard(c.CycleABLoop))
	cx.OnKey("mod+s", guard(c.SaveSnapshot))

	// File Open / Close
	cx.OnKey("mod+o", c.PickAndOpenMedia)
	cx.OnKey("mod+w", guard(c.CloseMedia))

	// Playlist navigation
	cx.OnKey("shift+.", guard(c.PlayNext))
	cx.OnKey("shift+,", guard(c.PlayPrevious))

	// Escape: close Preferences -> Inspector -> Sidebar -> Fullscreen -> Maximized
	cx.OnKey("escape", func() {
		if c.PreferencesOpen.GetUntracked() {
			c.PreferencesOpen.Set(false)
			return
		}
		if c.InspectorOpen.GetUntracked() {
			c.InspectorOpen.Set(false)
			return
		}
		if c.Sidebar.GetUntracked() != state.SidebarNone {
			c.Sidebar.Set(state.SidebarNone)
			return
		}
		if desktop.FullScreen(cx) {
			desktop.SetFullScreen(cx, false)
			return
		}
		if desktop.Maximized(cx) {
			desktop.SetMaximized(cx, false)
		}
	})
}
