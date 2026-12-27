package engine_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"anhe/internal/engine"
	"anhe/internal/state"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func withController(t *testing.T, fn func(c *engine.Controller)) {
	t.Helper()
	var ctrl *engine.Controller
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ctrl = engine.New(cx)
		return core.View{TestID: "ok"}
	})
	if ctrl == nil {
		t.Fatal("controller was not initialized")
	}
	fn(ctrl)
}

func TestVideoAdjustmentsAndReset(t *testing.T) {
	withController(t, func(c *engine.Controller) {
		c.RotateVideoCW()
		c.RotateVideoCW()
		if got := c.Rotation.GetUntracked(); got != 180 {
			t.Fatalf("Rotation = %d, want 180", got)
		}
		c.ToggleFlipH()
		c.ToggleFlipV()
		c.AspectRatio.Set(state.Aspect21x9)
		c.Brightness.Set(1.25)
		c.Contrast.Set(1.15)
		c.Saturation.Set(0.8)
		c.Hue.Set(45)

		c.ResetVideoAdjustments()
		if c.Rotation.GetUntracked() != 0 || c.FlipH.GetUntracked() || c.FlipV.GetUntracked() {
			t.Fatalf("expected geometry transform reset")
		}
		if c.AspectRatio.GetUntracked() != state.AspectDefault || c.Brightness.GetUntracked() != 1.0 || c.Contrast.GetUntracked() != 1.0 || c.Saturation.GetUntracked() != 1.0 || c.Hue.GetUntracked() != 0.0 {
			t.Fatalf("expected color and aspect reset")
		}
	})
}

func TestPlaylistMoveToTopAndSubtitleDelay(t *testing.T) {
	withController(t, func(c *engine.Controller) {
		c.Playlist.Set([]state.PlaylistItem{
			{Source: "a.mp4", Title: "A"},
			{Source: "b.mp4", Title: "B"},
			{Source: "c.mp4", Title: "C"},
		})
		c.CurrentIndex.Set(0)
		c.MovePlaylistItemToTop(2)
		got := c.Playlist.GetUntracked()
		if got[0].Source != "c.mp4" || c.CurrentIndex.GetUntracked() != 1 {
			t.Fatalf("unexpected playlist order=%v currentIndex=%d", got, c.CurrentIndex.GetUntracked())
		}

		c.AdjustSubtitleDelay(200 * time.Millisecond)
		c.AdjustSubtitleDelay(-100 * time.Millisecond)
		if got := c.SubtitleDelay.GetUntracked(); got != 100*time.Millisecond {
			t.Fatalf("SubtitleDelay = %v, want 100ms", got)
		}
		c.ResetSubtitleDelay()
		if got := c.SubtitleDelay.GetUntracked(); got != 0 {
			t.Fatalf("SubtitleDelay after reset = %v, want 0", got)
		}
	})
}

func TestCloseMediaAndModals(t *testing.T) {
	withController(t, func(c *engine.Controller) {
		c.TogglePreferences()
		if !c.PreferencesOpen.GetUntracked() {
			t.Fatal("expected preferences to open")
		}
		c.OpenPreferencesTab("ui")
		if c.PreferencesTab.GetUntracked() != "ui" {
			t.Fatal("expected preferences tab = ui")
		}
		c.ToggleInspector()
		if !c.InspectorOpen.GetUntracked() {
			t.Fatal("expected inspector to open")
		}
		c.CloseMedia()
		if c.HasMedia() || c.InspectorOpen.GetUntracked() || c.MusicMode.GetUntracked() {
			t.Fatal("expected CloseMedia to clear active media and close inspector")
		}
	})
}

func TestPruneMissingHistory(t *testing.T) {
	withController(t, func(c *engine.Controller) {
		_ = c.Store.History.Set([]state.HistoryEntry{
			{Source: "https://example.invalid/stream.m3u8", Title: "Remote"},
			{Source: "Z:\\definitely\\missing\\video.mp4", Title: "Missing"},
		})
		if !c.HasMissingHistory() {
			t.Fatal("expected HasMissingHistory to detect nonexistent local file")
		}
		c.PruneMissingHistory()
		remaining := c.Store.History.GetUntracked()
		if len(remaining) != 1 || remaining[0].Title != "Remote" {
			t.Fatalf("unexpected remaining history: %+v", remaining)
		}
	})
}
