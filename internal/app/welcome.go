package app

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/media"
	"anhe/internal/state"
)

// welcomeView renders a calm, editorial, split-layout media player welcome canvas.
func welcomeView(cx *core.Scope, c *engine.Controller) core.Node {
	openURL := func(raw string) {
		if s := strings.TrimSpace(raw); s != "" {
			c.Open(s)
		}
	}

	return core.View{
		TestID: "welcome-screen",
		OnPan:  windowDragPanHandler(cx),
		Style: core.Style{
			FlexGrow:       1,
			Background:     colorBackdropBg,
			Gradients:      []core.Gradient{core.LinearGradient(165, core.RGB(0x131318), colorBackdropBg, core.RGB(0x060608))},
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.Symmetric(40, 48),
		},
		Children: []core.Node{
			windowDragStrip(cx),
			core.View{
				Style: core.Style{
					Width:      core.Pt(920),
					MaxWidth:   core.Pct(100),
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        56,
					Wrap:       core.Wrap,
				},
				Children: []core.Node{
					// Left column: Brand + Open File + Stream URL + Shortcuts
					core.View{
						Style: core.Style{
							Width:      core.Pt(360),
							MaxWidth:   core.Pct(100),
							FlexShrink: core.Shrink(1),
							Gap:        26,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{Gap: 14},
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Width:          core.Pt(52),
											Height:         core.Pt(52),
											CornerRadius:   radiusTile,
											BorderCurve:    core.BorderCurveContinuous,
											Gradients:      []core.Gradient{core.LinearGradient(155, core.RGB(0x232329), core.RGB(0x111114))},
											BorderColor:    core.RGBA(0xffffff, 0.16),
											BorderWidth:    1,
											Shadows:        shadowCard,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
										},
										Children: []core.Node{
											core.Icon{
												SVG:   lucide.Play(),
												Style: core.Style{FontSize: 22, Color: colorTextPrimary},
											},
										},
									},
									core.View{
										Style: core.Style{Gap: 6},
										Children: []core.Node{
											core.Text{
												Content: "Anhe",
												Style: core.Style{
													Color:         colorTextPrimary,
													FontSize:      34,
													FontWeight:    core.FontWeightBold,
													LetterSpacing: -0.9,
												},
											},
											core.Text{
												ContentFunc: func() string {
													return tr(c,
														"A quiet, hardware-accelerated media player.",
														"安静、纯粹的硬件加速跨平台播放器。",
													)
												},
												Style: core.Style{
													Color:              colorTextSecondary,
													FontSize:           14,
													LineHeightMultiple: 1.4,
												},
											},
										},
									},
								},
							},

							// Primary actions
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
								Children: []core.Node{
									ui.Button{
										TestID:   "welcome-open-file",
										TextFunc: func() string { return tr(c, "Open File…", "打开文件…") },
										Icon:     lucide.FolderOpen,
										Variant:  ui.ButtonPrimary,
										Size:     ui.SizeLarge,
										OnPress:  c.PickAndOpenMedia,
									},
									ui.Button{
										TestID:   "welcome-open-url",
										TextFunc: func() string { return tr(c, "Play URL", "播放链接") },
										Variant:  ui.ButtonSecondary,
										Size:     ui.SizeLarge,
										OnPress:  func() { openURL(c.URLInput.GetUntracked()) },
									},
								},
							},

							// Minimalist stream URL input
							core.View{
								Style: core.Style{Gap: 8},
								Children: []core.Node{
									ui.Input{
										TestID:      "welcome-url-input",
										Placeholder: "https://… (MP4, MKV, HLS, DASH)",
										Value:       c.URLInput.Get,
										OnChange:    c.URLInput.Set,
										OnSubmit:    openURL,
										Style:       core.Style{Width: core.Pct(100)},
									},
									core.Text{
										ContentFunc: func() string {
											return tr(c,
												"or drag & drop video, audio, and subtitle files anywhere.",
												"或直接拖入视频、音频与字幕文件到窗口任意位置。",
											)
										},
										Style: core.Style{
											Color:    colorTextMuted,
											FontSize: 12,
										},
									},
								},
							},

							// Conditional FFmpeg runtime download banner when DLLs are missing
							core.Show{
								When: c.FFmpegMissing.Get,
								Then: func(*core.Scope) core.Node {
									return core.View{
										TestID: "ffmpeg-missing-banner",
										Style: core.Style{
											Direction:      core.Row,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifySpaceBetween,
											Gap:            10,
											Padding:        core.Symmetric(10, 12),
											CornerRadius:   radiusSub,
											BorderCurve:    core.BorderCurveContinuous,
											Background:     colorDangerBg,
											BorderColor:    colorDangerBorder,
											BorderWidth:    1,
										},
										Children: []core.Node{
											core.View{
												Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
												Children: []core.Node{
													core.Text{
														ContentFunc: func() string { return tr(c, "FFmpeg runtime missing", "缺少 FFmpeg 解码组件") },
														Style:       core.Style{Color: colorDangerText, FontSize: 12, FontWeight: core.FontWeightMedium},
													},
													core.Text{
														ContentFunc: func() string {
															if s := c.FFmpegStatus.Get(); s != "" {
																return s
															}
															return tr(c, "Download verified DLLs automatically.", "点击自动下载并校验官方动态库。")
														},
														Style: core.Style{Color: colorTextMuted, FontSize: 11},
													},
												},
											},
											ui.Button{
												TestID:   "ffmpeg-download-btn",
												TextFunc: func() string { return tr(c, "Download", "自动下载") },
												Variant:  ui.ButtonSecondary,
												Size:     ui.SizeSmall,
												Busy:     c.FFmpegDownloading.Get,
												OnPress:  c.StartFFmpegDownload,
											},
										},
									}
								},
							},

							// Quiet shortcut legend
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        14,
									Wrap:       core.Wrap,
									Padding:    core.Edges{Top: 6},
								},
								Children: []core.Node{
									shortcutHint(c, "Space", "Play", "播放"),
									shortcutHint(c, "F", "Fullscreen", "全屏"),
									shortcutHint(c, "P", "Playlist", "列表"),
								},
							},
						},
					},

					// Right column: Recent Playback library OR minimalist 16:9 Cinema Canvas
					core.View{
						Style: core.Style{
							FlexGrow:   1,
							MinWidth:   core.Pt(300),
							FlexShrink: core.Shrink(1),
						},
						Children: []core.Node{
							core.Show{
								When: func() bool { return len(c.Store.History.Get()) > 0 },
								Then: func(*core.Scope) core.Node {
									return recentHistoryPanel(c)
								},
								Else: func(*core.Scope) core.Node {
									return cinemaDropCanvas(c)
								},
							},
						},
					},
				},
			},
		},
	}
}

func recentHistoryPanel(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.All(20),
			CornerRadius: radiusCard,
			BorderCurve:  core.BorderCurveContinuous,
			Background:   core.RGBA(0xffffff, 0.025),
			BorderColor:  colorBorderSubtle,
			BorderWidth:  1,
			Gap:          14,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return tr(c, "Continue watching", "继续观看") },
						Style: core.Style{
							Color:      colorTextPrimary,
							FontSize:   14,
							FontWeight: core.FontWeightSemibold,
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
						Children: []core.Node{
							core.Show{
								When: c.HasMissingHistory,
								Then: func(*core.Scope) core.Node {
									return ui.Button{
										TestID:   "welcome-clean-missing",
										TextFunc: func() string { return tr(c, "Clean Missing", "清理失效项") },
										Variant:  ui.ButtonGhost,
										Size:     ui.SizeSmall,
										OnPress:  c.PruneMissingHistory,
									}
								},
							},
							ui.Button{
								TestID:   "welcome-clear-history",
								TextFunc: func() string { return tr(c, "Clear", "清空") },
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								OnPress:  func() { _ = c.Store.History.Set([]state.HistoryEntry{}) },
							},
						},
					},
				},
			},
			hairlineDivider(),
			ui.ScrollView{
				Style:        core.Style{MaxHeight: core.Pt(300)},
				ContentStyle: core.Style{Gap: 4},
				Children: []core.Node{
					core.Each(
						c.Store.History.Get,
						func(e state.HistoryEntry) string { return e.Source },
						func(_ *core.Scope, item func() state.HistoryEntry, _ func() int) core.Node {
							row := core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
									Padding:        core.Symmetric(11, 12),
									CornerRadius:   radiusRow,
									BorderCurve:    core.BorderCurveContinuous,
									Background:     core.Transparent,
									Gap:            12,
									Cursor:         core.CursorPointer,
									Hover:          &core.Style{Background: colorRowHover},
									Active:         &core.Style{Background: colorRowPressed},
								},
								OnPress: func(core.PressEvent) {
									c.Open(item().Source)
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
											core.View{
												Style: core.Style{
													Width:          core.Pt(30),
													Height:         core.Pt(30),
													CornerRadius:   radiusSub,
													BorderCurve:    core.BorderCurveContinuous,
													Background:     core.RGBA(0xffffff, 0.05),
													AlignItems:     core.AlignCenter,
													JustifyContent: core.JustifyCenter,
												},
												Children: []core.Node{
													core.Icon{
														SVG:   lucide.Play(),
														Style: core.Style{FontSize: 12, Color: colorTextSecondary},
													},
												},
											},
											core.Text{
												ContentFunc: func() string {
													title := item().Title
													if engine.IsSourceMissing(item().Source) {
														return title + tr(c, " (Missing)", "（文件缺失）")
													}
													return title
												},
												StyleFunc: func() core.Style {
													col := colorTextPrimary
													if engine.IsSourceMissing(item().Source) {
														col = colorTextMuted
													}
													return core.Style{
														Color:         col,
														FontSize:      13,
														FontWeight:    core.FontWeightMedium,
														FlexShrink:    core.Shrink(1),
														NumberOfLines: 1,
														TextOverflow:  core.EllipsizeTail,
													}
												},
											},
										},
									},
									core.Text{
										ContentFunc: func() string {
											it := item()
											pos := time.Duration(it.Position * float64(time.Second))
											if it.Duration > 0 {
												dur := time.Duration(it.Duration * float64(time.Second))
												return media.FormatClock(pos) + " / " + media.FormatClock(dur)
											}
											return media.FormatClock(pos)
										},
										Style: core.Style{
											Color:       colorTextMuted,
											FontSize:    12,
											FontVariant: core.FontTabularNums,
										},
									},
								},
							}
							return ui.ContextMenu{
								TestID:  "history-item-menu",
								Trigger: row,
								Children: []core.Node{
									ui.MenuItem{
										TestID:   "history-ctx-play",
										TextFunc: func() string { return tr(c, "Play", "播放") },
										Icon:     lucide.Play,
										OnSelect: func() { c.Open(item().Source) },
									},
									ui.MenuItem{
										TestID:   "history-ctx-reveal",
										TextFunc: func() string { return tr(c, "Open File Location", "打开文件所在目录") },
										Icon:     lucide.FolderOpen,
										Disabled: func() bool { return media.IsURL(item().Source) },
										OnSelect: func() { c.RevealSource(item().Source) },
									},
									ui.MenuSeparator{},
									ui.MenuItem{
										TestID:   "history-ctx-remove",
										TextFunc: func() string { return tr(c, "Remove from History", "从历史记录移除") },
										Icon:     lucide.Trash,
										Variant:  ui.MenuItemDanger,
										OnSelect: func() { c.RemoveHistoryItem(item().Source) },
									},
								},
							}
						},
					),
				},
			},
		},
	}
}

func cinemaDropCanvas(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{
			AspectRatio:    16.0 / 10.0,
			Width:          core.Pct(100),
			CornerRadius:   radiusCard,
			BorderCurve:    core.BorderCurveContinuous,
			Gradients:      []core.Gradient{core.LinearGradient(150, core.RGB(0x16161b), core.RGB(0x0d0d10))},
			BorderColor:    colorBorderGlass,
			BorderWidth:    1,
			Shadows:        shadowCard,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(32),
			Gap:            18,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pt(56),
					Height:         core.Pt(56),
					CornerRadius:   radiusPill,
					Background:     core.RGBA(0xffffff, 0.045),
					BorderColor:    core.RGBA(0xffffff, 0.10),
					BorderWidth:    1,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{
					core.Icon{
						SVG:   lucide.Film(),
						Style: core.Style{FontSize: 22, Color: colorTextSecondary},
					},
				},
			},
			core.View{
				Style: core.Style{AlignItems: core.AlignCenter, Gap: 6},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return tr(c, "Drop media here", "将媒体文件拖放到此处") },
						Style: core.Style{
							Color:         colorTextPrimary,
							FontSize:      16,
							FontWeight:    core.FontWeightMedium,
							LetterSpacing: -0.2,
						},
					},
					core.Text{
						ContentFunc: func() string {
							return tr(c, "Local files, playlists, subtitles, or network streams", "支持本地音视频、播放列表、字幕或网络流")
						},
						Style: core.Style{
							Color:     colorTextMuted,
							FontSize:  12,
							TextAlign: core.TextAlignCenter,
						},
					},
				},
			},
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            6,
					Wrap:           core.Wrap,
					Padding:        core.Edges{Top: 4},
				},
				Children: []core.Node{
					formatPill("MP4"),
					formatPill("MKV"),
					formatPill("MOV"),
					formatPill("HLS"),
					formatPill("SRT"),
					formatPill("ASS"),
				},
			},
		},
	}
}

func shortcutHint(c *engine.Controller, keys, en, zh string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
		Children: []core.Node{
			shortcutChip(keys),
			core.Text{
				ContentFunc: func() string { return tr(c, en, zh) },
				Style:       core.Style{Color: colorTextMuted, FontSize: 11},
			},
		},
	}
}
