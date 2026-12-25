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
func bindShortcuts(cx *core.Scope, c *engine.Controller) {
	// Playback
	cx.OnKey(keyFor(c, "toggle_play", "space"), c.TogglePlay)
	cx.OnKey("k", c.TogglePlay)

	// Seeking (±5s, Shift ±30s, J/L ±10s)
	cx.OnKeyWith("left", core.KeyOptions{Repeat: true}, func() { c.SeekRelative(-5 * time.Second) })
	cx.OnKeyWith("right", core.KeyOptions{Repeat: true}, func() { c.SeekRelative(5 * time.Second) })
	cx.OnKeyWith("shift+left", core.KeyOptions{Repeat: true}, func() { c.SeekRelative(-30 * time.Second) })
	cx.OnKeyWith("shift+right", core.KeyOptions{Repeat: true}, func() { c.SeekRelative(30 * time.Second) })
	cx.OnKeyWith("j", core.KeyOptions{Repeat: true}, func() { c.SeekRelative(-10 * time.Second) })
	cx.OnKeyWith("l", core.KeyOptions{Repeat: true}, func() { c.SeekRelative(10 * time.Second) })

	// Frame stepping & chapter navigation
	cx.OnKey(".", c.StepForward)
	cx.OnKey(",", c.StepBackward)
	cx.OnKey("shift+n", c.NextChapter)
	cx.OnKey("shift+p", c.PrevChapter)

	// Volume & Mute
	cx.OnKeyWith("up", core.KeyOptions{Repeat: true}, func() { c.AdjustVolume(0.05) })
	cx.OnKeyWith("down", core.KeyOptions{Repeat: true}, func() { c.AdjustVolume(-0.05) })
	cx.OnKey("m", c.ToggleMute)

	// Speed control
	cx.OnKey("]", func() { c.StepRate(1) })
	cx.OnKey("[", func() { c.StepRate(-1) })
	cx.OnKey("backspace", func() { c.SetRate(1.0) })

	// Subtitle delay
	cx.OnKey("z", func() { c.AdjustSubtitleDelay(-100 * time.Millisecond) })
	cx.OnKey("x", func() { c.AdjustSubtitleDelay(100 * time.Millisecond) })
	cx.OnKey("shift+z", c.ResetSubtitleDelay)

	// Video transforms & reset
	cx.OnKey("mod+r", c.RotateVideoCW)
	cx.OnKey("mod+alt+h", c.ToggleFlipH)
	cx.OnKey("shift+0", c.ResetVideoAdjustments)

	// Window & View modes
	cx.OnKey(keyFor(c, "fullscreen", "f"), c.ToggleFullScreen)
	cx.OnKey("mod+ctrl+f", c.ToggleFullScreen)
	cx.OnKey(keyFor(c, "ontop", "t"), c.ToggleAlwaysOnTop)
	cx.OnKey(keyFor(c, "music_mode", "mod+m"), c.ToggleMusicMode)

	// Sidebars, Quick Settings, Preferences & Inspector (IINA defaults)
	cx.OnKey(keyFor(c, "playlist", "p"), func() { c.ToggleSidebar(state.SidebarPlaylist) })
	cx.OnKey("v", func() { c.OpenSettingsTab(state.TabVideo) })
	cx.OnKey("a", func() { c.OpenSettingsTab(state.TabAudio) })
	cx.OnKey("u", func() { c.OpenSettingsTab(state.TabSubtitle) })
	cx.OnKey("mod+,", c.TogglePreferences)
	cx.OnKey("mod+i", c.ToggleInspector)

	// A-B Loop & Snapshot
	cx.OnKey("shift+l", c.CycleABLoop)
	cx.OnKey("mod+s", c.SaveSnapshot)

	// File Open / Close
	cx.OnKey("mod+o", c.PickAndOpenMedia)
	cx.OnKey("mod+w", c.CloseMedia)

	// Playlist navigation
	cx.OnKey("shift+.", c.PlayNext)
	cx.OnKey("shift+,", c.PlayPrevious)

	// Escape: close Preferences -> Inspector -> Sidebar -> Fullscreen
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
