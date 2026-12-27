package app

import (
	"anhe/internal/engine"
	"anhe/internal/media"
	"anhe/internal/state"
	"fmt"
	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"time"
)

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
