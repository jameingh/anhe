package app

import (
	"os"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/state"
)

// startSource returns an initial file path or URL from CLI args or ANHE_SOURCE env var.
func startSource() string {
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "-test.") {
			break
		}
		if !strings.HasPrefix(a, "-") {
			return a
		}
	}
	return os.Getenv("ANHE_SOURCE")
}

// Root builds the main window UI tree for Anhe Player.
func Root(cx *core.Scope) core.Node {
	cx.SetTheme(appTheme())

	c := engine.New(cx)
	bindShortcuts(cx, c)
	setupDesktopMenu(cx, c)

	if src := startSource(); src != "" {
		c.Open(src)
	}

	touch := !cx.Env().Desktop()

	return core.View{
		TestID: "app-root",
		Style: core.Style{
			FlexGrow:   1,
			Background: colorStageBg,
			PaddingEnv: core.EnvAll(core.EnvSafeArea),
		},
		OnFileDrop: func(uris []string) {
			c.OpenFiles(uris)
		},
		Children: []core.Node{
			// Idle Welcome Screen vs Active Player / Music Mode (wrapped with unified right-click menu)
			withAppContextMenu(cx, c, core.Show{
				When: func() bool { return !c.HasMedia() },
				Then: func(*core.Scope) core.Node { return welcomeView(cx, c) },
				Else: func(*core.Scope) core.Node {
					return core.Show{
						When: c.MusicMode.Get,
						Then: func(*core.Scope) core.Node { return musicModeView(cx, c) },
						Else: func(*core.Scope) core.Node { return videoStageView(cx, c, touch) },
					}
				},
			}),
			// Right Slide-Over Sidebar (accessible from Welcome, Video, and Music Mode)
			sidebarDrawer(cx, c),
			// IINA-style Preferences & Media Inspector modals
			preferencesModal(cx, c),
			inspectorModal(cx, c),
			osdOverlay(c),
		},
	}
}

// videoStageView renders the full-bleed video surface with transforms, filters, top header, subtitles, and OSC.
func videoStageView(cx *core.Scope, c *engine.Controller, touch bool) core.Node {
	var lastTap time.Time
	return core.View{
		TestID: "video-stage",
		Style: core.Style{
			FlexGrow:       1,
			FlexShrink:     core.Shrink(1),
			Background:     colorStageBg,
			Overflow:       core.Hidden,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			// Transformed video surface container (isolation keeps subtitles/OSC upright and crisp)
			core.View{
				StyleFunc: func() core.Style { return videoTransformStyle(c) },
				Children: []core.Node{
					player.View{
						Player:  c.Player,
						FitFunc: c.Fit.Get,
						TestID:  "video-view",
						Style:   core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Width: core.Pct(100), Height: core.Pct(100)},
					},
				},
			},

			// Transparent interaction layer over video: click toggles play, double-click toggles fullscreen
			core.View{
				TestID: "video-surface-hit",
				Style: core.Style{
					Position: core.Absolute,
					Left:     core.Pt(0),
					Right:    core.Pt(0),
					Top:      core.Pt(0),
					Bottom:   core.Pt(0),
				},
				OnPan: windowDragPanHandler(cx),
				OnPress: func(core.PressEvent) {
					if c.Sidebar.GetUntracked() != state.SidebarNone {
						c.Sidebar.Set(state.SidebarNone)
						return
					}
					if touch {
						if !c.OSCVisible.GetUntracked() {
							c.BumpOSC()
							return
						}
					}
					now := time.Now()
					if !touch && c.Store.Prefs.GetUntracked().DoubleClickFS && now.Sub(lastTap) < 320*time.Millisecond {
						lastTap = time.Time{}
						c.ToggleFullScreen()
						return
					}
					lastTap = now
					c.TogglePlay()
				},
			},

			// Subtitle layers (always upright, outside videoTransformStyle)
			bitmapSubtitles(cx, c),
			textSubtitles(c),

			// Buffering spinner & error overlay
			statusOverlay(c),

			// Floating Top Header Bar (shows with OSC)
			topOverlayBar(cx, c),

			// On-Screen Controller (Floating or Bottom)
			oscOverlay(cx, c, touch),
		},
	}
}

// windowDragPanHandler lets users drag the borderless window smoothly from any open surface
// without stealing single-clicks (play/pause) or right-clicks (custom context menu).
func windowDragPanHandler(cx *core.Scope) func(core.PanEvent) {
	var startScreen core.Point
	var startFrame desktop.WindowFrame
	var active bool
	return func(ev core.PanEvent) {
		if !desktop.IsAvailable(cx) || desktop.FullScreen(cx) || desktop.Maximized(cx) {
			active = false
			return
		}
		switch ev.Phase {
		case core.GestureBegan:
			startScreen = ev.ScreenPosition
			startFrame = desktop.Frame(cx)
			active = true
		case core.GestureChanged:
			if !active {
				return
			}
			f := startFrame
			f.X = startFrame.X + (ev.ScreenPosition.X - startScreen.X)
			f.Y = startFrame.Y + (ev.ScreenPosition.Y - startScreen.Y)
			desktop.SetWindowFrame(cx, f)
		default:
			active = false
		}
	}
}

func windowDragStrip(cx *core.Scope) core.Node {
	return core.Show{
		When: func() bool { return desktop.TitleBar(cx).Top > 0 },
		Then: func(*core.Scope) core.Node {
			return core.View{
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				StyleFunc: func() core.Style {
					tb := desktop.TitleBar(cx)
					return core.Style{
						Position: core.Absolute,
						Top:      core.Pt(0),
						Left:     core.Pt(tb.Left),
						Right:    core.Pt(tb.Right),
						Height:   core.Pt(tb.Top),
					}
				},
			}
		},
	}
}

func topOverlayBar(cx *core.Scope, c *engine.Controller) core.Node {
	return core.Show{
		When: c.OSCVisible.Get,
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:  "top-bar",
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				StyleFunc: func() core.Style {
					tb := desktop.TitleBar(cx)
					topPad := core.Points(10)
					if tb.Top > 0 {
						topPad = 4
					}
					return core.Style{
						Position:       core.Absolute,
						Top:            core.Pt(0),
						Left:           core.Pt(0),
						Right:          core.Pt(0),
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Padding: core.Edges{
							Top:    topPad,
							Bottom: 24,
							Left:   max(18, tb.Left+10),
							Right:  max(18, tb.Right+10),
						},
						Gradients: []core.Gradient{
							core.LinearGradient(
								180,
								core.RGBA(0x000000, 0.72),
								core.RGBA(0x000000, 0.28),
								core.Transparent,
							),
						},
						Gap: 12,
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        10,
							FlexShrink: core.Shrink(1),
						},
						Children: []core.Node{
							ui.IconButton{
								TestID:    "top-open-file",
								Icon:      lucide.FolderOpen,
								LabelFunc: func() string { return tr(c, "Open File", "打开文件") },
								Shortcut:  "mod+o",
								Size:      30,
								OnPress:   c.PickAndOpenMedia,
							},
							core.Text{
								TestID:      "top-title",
								ContentFunc: c.Title.Get,
								Style: core.Style{
									Color:            colorTextPrimary,
									FontSize:         14,
									FontWeight:       core.FontWeightMedium,
									FlexShrink:       core.Shrink(1),
									NumberOfLines:    1,
									TextOverflow:     core.EllipsizeTail,
									TextShadowColor:  core.RGBA(0x000000, 0.75),
									TextShadowRadius: 6,
								},
							},
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
						Children: []core.Node{
							ui.IconButton{
								TestID:    "top-snapshot",
								Icon:      lucide.Camera,
								LabelFunc: func() string { return tr(c, "Save Snapshot", "保存截图") },
								Shortcut:  "mod+s",
								Size:      30,
								OnPress:   c.SaveSnapshot,
							},
							ui.IconButton{
								TestID:    "top-subtitles",
								Icon:      lucide.Captions,
								LabelFunc: func() string { return tr(c, "Subtitle Settings", "字幕设置") },
								Shortcut:  "u",
								Size:      30,
								OnPress: func() {
									c.OpenSettingsTab(state.TabSubtitle)
								},
							},
						},
					},
				},
			}
		},
	}
}

func statusOverlay(c *engine.Controller) core.Node {
	return core.View{
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Position:       core.Absolute,
			Left:           core.Pt(0),
			Right:          core.Pt(0),
			Top:            core.Pt(0),
			Bottom:         core.Pt(0),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			core.Show{
				When: func() bool {
					s := c.Player.State()
					return s == player.Opening || s == player.Buffering
				},
				Then: func(*core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Width:           core.Pt(56),
							Height:          core.Pt(56),
							CornerRadius:    radiusTile,
							BorderCurve:     core.BorderCurveContinuous,
							Background:      colorGlassOSD,
							BackdropFilters: glassBlurLight,
							BorderColor:     colorBorderGlass,
							BorderWidth:     1,
							Shadows:         shadowOSD,
							AlignItems:      core.AlignCenter,
							JustifyContent:  core.JustifyCenter,
						},
						Children: []core.Node{
							ui.Spinner{Size: 24},
						},
					}
				},
			},
			core.Show{
				When: func() bool { return c.Player.State() == player.Failed },
				Then: func(*core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:       core.Row,
							AlignItems:      core.AlignCenter,
							Gap:             10,
							MaxWidth:        core.Pct(80),
							Padding:         core.Symmetric(12, 18),
							CornerRadius:    radiusRow,
							BorderCurve:     core.BorderCurveContinuous,
							Background:      colorDangerBg,
							BackdropFilters: glassBlurLight,
							BorderColor:     colorDangerBorder,
							BorderWidth:     1,
							Shadows:         shadowOSD,
						},
						Children: []core.Node{
							core.Icon{
								SVG:   lucide.CircleAlert(),
								Style: core.Style{FontSize: 17, Color: colorDanger},
							},
							core.Text{
								TestID: "player-error",
								ContentFunc: func() string {
									if err := c.Player.Err(); err != nil {
										return tr(c, "Playback Error: ", "播放错误：") + err.Error()
									}
									return tr(c, "Failed to open media", "无法打开媒体文件")
								},
								Style: core.Style{
									Color:      colorDangerText,
									FontSize:   13,
									FontWeight: core.FontWeightMedium,
									FlexShrink: core.Shrink(1),
								},
							},
						},
					}
				},
			},
		},
	}
}

// setupDesktopMenu installs native File / Playback / Video / Audio / Subtitles menus on macOS, Windows, and Linux.
func setupDesktopMenu(cx *core.Scope, c *engine.Controller) {
	if !desktop.IsAvailable(cx) {
		return
	}
	desktop.SetMenuBar(cx, desktop.MenuBarAutoHide)
	desktop.SetApplicationMenu(cx, []desktop.MenuItem{
		{
			Label: "File",
			Items: []desktop.MenuItem{
				{Label: "Open File…", Shortcut: "mod+o", OnSelect: c.PickAndOpenMedia},
				{Label: "Load External Subtitle…", OnSelect: c.PickAndLoadSubtitle},
				{Label: "Close Media", Shortcut: "mod+w", OnSelect: c.CloseMedia},
				{Separator: true},
				{Label: "Save Snapshot", Shortcut: "mod+s", OnSelect: c.SaveSnapshot},
				{Separator: true},
				{Label: "Preferences…", Shortcut: "mod+,", OnSelect: c.TogglePreferences},
				{Separator: true},
				{Role: desktop.MenuQuit},
			},
		},
		{
			Label: "Playback",
			Items: []desktop.MenuItem{
				{Label: "Play / Pause", Shortcut: "space", OnSelect: c.TogglePlay},
				{Label: "Step Forward", Shortcut: ".", OnSelect: c.StepForward},
				{Label: "Step Backward", Shortcut: ",", OnSelect: c.StepBackward},
				{Separator: true},
				{Label: "Next Chapter", Shortcut: "shift+n", OnSelect: c.NextChapter},
				{Label: "Previous Chapter", Shortcut: "shift+p", OnSelect: c.PrevChapter},
				{Separator: true},
				{Label: "Seek Forward 5s", Shortcut: "right", OnSelect: func() { c.SeekRelative(5 * time.Second) }},
				{Label: "Seek Backward 5s", Shortcut: "left", OnSelect: func() { c.SeekRelative(-5 * time.Second) }},
				{Separator: true},
				{Label: "Cycle A-B Loop", Shortcut: "shift+l", OnSelect: c.CycleABLoop},
				{Label: "Playlist & Chapters", Shortcut: "p", OnSelect: func() { c.ToggleSidebar(state.SidebarPlaylist) }},
			},
		},
		{
			Label: "View",
			Items: []desktop.MenuItem{
				{Label: "Music Mode", Shortcut: "mod+m", OnSelect: c.ToggleMusicMode},
				{Label: "Float on Top", Shortcut: "t", OnSelect: c.ToggleAlwaysOnTop},
				{Label: "Toggle Fullscreen", Shortcut: "f", OnSelect: c.ToggleFullScreen},
				{Separator: true},
				{Label: "Rotate 90° Clockwise", Shortcut: "mod+r", OnSelect: c.RotateVideoCW},
				{Label: "Mirror Horizontal", Shortcut: "mod+alt+h", OnSelect: c.ToggleFlipH},
				{Label: "Reset Video Adjustments", Shortcut: "shift+0", OnSelect: c.ResetVideoAdjustments},
				{Separator: true},
				{Label: "Media Inspector", Shortcut: "mod+i", OnSelect: c.ToggleInspector},
				{Separator: true},
				{Label: "Video Settings", Shortcut: "v", OnSelect: func() { c.OpenSettingsTab(state.TabVideo) }},
				{Label: "Audio Settings", Shortcut: "a", OnSelect: func() { c.OpenSettingsTab(state.TabAudio) }},
				{Label: "Subtitle Settings", Shortcut: "u", OnSelect: func() { c.OpenSettingsTab(state.TabSubtitle) }},
			},
		},
	})
}
