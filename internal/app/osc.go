package app

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/media"
	"anhe/internal/state"
)

// oscOverlay renders an airy, smoked-glass On-Screen Controller in Floating or Bottom-Docked mode.
// Seek bar sits on top for immediate timeline clarity (Apple TV+ / IINA style).
func oscOverlay(cx *core.Scope, c *engine.Controller, touch bool) core.Node {
	var btnSize core.Points
	if touch {
		btnSize = 40
	} else {
		btnSize = 30
	}

	return core.Show{
		When: c.OSCVisible.Get,
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID: "osc",
				StyleFunc: func() core.Style {
					layout := c.Store.Prefs.Get().OSCLayout
					if layout == state.OSCBottom {
						return core.Style{
							Position:        core.Absolute,
							Left:            core.Pt(0),
							Right:           core.Pt(0),
							Bottom:          core.Pt(0),
							Padding:         core.Symmetric(12, 22),
							Background:      colorGlassDocked,
							Gradients:       glassSheen,
							GlassEffect:     core.GlassRegular,
							BackdropFilters: glassBlurBar,
							Borders:         core.Edges{Top: 1},
							BorderColors:    core.EdgeColors{Top: colorBorderGlass},
							Gap:             8,
						}
					}
					return core.Style{
						Position:        core.Absolute,
						Left:            core.Pt(24),
						Right:           core.Pt(24),
						Bottom:          core.Pt(20),
						Padding:         core.Edges{Top: 12, Bottom: 10, Left: 18, Right: 18},
						Background:      colorGlassPanel,
						Gradients:       glassSheen,
						GlassEffect:     core.GlassRegular,
						BackdropFilters: glassBlurPanel,
						BorderColor:     colorBorderGlass,
						BorderWidth:     1,
						CornerRadius:    radiusFloat,
						BorderCurve:     core.BorderCurveContinuous,
						Shadows:         shadowFloating,
						Gap:             8,
					}
				},
				Children: []core.Node{
					// Top row: Elapsed Time | Seek Slider with Buffer Bar | Duration / Remaining Time
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12},
						Children: []core.Node{
							core.Text{
								TestID: "osc-time-pos",
								ContentFunc: func() string {
									return media.FormatClock(c.Player.Position())
								},
								Style: core.Style{
									Color:       colorTextPrimary,
									FontSize:    11,
									FontWeight:  core.FontWeightMedium,
									FontVariant: core.FontTabularNums,
									MinWidth:    core.Pt(44),
								},
							},
							core.View{
								Style: core.Style{FlexGrow: 1, JustifyContent: core.JustifyCenter},
								Children: []core.Node{
									// Buffered range track behind slider
									core.View{
										PointerEvents: core.PointerEventsNone,
										StyleFunc: func() core.Style {
											pct := float32(0)
											if dur := c.Player.Duration(); dur > 0 {
												pct = float32(min(c.Player.Buffered().Seconds()/dur.Seconds(), 1.0) * 100)
											}
											return core.Style{
												Position:     core.Absolute,
												Left:         core.Pt(0),
												Height:       core.Pt(3),
												Width:        core.Pct(pct),
												Background:   core.RGBA(0xffffff, 0.24),
												CornerRadius: 2,
											}
										},
									},
									// Chapter marker ticks along seek bar
									core.Each(
										func() []time.Duration {
											info := c.Player.Info()
											dur := c.Player.Duration()
											if info == nil || len(info.Chapters) == 0 || dur <= 0 {
												return nil
											}
											out := make([]time.Duration, 0, len(info.Chapters))
											for _, ch := range info.Chapters {
												if ch.Start > 0 && ch.Start < dur {
													out = append(out, ch.Start)
												}
											}
											return out
										},
										func(ts time.Duration) time.Duration { return ts },
										func(_ *core.Scope, ts func() time.Duration, _ func() int) core.Node {
											return core.View{
												PointerEvents: core.PointerEventsNone,
												StyleFunc: func() core.Style {
													dur := c.Player.Duration()
													pct := float32(0)
													if dur > 0 {
														pct = float32(min(ts().Seconds()/dur.Seconds(), 1.0) * 100)
													}
													return core.Style{
														Position:     core.Absolute,
														Left:         core.Pct(pct),
														Width:        core.Pt(2),
														Height:       core.Pt(7),
														Background:   core.RGBA(0xffffff, 0.55),
														CornerRadius: 1,
													}
												},
											}
										},
									),
									ui.Slider{
										TestID: "osc-seek",
										Label:  "Position",
										Value:  func() float64 { return c.Player.Position().Seconds() },
										MaxFunc: func() float64 {
											return max(c.Player.Duration().Seconds(), 0.001)
										},
										OnChange: func(sec float64) {
											c.SeekTo(time.Duration(sec * float64(time.Second)))
										},
										Style: core.Style{Width: core.Pct(100)},
									},
								},
							},
							// Clickable duration / remaining time toggle
							core.View{
								TestID: "osc-time-toggle",
								Style: core.Style{
									Padding:      core.Symmetric(2, 6),
									CornerRadius: 5,
									Cursor:       core.CursorPointer,
									Hover:        &core.Style{Background: colorRowHover},
									Active:       &core.Style{Background: colorRowPressed},
								},
								OnPress: func(core.PressEvent) {
									_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
										p.ShowRemaining = !p.ShowRemaining
										return p
									})
								},
								Children: []core.Node{
									core.Text{
										TestID: "osc-time-dur",
										ContentFunc: func() string {
											dur := c.Player.Duration()
											if c.Store.Prefs.Get().ShowRemaining && dur > 0 {
												rem := max(dur-c.Player.Position(), 0)
												return "-" + media.FormatClock(rem)
											}
											return media.FormatClock(dur)
										},
										Style: core.Style{
											Color:       colorTextSecondary,
											FontSize:    11,
											FontVariant: core.FontTabularNums,
											MinWidth:    core.Pt(46),
											TextAlign:   core.TextAlignRight,
										},
									},
								},
							},
						},
					},

					// Bottom row: Volume | Transport | Speed & Utility Controls
					core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
							Gap:            8,
							Wrap:           core.Wrap,
						},
						Children: []core.Node{
							// Left: Volume & Mute
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
								Children: []core.Node{
									ui.IconButton{
										TestID:    "osc-mute",
										Size:      btnSize,
										LabelFunc: func() string { return tr(c, "Mute", "静音") },
										Shortcut:  "m",
										Icon: func() *core.SVG {
											if c.Player.Muted() || c.Player.Volume() == 0 {
												return lucide.VolumeX()
											}
											return lucide.Volume2()
										},
										OnPress: c.ToggleMute,
									},
									core.View{
										Style: core.Style{Width: core.Pt(82)},
										Children: []core.Node{
											ui.Slider{
												TestID:   "osc-volume",
												Label:    "Volume",
												Max:      1,
												Value:    c.Player.Volume,
												OnChange: c.SetVolume,
											},
										},
									},
								},
							},

							// Center: Prev, Step Back, Play/Pause, Step Forward, Next
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
								Children: []core.Node{
									ui.IconButton{
										TestID:    "osc-prev",
										Size:      btnSize,
										Icon:      lucide.SkipBack,
										LabelFunc: func() string { return tr(c, "Previous", "上一个") },
										Shortcut:  "shift+,",
										OnPress:   c.PlayPrevious,
									},
									ui.IconButton{
										TestID:    "osc-step-back",
										Size:      btnSize,
										Icon:      lucide.StepBack,
										LabelFunc: func() string { return tr(c, "Previous Frame", "上一帧") },
										Shortcut:  ",",
										OnPress:   c.StepBackward,
									},
									ui.IconButton{
										TestID:   "osc-play",
										Variant:  ui.IconButtonPrimary,
										Size:     btnSize + 8,
										Shortcut: "space",
										Icon: func() *core.SVG {
											if c.IsPlaying() {
												return lucide.Pause()
											}
											return lucide.Play()
										},
										LabelFunc: func() string {
											if c.IsPlaying() {
												return tr(c, "Pause", "暂停")
											}
											return tr(c, "Play", "播放")
										},
										OnPress: c.TogglePlay,
									},
									ui.IconButton{
										TestID:    "osc-step-forward",
										Size:      btnSize,
										Icon:      lucide.StepForward,
										LabelFunc: func() string { return tr(c, "Next Frame", "下一帧") },
										Shortcut:  ".",
										OnPress:   c.StepForward,
									},
									ui.IconButton{
										TestID:    "osc-next",
										Size:      btnSize,
										Icon:      lucide.SkipForward,
										LabelFunc: func() string { return tr(c, "Next", "下一个") },
										Shortcut:  "shift+.",
										OnPress:   c.PlayNext,
									},
								},
							},

							// Right: Speed text button, Music Mode, Settings, Playlist, Always-on-Top, Fullscreen
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2},
								Children: []core.Node{
									ui.Button{
										TestID:  "osc-speed",
										Variant: ui.ButtonGhost,
										Size:    ui.SizeSmall,
										TextFunc: func() string {
											return fmt.Sprintf("%g×", c.Player.Rate())
										},
										Style: core.Style{
											FontVariant: core.FontTabularNums,
											MinWidth:    core.Pt(38),
										},
										OnPress: func() { c.StepRate(1) },
									},
									verticalDivider(14),
									ui.IconButton{
										TestID:    "osc-music-mode",
										Size:      btnSize,
										Icon:      lucide.Music,
										LabelFunc: func() string { return tr(c, "Music Mode", "音乐模式") },
										Shortcut:  "mod+m",
										Selected:  c.MusicMode.Get,
										OnPress:   c.ToggleMusicMode,
									},
									ui.IconButton{
										TestID:    "osc-settings",
										Size:      btnSize,
										Icon:      lucide.SlidersHorizontal,
										LabelFunc: func() string { return tr(c, "Quick Settings", "快捷设置") },
										Selected: func() bool {
											return c.Sidebar.Get() == state.SidebarSettings
										},
										OnPress: func() { c.ToggleSidebar(state.SidebarSettings) },
									},
									ui.IconButton{
										TestID:    "osc-playlist",
										Size:      btnSize,
										Icon:      lucide.ListVideo,
										LabelFunc: func() string { return tr(c, "Playlist & Chapters", "播放列表与章节") },
										Shortcut:  "p",
										Selected: func() bool {
											return c.Sidebar.Get() == state.SidebarPlaylist
										},
										OnPress: func() { c.ToggleSidebar(state.SidebarPlaylist) },
									},
									ui.IconButton{
										TestID:    "osc-ontop",
										Size:      btnSize,
										Icon:      lucide.Pin,
										LabelFunc: func() string { return tr(c, "Float on Top", "窗口置顶") },
										Shortcut:  "t",
										Selected:  c.AlwaysOnTop.Get,
										OnPress:   c.ToggleAlwaysOnTop,
									},
									ui.IconButton{
										TestID:    "osc-fullscreen",
										Size:      btnSize,
										LabelFunc: func() string { return tr(c, "Fullscreen", "全屏") },
										Shortcut:  "f",
										Icon: func() *core.SVG {
											if desktop.FullScreen(cx) {
												return lucide.Minimize2()
											}
											return lucide.Maximize2()
										},
										OnPress: c.ToggleFullScreen,
									},
								},
							},
						},
					},
				},
			}
		},
	}
}
