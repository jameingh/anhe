package app

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/media"
	"anhe/internal/state"
)

// sidebarDrawer renders a quiet, smoked-glass slide-over panel for Playlist/Chapters or Quick Settings.
func sidebarDrawer(cx *core.Scope, c *engine.Controller) core.Node {
	return core.Show{
		When: func() bool { return c.Sidebar.Get() != state.SidebarNone },
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID: "sidebar",
				StyleFunc: func() core.Style {
					topPad := core.Points(16)
					if tb := desktop.TitleBar(cx); tb.Top > 0 {
						topPad = tb.Top + 10
					}
					return core.Style{
						Position:        core.Absolute,
						Top:             core.Pt(0),
						Right:           core.Pt(0),
						Bottom:          core.Pt(0),
						Width:           core.Pt(340),
						MaxWidth:        core.Pct(86),
						Background:      colorGlassPanel,
						BackdropFilters: glassBlurPanel,
						Borders:         core.Edges{Left: 1},
						BorderColors:    core.EdgeColors{Left: colorBorderGlass},
						Shadows:         shadowSidebar,
						Padding:         core.Edges{Top: topPad, Bottom: 16, Left: 18, Right: 18},
						Gap:             14,
					}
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
								ContentFunc: func() string {
									if c.Sidebar.Get() == state.SidebarPlaylist {
										return tr(c, "Playlist", "播放列表")
									}
									return tr(c, "Settings", "设置")
								},
								Style: core.Style{
									Color:         colorTextPrimary,
									FontSize:      15,
									FontWeight:    core.FontWeightSemibold,
									LetterSpacing: -0.2,
								},
							},
							ui.IconButton{
								TestID:    "sidebar-close",
								Icon:      lucide.X,
								LabelFunc: func() string { return tr(c, "Close Sidebar", "关闭侧边栏") },
								Shortcut:  "escape",
								OnPress:   func() { c.Sidebar.Set(state.SidebarNone) },
							},
						},
					},

					core.Show{
						When: func() bool { return c.Sidebar.Get() == state.SidebarPlaylist },
						Then: func(*core.Scope) core.Node { return playlistSidebarBody(cx, c) },
						Else: func(*core.Scope) core.Node { return settingsSidebarBody(cx, c) },
					},
				},
			}
		},
	}
}

func playlistSidebarBody(_ *core.Scope, c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{FlexGrow: 1, Gap: 12},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Borders:      core.Edges{Bottom: 1},
					BorderColors: core.EdgeColors{Bottom: colorDivider},
				},
				Children: []core.Node{
					ui.Tabs[state.PlaylistTab]{
						TestID:  "playlist-tabs",
						Variant: ui.TabsUnderline,
						Equal:   true,
						OptionsFunc: func() []ui.Option[state.PlaylistTab] {
							return []ui.Option[state.PlaylistTab]{
								{Value: state.TabPlaylist, Label: tr(c, "Playlist", "播放列表")},
								{Value: state.TabChapters, Label: tr(c, "Chapters", "章节")},
							}
						},
						Value:    c.PlaylistTab.Get,
						OnChange: c.PlaylistTab.Set,
					},
				},
			},

			core.Show{
				When: func() bool { return c.PlaylistTab.Get() == state.TabPlaylist },
				Then: func(*core.Scope) core.Node {
					return core.View{
						Style: core.Style{FlexGrow: 1, Gap: 10},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
									Gap:            6,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
										Children: []core.Node{
											ui.Button{
												TestID:   "playlist-add",
												TextFunc: func() string { return tr(c, "Add…", "添加…") },
												Icon:     lucide.Plus,
												Variant:  ui.ButtonSecondary,
												Size:     ui.SizeSmall,
												OnPress:  c.PickAndOpenMedia,
											},
											ui.IconButton{
												TestID:    "playlist-load-folder",
												Icon:      lucide.FolderSync,
												LabelFunc: func() string { return tr(c, "Load Sibling Episodes", "加载同目录剧集") },
												OnPress:   c.LoadSiblingPlaylist,
											},
											ui.IconButton{
												TestID:    "playlist-import-m3u",
												Icon:      lucide.Import,
												LabelFunc: func() string { return tr(c, "Import M3U Playlist", "导入 M3U 播放列表") },
												OnPress:   c.ImportPlaylistM3U,
											},
											ui.IconButton{
												TestID:    "playlist-export-m3u",
												Icon:      lucide.Download,
												LabelFunc: func() string { return tr(c, "Export M3U Playlist", "导出 M3U 播放列表") },
												OnPress:   c.ExportPlaylistM3U,
											},
										},
									},
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2},
										Children: []core.Node{
											ui.IconButton{
												TestID:    "playlist-shuffle",
												Icon:      lucide.Shuffle,
												LabelFunc: func() string { return tr(c, "Shuffle", "随机播放") },
												Selected:  c.Shuffle.Get,
												OnPress:   c.ToggleShuffle,
											},
											ui.IconButton{
												TestID: "playlist-repeat",
												Icon: func() *core.SVG {
													if c.RepeatMode.Get() == state.RepeatOne {
														return lucide.Repeat1()
													}
													return lucide.Repeat()
												},
												LabelFunc: func() string { return tr(c, "Repeat Mode", "循环模式") },
												Selected:  func() bool { return c.RepeatMode.Get() != state.RepeatOff },
												OnPress:   c.CycleRepeatMode,
											},
											ui.IconButton{
												TestID:    "playlist-clear",
												Icon:      lucide.Trash,
												LabelFunc: func() string { return tr(c, "Clear Playlist", "清空列表") },
												OnPress:   c.ClearPlaylist,
											},
										},
									},
								},
							},

							ui.Input{
								TestID:      "playlist-search",
								Placeholder: "Filter…",
								Value:       c.PlaylistQuery.Get,
								OnChange:    c.PlaylistQuery.Set,
								Style:       core.Style{Width: core.Pct(100)},
							},

							ui.ScrollView{
								Style:        core.Style{FlexGrow: 1},
								ContentStyle: core.Style{Gap: 3},
								Children: []core.Node{
									core.Show{
										When: func() bool { return len(c.Playlist.Get()) == 0 },
										Then: func(*core.Scope) core.Node {
											return emptyPanelStateFunc(lucide.ListVideo, func() string { return tr(c, "No items in playlist", "播放列表为空") })
										},
										Else: func(*core.Scope) core.Node {
											return core.Each(
												func() []state.PlaylistItem {
													q := c.PlaylistQuery.Get()
													all := c.Playlist.Get()
													if q == "" {
														return all
													}
													var filtered []state.PlaylistItem
													for _, it := range all {
														if media.MatchesFilter(it.Title, q) {
															filtered = append(filtered, it)
														}
													}
													return filtered
												},
												func(it state.PlaylistItem) string { return it.Source },
												func(_ *core.Scope, item func() state.PlaylistItem, idx func() int) core.Node {
													realIdx := func() int {
														src := item().Source
														for i, it := range c.Playlist.GetUntracked() {
															if it.Source == src {
																return i
															}
														}
														return idx()
													}
													row := core.View{
														StyleFunc: func() core.Style {
															active := realIdx() == c.CurrentIndex.Get()
															bg, hoverBg := core.Transparent, colorRowHover
															if active {
																bg, hoverBg = colorRowActive, colorRowActHov
															}
															return core.Style{
																Direction:      core.Row,
																AlignItems:     core.AlignCenter,
																JustifyContent: core.JustifySpaceBetween,
																Padding:        core.Symmetric(9, 10),
																CornerRadius:   radiusSub,
																BorderCurve:    core.BorderCurveContinuous,
																Background:     bg,
																Gap:            8,
																Cursor:         core.CursorPointer,
																Hover:          &core.Style{Background: hoverBg},
																Active:         &core.Style{Background: colorRowPressed},
															}
														},
														OnPress: func(core.PressEvent) { c.PlayIndex(realIdx()) },
														Children: []core.Node{
															core.View{
																Style: core.Style{
																	Direction:  core.Row,
																	AlignItems: core.AlignCenter,
																	Gap:        9,
																	FlexShrink: core.Shrink(1),
																},
																Children: []core.Node{
																	core.Show{
																		When: func() bool { return realIdx() == c.CurrentIndex.Get() },
																		Then: func(*core.Scope) core.Node {
																			return core.Icon{
																				SVG:   lucide.Play(),
																				Style: core.Style{FontSize: 11, Color: colorTextPrimary},
																			}
																		},
																		Else: func(*core.Scope) core.Node {
																			return core.Text{
																				ContentFunc: func() string { return fmt.Sprintf("%d", realIdx()+1) },
																				Style: core.Style{
																					Color:       colorTextMuted,
																					FontSize:    11,
																					FontVariant: core.FontTabularNums,
																					MinWidth:    core.Pt(14),
																					TextAlign:   core.TextAlignCenter,
																				},
																			}
																		},
																	},
																	core.Text{
																		ContentFunc: func() string { return item().Title },
																		StyleFunc: func() core.Style {
																			col := colorTextSecondary
																			weight := core.FontWeightNormal
																			if realIdx() == c.CurrentIndex.Get() {
																				col = colorTextPrimary
																				weight = core.FontWeightMedium
																			}
																			return core.Style{
																				Color:         col,
																				FontSize:      13,
																				FontWeight:    weight,
																				FlexShrink:    core.Shrink(1),
																				NumberOfLines: 1,
																				TextOverflow:  core.EllipsizeTail,
																			}
																		},
																	},
																},
															},
															ui.IconButton{
																Icon:      lucide.X,
																Size:      22,
																LabelFunc: func() string { return tr(c, "Remove", "移除") },
																OnPress:   func() { c.RemovePlaylistItem(realIdx()) },
															},
														},
													}
													return ui.ContextMenu{
														Trigger: row,
														Children: []core.Node{
															ui.MenuItem{
																TextFunc: func() string { return tr(c, "Play", "播放") },
																Icon:     lucide.Play,
																OnSelect: func() { c.PlayIndex(realIdx()) },
															},
															ui.MenuItem{
																TextFunc: func() string { return tr(c, "Move to Top", "移至顶部") },
																Icon:     lucide.ArrowUpToLine,
																OnSelect: func() { c.MovePlaylistItemToTop(realIdx()) },
															},
															ui.MenuItem{
																TextFunc: func() string { return tr(c, "Open File Location", "打开文件所在目录") },
																Icon:     lucide.FolderOpen,
																Disabled: func() bool { return media.IsURL(item().Source) },
																OnSelect: func() { c.RevealSource(item().Source) },
															},
															ui.MenuSeparator{},
															ui.MenuItem{
																TextFunc: func() string { return tr(c, "Remove", "移除") },
																Icon:     lucide.Trash,
																Variant:  ui.MenuItemDanger,
																OnSelect: func() { c.RemovePlaylistItem(realIdx()) },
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
				Else: func(*core.Scope) core.Node {
					return chaptersListBody(c)
				},
			},
		},
	}
}

func chaptersListBody(c *engine.Controller) core.Node {
	return ui.ScrollView{
		Style:        core.Style{FlexGrow: 1},
		ContentStyle: core.Style{Gap: 3},
		Children: []core.Node{
			core.Show{
				When: func() bool {
					info := c.Player.Info()
					return info == nil || len(info.Chapters) == 0
				},
				Then: func(*core.Scope) core.Node {
					return emptyPanelStateFunc(lucide.Bookmark, func() string { return tr(c, "No chapters available", "当前媒体无章节信息") })
				},
				Else: func(*core.Scope) core.Node {
					return core.Each(
						func() []player.Chapter {
							if info := c.Player.Info(); info != nil {
								return info.Chapters
							}
							return nil
						},
						func(ch player.Chapter) time.Duration { return ch.Start },
						func(_ *core.Scope, item func() player.Chapter, idx func() int) core.Node {
							return core.View{
								StyleFunc: func() core.Style {
									active := idx() == c.CurrentChapterIndex()
									bg, hoverBg := core.Transparent, colorRowHover
									if active {
										bg, hoverBg = colorRowActive, colorRowActHov
									}
									return core.Style{
										Direction:      core.Row,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifySpaceBetween,
										Padding:        core.Symmetric(9, 10),
										CornerRadius:   radiusSub,
										BorderCurve:    core.BorderCurveContinuous,
										Background:     bg,
										Gap:            8,
										Cursor:         core.CursorPointer,
										Hover:          &core.Style{Background: hoverBg},
										Active:         &core.Style{Background: colorRowPressed},
									}
								},
								OnPress: func(core.PressEvent) {
									c.SeekTo(item().Start)
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string {
											ch := item()
											if ch.Title != "" {
												return ch.Title
											}
											if isChinese(c) {
												return fmt.Sprintf("第 %d 章", idx()+1)
											}
											return fmt.Sprintf("Chapter %d", idx()+1)
										},
										StyleFunc: func() core.Style {
											col := colorTextSecondary
											weight := core.FontWeightNormal
											if idx() == c.CurrentChapterIndex() {
												col = colorTextPrimary
												weight = core.FontWeightMedium
											}
											return core.Style{
												Color:         col,
												FontSize:      13,
												FontWeight:    weight,
												FlexShrink:    core.Shrink(1),
												NumberOfLines: 1,
												TextOverflow:  core.EllipsizeTail,
											}
										},
									},
									core.Text{
										ContentFunc: func() string { return media.FormatClock(item().Start) },
										Style: core.Style{
											Color:       colorTextMuted,
											FontSize:    12,
											FontVariant: core.FontTabularNums,
										},
									},
								},
							}
						},
					)
				},
			},
		},
	}
}

func emptyPanelStateFunc(icon func() *core.SVG, message func() string) core.Node {
	return core.View{
		Style: core.Style{
			Padding:        core.Symmetric(40, 16),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            10,
		},
		Children: []core.Node{
			core.Icon{
				SVG:   icon(),
				Style: core.Style{FontSize: 20, Color: colorTextMuted},
			},
			core.Text{
				ContentFunc: message,
				Style: core.Style{
					Color:     colorTextMuted,
					FontSize:  12,
					TextAlign: core.TextAlignCenter,
				},
			},
		},
	}
}

func settingsSidebarBody(cx *core.Scope, c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{FlexGrow: 1, Gap: 16},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Borders:      core.Edges{Bottom: 1},
					BorderColors: core.EdgeColors{Bottom: colorDivider},
				},
				Children: []core.Node{
					ui.Tabs[state.SettingsTab]{
						TestID:  "settings-tabs",
						Variant: ui.TabsUnderline,
						Equal:   true,
						OptionsFunc: func() []ui.Option[state.SettingsTab] {
							return []ui.Option[state.SettingsTab]{
								{Value: state.TabVideo, Label: tr(c, "Video", "视频")},
								{Value: state.TabAudio, Label: tr(c, "Audio", "音频")},
								{Value: state.TabSubtitle, Label: tr(c, "Subtitle", "字幕")},
							}
						},
						Value:    c.SettingsTab.Get,
						OnChange: c.SettingsTab.Set,
					},
				},
			},

			ui.ScrollView{
				Style:        core.Style{FlexGrow: 1},
				ContentStyle: core.Style{Gap: 16},
				Children: []core.Node{
					core.Show{
						When: func() bool { return c.SettingsTab.Get() == state.TabVideo },
						Then: func(*core.Scope) core.Node { return videoSettingsPanel(c) },
					},
					core.Show{
						When: func() bool { return c.SettingsTab.Get() == state.TabAudio },
						Then: func(*core.Scope) core.Node { return audioSettingsPanel(cx, c) },
					},
					core.Show{
						When: func() bool { return c.SettingsTab.Get() == state.TabSubtitle },
						Then: func(*core.Scope) core.Node { return subtitleSettingsPanel(c) },
					},
				},
			},
		},
	}
}

func videoSettingsPanel(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "Picture fit", "画面填充") },
				ui.Select[player.Fit]{
					TestID: "setting-fit",
					Label:  "Fit",
					OptionsFunc: func() []ui.Option[player.Fit] {
						return []ui.Option[player.Fit]{
							{Value: player.Contain, Label: tr(c, "Contain (Aspect Fit)", "适应（保持比例）")},
							{Value: player.Cover, Label: tr(c, "Cover (Crop Fill)", "填充（裁剪边缘）")},
							{Value: player.Fill, Label: tr(c, "Fill (Stretch)", "拉伸填满")},
						}
					},
					Value:    c.Fit.Get,
					OnChange: c.Fit.Set,
					Style:    core.Style{Width: core.Pct(100)},
				},
			),

			settingRowFunc(
				func() string { return tr(c, "Aspect ratio", "宽高比") },
				ui.Select[state.AspectRatioMode]{
					TestID: "setting-aspect",
					Label:  "Aspect Ratio",
					OptionsFunc: func() []ui.Option[state.AspectRatioMode] {
						return []ui.Option[state.AspectRatioMode]{
							{Value: state.AspectDefault, Label: tr(c, "Default (Source)", "默认（原始比例）")},
							{Value: state.Aspect16x9, Label: "16:9"},
							{Value: state.Aspect4x3, Label: "4:3"},
							{Value: state.Aspect21x9, Label: tr(c, "21:9 Cinema", "21:9 电影宽屏")},
							{Value: state.Aspect1x1, Label: tr(c, "1:1 Square", "1:1 正方形")},
						}
					},
					Value:    c.AspectRatio.Get,
					OnChange: c.AspectRatio.Set,
					Style:    core.Style{Width: core.Pct(100)},
				},
			),

			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
				Children: []core.Node{
					ui.Button{
						TestID:   "setting-rotate",
						TextFunc: func() string { return tr(c, "Rotate 90°", "旋转 90°") },
						Icon:     lucide.RotateCw,
						Variant:  ui.ButtonSecondary,
						Size:     ui.SizeSmall,
						Flex:     1,
						OnPress:  c.RotateVideoCW,
					},
					ui.Button{
						TestID:   "setting-flip-h",
						TextFunc: func() string { return tr(c, "Flip H", "水平镜像") },
						Variant:  ui.ButtonSecondary,
						Size:     ui.SizeSmall,
						OnPress:  c.ToggleFlipH,
					},
					ui.Button{
						TestID:   "setting-flip-v",
						TextFunc: func() string { return tr(c, "Flip V", "垂直翻转") },
						Variant:  ui.ButtonSecondary,
						Size:     ui.SizeSmall,
						OnPress:  c.ToggleFlipV,
					},
				},
			},

			hairlineDivider(),

			settingRowWithValueFunc(
				func() string { return tr(c, "Brightness", "亮度") },
				func() string { return fmt.Sprintf("%.0f%%", c.Brightness.Get()*100) },
				ui.Slider{
					TestID:   "setting-brightness",
					Label:    "Brightness",
					Min:      0.5,
					Max:      1.5,
					Step:     0.02,
					Value:    func() float64 { return float64(c.Brightness.Get()) },
					OnChange: func(v float64) { c.Brightness.Set(float32(v)) },
					Style:    core.Style{Width: core.Pct(100)},
				},
			),
			settingRowWithValueFunc(
				func() string { return tr(c, "Contrast", "对比度") },
				func() string { return fmt.Sprintf("%.0f%%", c.Contrast.Get()*100) },
				ui.Slider{
					TestID:   "setting-contrast",
					Label:    "Contrast",
					Min:      0.5,
					Max:      1.5,
					Step:     0.02,
					Value:    func() float64 { return float64(c.Contrast.Get()) },
					OnChange: func(v float64) { c.Contrast.Set(float32(v)) },
					Style:    core.Style{Width: core.Pct(100)},
				},
			),
			settingRowWithValueFunc(
				func() string { return tr(c, "Saturation", "饱和度") },
				func() string { return fmt.Sprintf("%.0f%%", c.Saturation.Get()*100) },
				ui.Slider{
					TestID:   "setting-saturation",
					Label:    "Saturation",
					Min:      0.0,
					Max:      2.0,
					Step:     0.05,
					Value:    func() float64 { return float64(c.Saturation.Get()) },
					OnChange: func(v float64) { c.Saturation.Set(float32(v)) },
					Style:    core.Style{Width: core.Pct(100)},
				},
			),
			settingRowWithValueFunc(
				func() string { return tr(c, "Hue", "色相") },
				func() string { return fmt.Sprintf("%.0f°", c.Hue.Get()) },
				ui.Slider{
					TestID:   "setting-hue",
					Label:    "Hue",
					Min:      -180,
					Max:      180,
					Step:     5,
					Value:    func() float64 { return float64(c.Hue.Get()) },
					OnChange: func(v float64) { c.Hue.Set(float32(v)) },
					Style:    core.Style{Width: core.Pct(100)},
				},
			),
			ui.Button{
				TestID:   "setting-video-reset",
				TextFunc: func() string { return tr(c, "Reset Adjustments", "重置全部调节") },
				Variant:  ui.ButtonGhost,
				Size:     ui.SizeSmall,
				Style:    core.Style{Width: core.Pct(100)},
				OnPress:  c.ResetVideoAdjustments,
			},

			hairlineDivider(),

			settingRowFunc(
				func() string { return tr(c, "Controller layout", "控制栏布局") },
				ui.Select[state.OSCLayout]{
					TestID: "setting-osc-layout",
					Label:  "OSC Layout",
					OptionsFunc: func() []ui.Option[state.OSCLayout] {
						return []ui.Option[state.OSCLayout]{
							{Value: state.OSCFloating, Label: tr(c, "Floating", "悬浮毛玻璃")},
							{Value: state.OSCBottom, Label: tr(c, "Bottom Docked", "底部停靠")},
						}
					},
					Value: func() state.OSCLayout { return c.Store.Prefs.Get().OSCLayout },
					OnChange: func(v state.OSCLayout) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.OSCLayout = v
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),

			core.Show{
				When: func() bool {
					info := c.Player.Info()
					return info != nil && len(info.Variants()) > 0
				},
				Then: func(*core.Scope) core.Node {
					return settingRowFunc(
						func() string { return tr(c, "Stream quality", "流媒体画质") },
						ui.Select[int]{
							TestID: "setting-variant",
							Label:  "Quality",
							OptionsFunc: func() []ui.Option[int] {
								info := c.Player.Info()
								if info == nil {
									return nil
								}
								opts := []ui.Option[int]{{Value: -1, Label: tr(c, "Auto", "自动")}}
								for _, v := range info.Variants() {
									opts = append(opts, ui.Option[int]{
										Value: v.ID,
										Label: fmt.Sprintf("%dp · %d kbps", v.Height, v.Bandwidth/1000),
									})
								}
								return opts
							},
							Value: func() int {
								if c.Player.AutoVariant() {
									return -1
								}
								return c.Player.VideoTrack()
							},
							OnChange: func(id int) { _ = c.Player.SelectVariant(id) },
							Style:    core.Style{Width: core.Pct(100)},
						},
					)
				},
			},

			hairlineDivider(),

			core.View{
				Style: core.Style{Direction: core.Row, Gap: 8},
				Children: []core.Node{
					ui.Button{
						TestID:  "setting-ab-loop",
						Variant: ui.ButtonSecondary,
						Flex:    1,
						TextFunc: func() string {
							a, b := c.LoopA.Get(), c.LoopB.Get()
							if a < 0 {
								return tr(c, "A-B Loop: Off", "A-B 循环：关")
							}
							if b < 0 {
								return tr(c, "Set B (", "设 B (") + media.FormatClock(a) + ")"
							}
							return tr(c, "Clear A-B Loop", "清除 A-B 循环")
						},
						OnPress: c.CycleABLoop,
					},
					ui.Button{
						TestID:   "setting-snapshot",
						TextFunc: func() string { return tr(c, "Snapshot", "截图") },
						Icon:     lucide.Camera,
						Variant:  ui.ButtonSecondary,
						OnPress:  c.SaveSnapshot,
					},
				},
			},

			infoCardFunc(func() string { return tr(c, "Media info", "媒体信息") },
				kvRowFunc("inspector-video", func() string { return tr(c, "Resolution", "分辨率") }, func() string {
					w, h := c.Player.VideoSize()
					if w == 0 || h == 0 {
						return "—"
					}
					return fmt.Sprintf("%d × %d", w, h)
				}),
				kvRowFunc("inspector-decoder", func() string { return tr(c, "Decoder", "解码器") }, func() string {
					if hw := c.Player.HardwareDevice(); hw != "" {
						return hw
					}
					return tr(c, "Software", "软件解码")
				}),
				kvRowFunc("inspector-format", func() string { return tr(c, "Format", "格式") }, func() string {
					info := c.Player.Info()
					if info == nil {
						return tr(c, "No active media", "未打开媒体")
					}
					if info.BitRate > 0 {
						return fmt.Sprintf("%s · %d kbps", info.Format, info.BitRate/1000)
					}
					return info.Format
				}),
			),
		},
	}
}

func audioSettingsPanel(cx *core.Scope, c *engine.Controller) core.Node {
	rateOpts := make([]ui.Option[float64], 0, len(engine.PlaybackRates))
	for _, r := range engine.PlaybackRates {
		rateOpts = append(rateOpts, ui.Option[float64]{Value: r, Label: fmt.Sprintf("%g×", r)})
	}

	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "Audio track", "音轨") },
				ui.Select[int]{
					TestID:      "setting-audio-track",
					Label:       "Audio Track",
					PlaceholderFunc: func() string { return tr(c, "No Audio", "无音轨") },
					OptionsFunc: func() []ui.Option[int] { return trackOptions(c, player.Audio, tr(c, "No Sound", "静音 / 无音轨")) },
					Value:       c.Player.AudioTrack,
					OnChange:    func(id int) { _ = c.Player.SelectAudio(id) },
					Style:       core.Style{Width: core.Pct(100)},
				},
			),

			settingRowFunc(
				func() string { return tr(c, "Playback speed", "播放倍速") },
				ui.Select[float64]{
					TestID:   "setting-speed",
					Label:    "Speed",
					Options:  rateOpts,
					Value:    c.Player.Rate,
					OnChange: c.SetRate,
					Style:    core.Style{Width: core.Pct(100)},
				},
			),

			core.Show{
				When: func() bool { return cx.Env().Desktop() },
				Then: func(*core.Scope) core.Node {
					return core.View{
						Style: core.Style{Gap: 12},
						Children: []core.Node{
							hairlineDivider(),
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
									Gap:            10,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return tr(c, "HDMI / S/PDIF passthrough", "HDMI / 光纤源码直通") },
												Style:       core.Style{Color: colorTextPrimary, FontSize: 13},
											},
											core.Text{
												Content: "AC-3, E-AC-3, DTS, TrueHD",
												Style:   core.Style{Color: colorTextMuted, FontSize: 11},
											},
										},
									},
									ui.Switch{
										TestID:  "setting-passthrough",
										Label:   "Audio Passthrough",
										Checked: func() bool { return c.Player.Passthrough() != 0 },
										OnChange: func(on bool) {
											if on {
												c.Player.SetPassthrough(
													player.PassthroughAC3 | player.PassthroughEAC3 |
														player.PassthroughDTS | player.PassthroughDTSHD |
														player.PassthroughTrueHD,
												)
												c.ShowOSD(tr(c, "Audio Passthrough: On", "音频直通：开"))
											} else {
												c.Player.SetPassthrough(0)
												c.ShowOSD(tr(c, "Audio Passthrough: Off", "音频直通：关"))
											}
										},
									},
								},
							},
						},
					}
				},
			},

			infoCardFunc(func() string { return tr(c, "Audio output", "音频输出") },
				kvRowFunc("inspector-audio", func() string { return tr(c, "Signal", "信号") }, func() string {
					o := c.Player.AudioOutput()
					if o.SampleRate == 0 {
						return tr(c, "Inactive", "未激活")
					}
					mode := "PCM"
					if o.Passthrough {
						mode = tr(c, "Passthrough (", "直通 (") + o.Codec + ")"
					}
					return fmt.Sprintf("%s · %g kHz · %d ch", mode, float64(o.SampleRate)/1000, o.Channels)
				}),
			),
		},
	}
}

func subtitleSettingsPanel(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "Subtitle track", "字幕轨道") },
				ui.Select[int]{
					TestID:      "setting-sub-track",
					Label:       "Subtitles",
					PlaceholderFunc: func() string { return tr(c, "No Subtitles", "无字幕") },
					OptionsFunc: func() []ui.Option[int] { return trackOptions(c, player.Subtitle, tr(c, "No Subtitles", "关闭字幕")) },
					Value:       c.Player.SubtitleTrack,
					OnChange:    func(id int) { _ = c.Player.SelectSubtitle(id) },
					Style:       core.Style{Width: core.Pct(100)},
				},
			),

			ui.Button{
				TestID:   "setting-load-sub",
				TextFunc: func() string { return tr(c, "Load External Subtitle…", "加载外挂字幕…") },
				Icon:     lucide.FileText,
				Variant:  ui.ButtonSecondary,
				Style:    core.Style{Width: core.Pct(100)},
				OnPress:  c.PickAndLoadSubtitle,
			},

			hairlineDivider(),

			core.View{
				Style: core.Style{Gap: 7},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return tr(c, "Timing delay", "时间轴延迟") },
								Style:       core.Style{Color: colorTextSecondary, FontSize: 12, FontWeight: core.FontWeightMedium},
							},
							core.Text{
								ContentFunc: func() string { return fmt.Sprintf("%+.1f s", c.SubtitleDelay.Get().Seconds()) },
								Style:       core.Style{Color: colorTextPrimary, FontSize: 12, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
							},
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, Gap: 6},
						Children: []core.Node{
							ui.Button{
								TestID:  "setting-sub-delay-minus",
								Text:    "-0.1s",
								Variant: ui.ButtonSecondary,
								Size:    ui.SizeSmall,
								Flex:    1,
								OnPress: func() { c.AdjustSubtitleDelay(-100 * time.Millisecond) },
							},
							ui.Button{
								TestID:   "setting-sub-delay-reset",
								TextFunc: func() string { return tr(c, "Reset", "重置") },
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								OnPress:  c.ResetSubtitleDelay,
							},
							ui.Button{
								TestID:  "setting-sub-delay-plus",
								Text:    "+0.1s",
								Variant: ui.ButtonSecondary,
								Size:    ui.SizeSmall,
								Flex:    1,
								OnPress: func() { c.AdjustSubtitleDelay(100 * time.Millisecond) },
							},
						},
					},
				},
			},

			settingRowFunc(
				func() string { return tr(c, "Text color", "字幕颜色") },
				ui.Select[string]{
					TestID: "setting-sub-color",
					Label:  "Subtitle Color",
					OptionsFunc: func() []ui.Option[string] {
						return []ui.Option[string]{
							{Value: "#ffffff", Label: tr(c, "White", "纯白")},
							{Value: "#fde047", Label: tr(c, "Soft Yellow", "柔和黄")},
							{Value: "#bae6fd", Label: tr(c, "Ice Blue", "冰川蓝")},
							{Value: "#e4e4e7", Label: tr(c, "Warm Silver", "暖银色")},
						}
					},
					Value: func() string { return c.Store.Prefs.Get().SubtitleColor },
					OnChange: func(v string) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.SubtitleColor = v
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),

			settingRowWithValueFunc(
				func() string { return tr(c, "Font size", "字幕字号") },
				func() string { return fmt.Sprintf("%.0f pt", c.Store.Prefs.Get().SubtitleFontSize) },
				ui.Slider{
					TestID: "setting-sub-size",
					Label:  "Subtitle Font Size",
					Min:    14,
					Max:    44,
					Value:  func() float64 { return float64(c.Store.Prefs.Get().SubtitleFontSize) },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.SubtitleFontSize = float32(v)
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),

			settingRowWithValueFunc(
				func() string { return tr(c, "Vertical offset", "垂直偏移") },
				func() string { return fmt.Sprintf("%.0f pt", c.Store.Prefs.Get().SubtitleOffset) },
				ui.Slider{
					TestID: "setting-sub-offset",
					Label:  "Subtitle Offset",
					Min:    12,
					Max:    160,
					Value:  func() float64 { return float64(c.Store.Prefs.Get().SubtitleOffset) },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.SubtitleOffset = float32(v)
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),

			settingRowWithValueFunc(
				func() string { return tr(c, "Background opacity", "背景框透明度") },
				func() string { return fmt.Sprintf("%.0f%%", c.Store.Prefs.Get().SubtitleBgOpacity*100) },
				ui.Slider{
					TestID: "setting-sub-bg",
					Label:  "Subtitle Background Opacity",
					Min:    0,
					Max:    0.85,
					Step:   0.05,
					Value:  func() float64 { return float64(c.Store.Prefs.Get().SubtitleBgOpacity) },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.SubtitleBgOpacity = float32(v)
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),

			hairlineDivider(),

			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return tr(c, "Auto-load sibling subtitles", "自动加载同目录字幕") },
						Style:       core.Style{Color: colorTextPrimary, FontSize: 13},
					},
					ui.Switch{
						TestID:  "setting-autoload-sub",
						Label:   "Auto-load sibling subtitles",
						Checked: func() bool { return c.Store.Prefs.Get().AutoLoadSub },
						OnChange: func(on bool) {
							_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
								p.AutoLoadSub = on
								return p
							})
						},
					},
				},
			},
		},
	}
}

func trackOptions(c *engine.Controller, kind player.Kind, noneLabel string) []ui.Option[int] {
	opts := []ui.Option[int]{{Value: -1, Label: noneLabel}}
	info := c.Player.Info()
	if info == nil {
		return opts
	}
	n := 0
	for _, t := range info.Tracks {
		if t.Kind != kind {
			continue
		}
		n++
		label := t.Title
		if label == "" {
			if isChinese(c) {
				label = fmt.Sprintf("轨道 %d", n)
			} else {
				label = fmt.Sprintf("Track %d", n)
			}
		}
		if t.Language != "" && t.Language != "und" {
			label += " (" + t.Language + ")"
		}
		if t.External {
			label += tr(c, " [Ext]", " [外挂]")
		}
		opts = append(opts, ui.Option[int]{Value: t.ID, Label: label})
	}
	return opts
}
