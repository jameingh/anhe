package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"anhe/internal/app"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestWelcomeScreenRenders(t *testing.T) {
	appUI := nsgotest.Start(t, app.Root)
	if !appUI.Exists("id:welcome-screen") {
		t.Fatalf("expected welcome screen on startup\n%s", appUI.Dump())
	}
	if !appUI.Exists("id:welcome-open-file") {
		t.Fatalf("expected Open File button on welcome screen")
	}
	if !appUI.Exists("id:welcome-url-input") {
		t.Fatalf("expected URL input on welcome screen")
	}

	// Right-click opens context menu with Open File & Settings
	appUI.RightClick("id:app-context-menu")
	if !appUI.Exists("id:ctx-open-file") {
		t.Fatalf("expected Open File item in context menu\n%s", appUI.Dump())
	}
	if !appUI.Exists("id:ctx-settings-video") {
		t.Fatalf("expected Video Settings item in context menu\n%s", appUI.Dump())
	}
	appUI.Press("id:ctx-settings-video")
	if !appUI.Exists("id:sidebar") {
		t.Fatalf("expected Settings sidebar to open from context menu")
	}
}

func TestOpeningURLSwitchesToPlayerStageAndSidebars(t *testing.T) {
	t.Setenv("ANHE_SOURCE", "https://example.invalid/demo.mp4")
	appUI := nsgotest.Start(t, app.Root)

	if !appUI.Exists("id:video-stage") {
		t.Fatalf("expected video stage when source is provided\n%s", appUI.Dump())
	}
	if !appUI.Exists("id:osc") {
		t.Fatalf("expected OSC overlay to be visible")
	}

	// Open Quick Settings sidebar
	appUI.Press("id:osc-settings")
	if !appUI.Exists("id:sidebar") {
		t.Fatalf("expected Quick Settings sidebar to open")
	}
	if !appUI.Exists("id:settings-tabs") {
		t.Fatalf("expected Video/Audio/Subtitle tabs in Quick Settings")
	}

	// Switch to Playlist & Chapters sidebar
	appUI.Press("id:osc-playlist")
	if !appUI.Exists("id:playlist-tabs") {
		t.Fatalf("expected Playlist/Chapters tabs in Playlist sidebar")
	}

	// Switch to Music Mode and back
	appUI.Press("id:osc-music-mode")
	if !appUI.Exists("id:music-mode") {
		t.Fatalf("expected Music Mode view")
	}
	appUI.Press("id:music-exit")
	if !appUI.Exists("id:video-stage") {
		t.Fatalf("expected return to Video Stage from Music Mode")
	}
}

func TestPreferencesAndInspectorModals(t *testing.T) {
	t.Setenv("ANHE_SOURCE", "https://example.invalid/demo.mp4")
	appUI := nsgotest.Start(t, app.Root)

	// Open Preferences via right-click context menu
	appUI.RightClick("id:app-context-menu")
	if !appUI.Exists("id:ctx-preferences") {
		t.Fatalf("expected Preferences item in context menu\n%s", appUI.Dump())
	}
	appUI.Press("id:ctx-preferences")
	if !appUI.Exists("id:preferences-modal") {
		t.Fatalf("expected Preferences modal to open")
	}
	appUI.Press("id:pref-nav-ui")
	appUI.Press("id:pref-nav-playback")
	appUI.Press("id:pref-nav-subtitle")
	appUI.Press("id:pref-nav-shortcuts")
	appUI.Press("id:preferences-close")
	if appUI.Exists("id:preferences-modal") {
		t.Fatalf("expected Preferences modal to close")
	}

	// Open Media Inspector via right-click context menu
	appUI.RightClick("id:app-context-menu")
	if !appUI.Exists("id:ctx-inspector") {
		t.Fatalf("expected Media Inspector item in context menu\n%s", appUI.Dump())
	}
	appUI.Press("id:ctx-inspector")
	if !appUI.Exists("id:inspector-modal") {
		t.Fatalf("expected Inspector modal to open")
	}
	appUI.Press("id:inspector-close")
	if appUI.Exists("id:inspector-modal") {
		t.Fatalf("expected Inspector modal to close")
	}
}

func TestLanguageSwitchToChinese(t *testing.T) {
	t.Setenv("LANG", "zh_CN.UTF-8")
	appUI := nsgotest.Start(t, app.Root)
	if !appUI.Exists("id:welcome-open-file") {
		t.Fatalf("expected welcome screen in zh locale")
	}
	dump := appUI.Dump()
	if !contains(dump, "打开文件…") {
		t.Fatalf("expected Chinese label 打开文件… in dump:\n%s", dump)
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	}())
}
