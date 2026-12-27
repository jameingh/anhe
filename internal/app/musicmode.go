package app

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/media"
	"anhe/internal/state"
)

// musicModeView renders a serene, album-inspired compact Music Mode player
// with a collapsible inline playlist drawer and quick pin-on-top toggle.
func musicModeView(cx *core.Scope, c *engine.Controller) core.Node {
	showList := core.NewSignal(cx, false)
	return core.View{
		TestID: "music-mode",
		OnPan:  windowDragPanHandler(cx),
		Style: core.Style{
			FlexGrow:       1,
			Background:     colorBackdropBg,
			Gradients:      []core.Gradient{core.LinearGradient(165, core.RGB(0x141419), colorBackdropBg, core.RGB(0x060608))},
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(28),
		},
		Children: []core.Node{
			windowDragStrip(cx),
			core.View{
				Style: core.Style{
					Width:        core.Pt(380),
					MaxWidth:     core.Pct(100),
					Padding:      core.All(24),
					CornerRadius: radiusCard,
					BorderCurve:  core.BorderCurveContinuous,
					Background:   colorCardBg,
					BorderColor:  colorBorderGlass,
					BorderWidth:  1,
					Shadows:      shadowCard,
					Gap:          20,
				},
				Children: []core.Node{
					// Top bar inside card: subtle mode label + Pin + Playlist + return button
					core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return tr(c, "Music Mode", "音乐模式") },
								Style: core.Style{
									Color:      colorTextMuted,
									FontSize:   12,
									FontWeight: core.FontWeightMedium,
								},
							},
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
								Children: []core.Node{
									ui.IconButton{
										TestID:    "music-ontop",
										Icon:      lucide.Pin,
										Size:      26,
										LabelFunc: func() string { return tr(c, "Float on Top", "窗口置顶") },
										Selected:  c.AlwaysOnTop.Get,
										OnPress:   c.ToggleAlwaysOnTop,
									},
									ui.IconButton{
										TestID:    "music-playlist-toggle",
										Icon:      lucide.ListMusic,
										Size:      26,
										LabelFunc: func() string { return tr(c, "Toggle Playlist", "播放列表") },
										Selected:  showList.Get,
										OnPress:   func() { showList.Set(!showList.GetUntracked()) },
									},
									ui.Button{
										TestID:   "music-exit",
										TextFunc: func() string { return tr(c, "Video", "视频") },
										Icon:     lucide.Video,
										Variant:  ui.ButtonGhost,
										Size:     ui.SizeSmall,
										OnPress:  c.ToggleMusicMode,
									},
								},
							},
						},
					},

					// Monochrome artwork stage
					core.View{
						Style: core.Style{
							AspectRatio:  16.0 / 10.0,
							Width:        core.Pct(100),
							CornerRadius: radiusTile,
							BorderCurve:  core.BorderCurveContinuous,
							Gradients: []core.Gradient{
								core.LinearGradient(145, core.RGB(0x23232a), core.RGB(0x131317), core.RGB(0x0c0c0f)),
							},
							BorderColor:    core.RGBA(0xffffff, 0.08),
							BorderWidth:    1,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Width:          core.Pt(64),
									Height:         core.Pt(64),
									CornerRadius:   radiusPill,
									Background:     core.RGBA(0xffffff, 0.05),
									BorderColor:    core.RGBA(0xffffff, 0.11),
									BorderWidth:    1,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
								},
								Children: []core.Node{
									core.Icon{
										SVG:   lucide.Music(),
										Style: core.Style{FontSize: 26, Color: colorTextPrimary},
									},
								},
							},
						},
					},

					// Track Title
					core.View{
						Style: core.Style{AlignItems: core.AlignCenter, Gap: 4},
						Children: []core.Node{
							core.Text{
								TestID:      "music-title",
								ContentFunc: c.Title.Get,
								Style: core.Style{
									Color:         colorTextPrimary,
									FontSize:      17,
									FontWeight:    core.FontWeightSemibold,
									LetterSpacing: -0.2,
									TextAlign:     core.TextAlignCenter,
									NumberOfLines: 1,
									TextOverflow:  core.EllipsizeTail,
								},
							},
						},
					},

					// Seek bar with quiet timestamps tucked underneath
					core.View{
						Style: core.Style{Gap: 4},
						Children: []core.Node{
							ui.Slider{
								TestID: "music-seek",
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
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									JustifyContent: core.JustifySpaceBetween,
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return media.FormatClock(c.Player.Position()) },
										Style: core.Style{
											Color:       colorTextMuted,
											FontSize:    11,
											FontVariant: core.FontTabularNums,
										},
									},
									core.Text{
										ContentFunc: func() string { return media.FormatClock(c.Player.Duration()) },
										Style: core.Style{
											Color:       colorTextMuted,
											FontSize:    11,
											FontVariant: core.FontTabularNums,
										},
									},
								},
							},
						},
					},

					// Transport controls
					core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
						},
						Children: []core.Node{
							ui.IconButton{
								Icon:     lucide.Shuffle,
								Label:    "Shuffle",
								Size:     32,
								Selected: c.Shuffle.Get,
								OnPress:  c.ToggleShuffle,
							},
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 14},
								Children: []core.Node{
									ui.IconButton{
										Icon:    lucide.SkipBack,
										Label:   "Previous",
										Size:    34,
										OnPress: c.PlayPrevious,
									},
									ui.IconButton{
										TestID:   "music-play",
										Variant:  ui.IconButtonPrimary,
										Size:     48,
										Shortcut: "space",
										Icon: func() *core.SVG {
											if c.IsPlaying() {
												return lucide.Pause()
											}
											return lucide.Play()
										},
										Label:   "Play or Pause",
										OnPress: c.TogglePlay,
									},
									ui.IconButton{
										Icon:    lucide.SkipForward,
										Label:   "Next",
										Size:    34,
										OnPress: c.PlayNext,
									},
								},
							},
							ui.IconButton{
								Icon: func() *core.SVG {
									if c.RepeatMode.Get() == state.RepeatOne {
										return lucide.Repeat1()
									}
									return lucide.Repeat()
								},
								Label:    "Repeat",
								Size:     32,
								Selected: func() bool { return c.RepeatMode.Get() != state.RepeatOff },
								OnPress:  c.CycleRepeatMode,
							},
						},
					},

					// Minimalist borderless volume row
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        8,
							Padding:    core.Edges{Top: 2},
						},
						Children: []core.Node{
							ui.IconButton{
								Icon: func() *core.SVG {
									if c.Player.Muted() || c.Player.Volume() == 0 {
										return lucide.VolumeX()
									}
									return lucide.Volume2()
								},
								Size:     28,
								Label:    "Mute",
								Shortcut: "m",
								OnPress:  c.ToggleMute,
							},
							ui.Slider{
								Label:    "Volume",
								Max:      1,
								Value:    c.Player.Volume,
								OnChange: c.SetVolume,
								Style:    core.Style{FlexGrow: 1},
							},
						},
					},

					// Collapsible inline playlist drawer
					core.Show{
						When: showList.Get,
						Then: func(*core.Scope) core.Node {
							return core.View{
								TestID: "music-playlist",
								Style:  core.Style{Gap: 8},
								Children: []core.Node{
									hairlineDivider(),
									ui.ScrollView{
										Style:        core.Style{MaxHeight: core.Pt(160)},
										ContentStyle: core.Style{Gap: 2},
										Children: []core.Node{
											core.Show{
												When: func() bool { return len(c.Playlist.Get()) == 0 },
												Then: func(*core.Scope) core.Node {
													return emptyPanelStateFunc(lucide.ListMusic, func() string { return tr(c, "No tracks in queue", "播放列表为空") })
												},
												Else: func(*core.Scope) core.Node {
													return core.Each(
														c.Playlist.Get,
														func(it state.PlaylistItem) string { return it.Source },
														func(_ *core.Scope, item func() state.PlaylistItem, idx func() int) core.Node {
															return core.View{
																StyleFunc: func() core.Style {
																	bg := core.Transparent
																	if idx() == c.CurrentIndex.Get() {
																		bg = colorRowActive
																	}
																	return core.Style{
																		Direction:    core.Row,
																		AlignItems:   core.AlignCenter,
																		Padding:      core.Symmetric(7, 10),
																		CornerRadius: radiusSub,
																		BorderCurve:  core.BorderCurveContinuous,
																		Background:   bg,
																		Gap:          8,
																		Cursor:       core.CursorPointer,
																		Hover:        &core.Style{Background: colorRowHover},
																	}
																},
																OnPress: func(core.PressEvent) { c.PlayIndex(idx()) },
																Children: []core.Node{
																	core.Text{
																		ContentFunc: func() string { return item().Title },
																		Style: core.Style{
																			Color:         colorTextPrimary,
																			FontSize:      12,
																			FlexShrink:    core.Shrink(1),
																			NumberOfLines: 1,
																			TextOverflow:  core.EllipsizeTail,
																		},
																	},
																},
															}
														},
													)
												},
											},
										},
									},
								},
							}
						},
					},
				},
			},
		},
	}
}
