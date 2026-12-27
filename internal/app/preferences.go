package app

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/state"
)

// preferencesModal renders IINA's categorized Preferences window (Mod+,).
// Adapts automatically between a split desktop rail and a compact top tab strip on narrow windows.
func preferencesModal(cx *core.Scope, c *engine.Controller) core.Node {
	desktop := cx.Env().Desktop()
	navItems := func() []core.Node {
		return []core.Node{
			prefNavItem(c, "general", "General", "通用", lucide.Settings),
			prefNavItem(c, "ui", "UI & Controls", "界面与控制", lucide.LayoutTemplate),
			prefNavItem(c, "playback", "Playback", "播放", lucide.Play),
			prefNavItem(c, "subtitle", "Subtitles", "字幕", lucide.Captions),
			prefNavItem(c, "shortcuts", "Shortcuts", "快捷键", lucide.Keyboard),
		}
	}
	header := core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            8,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string {
					switch c.PreferencesTab.Get() {
					case "ui":
						return tr(c, "UI & Controls", "界面与控制")
					case "playback":
						return tr(c, "Playback", "播放")
					case "subtitle":
						return tr(c, "Subtitles", "字幕")
					case "shortcuts":
						return tr(c, "Keyboard Shortcuts", "快捷键")
					default:
						return tr(c, "General", "通用")
					}
				},
				Style: core.Style{
					Color:      colorTextPrimary,
					FontSize:   16,
					FontWeight: core.FontWeightSemibold,
					FlexShrink: core.Shrink(1),
				},
			},
			ui.IconButton{
				TestID:    "preferences-close",
				Icon:      lucide.X,
				LabelFunc: func() string { return tr(c, "Close Preferences", "关闭偏好设置") },
				Shortcut:  "escape",
				OnPress:   func() { c.PreferencesOpen.Set(false) },
			},
		},
	}
	bodyScroll := ui.ScrollView{
		Style:        core.Style{FlexGrow: 1},
		ContentStyle: core.Style{Gap: 16},
		Children: []core.Node{
			core.Show{
				When: func() bool { return c.PreferencesTab.Get() == "general" },
				Then: func(*core.Scope) core.Node { return prefGeneralPane(c) },
			},
			core.Show{
				When: func() bool { return c.PreferencesTab.Get() == "ui" },
				Then: func(*core.Scope) core.Node { return prefUIPane(c) },
			},
			core.Show{
				When: func() bool { return c.PreferencesTab.Get() == "playback" },
				Then: func(*core.Scope) core.Node { return prefPlaybackPane(c) },
			},
			core.Show{
				When: func() bool { return c.PreferencesTab.Get() == "subtitle" },
				Then: func(*core.Scope) core.Node { return prefSubtitlePane(c) },
			},
			core.Show{
				When: func() bool { return c.PreferencesTab.Get() == "shortcuts" },
				Then: func(*core.Scope) core.Node { return prefShortcutsPane(c) },
			},
		},
	}

	var modalChildren []core.Node
	dir := core.Row
	if desktop {
		leftChildren := append([]core.Node{
			core.Text{
				ContentFunc: func() string { return tr(c, "Preferences", "偏好设置") },
				Style: core.Style{
					Color:      colorTextPrimary,
					FontSize:   14,
					FontWeight: core.FontWeightSemibold,
					Padding:    core.Edges{Left: 10, Bottom: 10},
				},
			},
		}, navItems()...)
		modalChildren = []core.Node{
			core.View{
				Style: core.Style{
					Width:        core.Pt(184),
					Background:   core.RGBA(0x09090b, 0.55),
					Borders:      core.Edges{Right: 1},
					BorderColors: core.EdgeColors{Right: colorDivider},
					Padding:      core.Edges{Top: 18, Bottom: 18, Left: 12, Right: 12},
					Gap:          4,
				},
				Children: leftChildren,
			},
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					Padding:    core.Edges{Top: 18, Bottom: 18, Left: 22, Right: 22},
					Gap:        16,
				},
				Children: []core.Node{header, hairlineDivider(), bodyScroll},
			},
		}
	} else {
		dir = core.Column
		modalChildren = []core.Node{
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					Padding:    core.All(16),
					Gap:        12,
				},
				Children: []core.Node{
					header,
					core.View{
						Style: core.Style{
							Direction: core.Row,
							Wrap:      core.Wrap,
							Gap:       4,
						},
						Children: navItems(),
					},
					hairlineDivider(),
					bodyScroll,
				},
			},
		}
	}

	return core.Show{
		When: c.PreferencesOpen.Get,
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID: "preferences-backdrop",
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(0),
					Right:          core.Pt(0),
					Bottom:         core.Pt(0),
					Left:           core.Pt(0),
					Background:     core.RGBA(0x000000, 0.56),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Padding:        core.All(16),
				},
				OnPress: func(core.PressEvent) {
					c.PreferencesOpen.Set(false)
				},
				Children: []core.Node{
					core.View{
						TestID: "preferences-modal",
						Style: core.Style{
							Width:           core.Pt(700),
							MaxWidth:        core.Pct(100),
							Height:          core.Pt(500),
							MaxHeight:       core.Pct(90),
							CornerRadius:    radiusCard,
							BorderCurve:     core.BorderCurveContinuous,
							Background:      colorGlassModal,
							Gradients:       glassSheen,
							GlassEffect:     core.GlassRegular,
							BackdropFilters: glassBlurPanel,
							BorderColor:     colorBorderGlass,
							BorderWidth:     1,
							Shadows:         shadowCard,
							Direction:       dir,
							Overflow:        core.Hidden,
						},
						OnPress:  func(core.PressEvent) {},
						Children: modalChildren,
					},
				},
			}
		},
	}
}

func prefNavItem(c *engine.Controller, key, en, zh string, icon func() *core.SVG) core.Node {
	return core.View{
		TestID: "pref-nav-" + key,
		StyleFunc: func() core.Style {
			active := c.PreferencesTab.Get() == key
			bg, hoverBg := core.Transparent, colorRowHover
			if active {
				bg, hoverBg = colorRowActive, colorRowActHov
			}
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          9,
				Padding:      core.Symmetric(8, 10),
				CornerRadius: radiusSub,
				BorderCurve:  core.BorderCurveContinuous,
				Background:   bg,
				Cursor:       core.CursorPointer,
				Hover:        &core.Style{Background: hoverBg},
			}
		},
		OnPress: func(core.PressEvent) {
			c.PreferencesTab.Set(key)
		},
		Children: []core.Node{
			core.Icon{
				SVG: icon(),
				StyleFunc: func() core.Style {
					col := colorTextMuted
					if c.PreferencesTab.Get() == key {
						col = colorTextPrimary
					}
					return core.Style{FontSize: 15, Color: col}
				},
			},
			core.Text{
				ContentFunc: func() string { return tr(c, en, zh) },
				StyleFunc: func() core.Style {
					col := colorTextSecondary
					weight := core.FontWeightNormal
					if c.PreferencesTab.Get() == key {
						col = colorTextPrimary
						weight = core.FontWeightMedium
					}
					return core.Style{Color: col, FontSize: 13, FontWeight: weight}
				},
			},
		},
	}
}

func prefToggleRowFunc(label, desc func() string, checked func() bool, onChange func(bool)) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            14,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.Text{
						ContentFunc: label,
						Style:       core.Style{Color: colorTextPrimary, FontSize: 13},
					},
					core.Text{
						ContentFunc: desc,
						Style:       core.Style{Color: colorTextMuted, FontSize: 11},
					},
				},
			},
			ui.Switch{
				LabelFunc: label,
				Checked:   checked,
				OnChange:  onChange,
			},
		},
	}
}

func settingRowFunc(label func() string, control core.Node) core.Node {
	return core.View{
		Style: core.Style{Gap: 7},
		Children: []core.Node{
			core.Text{
				ContentFunc: label,
				Style: core.Style{
					Color:      colorTextSecondary,
					FontSize:   12,
					FontWeight: core.FontWeightMedium,
				},
			},
			control,
		},
	}
}

func settingRowWithValueFunc(label, value func() string, control core.Node) core.Node {
	return core.View{
		Style: core.Style{Gap: 7},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: label,
						Style: core.Style{
							Color:      colorTextSecondary,
							FontSize:   12,
							FontWeight: core.FontWeightMedium,
						},
					},
					core.Text{
						ContentFunc: value,
						Style: core.Style{
							Color:       colorTextPrimary,
							FontSize:    12,
							FontWeight:  core.FontWeightMedium,
							FontVariant: core.FontTabularNums,
						},
					},
				},
			},
			control,
		},
	}
}

func prefGeneralPane(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "Interface language", "界面语言") },
				ui.Select[string]{
					TestID: "pref-language",
					Label:  "Language",
					Options: []ui.Option[string]{
						{Value: "auto", Label: "Auto (System)"},
						{Value: "en", Label: "English"},
						{Value: "zh", Label: "简体中文"},
					},
					Value: func() string { return c.Store.Prefs.Get().Language },
					OnChange: func(v string) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.Language = v
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Resume last playback position", "记住上次播放进度") },
				func() string {
					return tr(c, "Automatically seek back to where you left off when reopening media.", "重新打开媒体时自动跳转到上次观看位置。")
				},
				func() bool { return c.Store.Prefs.Get().ResumePlayback },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.ResumePlayback = on
						return p
					})
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Remember playlist queue", "记住播放列表队列") },
				func() string {
					return tr(c, "Restore your previous playlist automatically on next launch.", "下次启动时自动恢复上次的播放列表。")
				},
				func() bool { return c.Store.Prefs.Get().RememberPlaylist },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.RememberPlaylist = on
						return p
					})
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Auto-load sibling episodes", "自动加载同目录剧集") },
				func() string {
					return tr(c, "Populate the playlist with matching videos or audio in the same folder.", "打开文件时自动把同目录的相邻音视频加入播放列表。")
				},
				func() bool { return c.Store.Prefs.Get().AutoLoadPlaylist },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.AutoLoadPlaylist = on
						return p
					})
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Hardware video decoding", "硬件视频解码") },
				func() string {
					return tr(c, "Use GPU acceleration (D3D11VA / VideoToolbox / VAAPI). Applies on next launch.", "使用 GPU 硬解加速（下次启动生效）。")
				},
				func() bool { return c.Store.Prefs.Get().HardwareDecode },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.HardwareDecode = on
						return p
					})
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
					core.View{
						Style: core.Style{Gap: 2},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return tr(c, "Recent playback history", "最近播放历史") },
								Style:       core.Style{Color: colorTextPrimary, FontSize: 13},
							},
							core.Text{
								ContentFunc: func() string {
									n := len(c.Store.History.Get())
									if isChinese(c) {
										return fmt.Sprintf("已保存 %d 条记录", n)
									}
									return fmt.Sprintf("%d saved entries", n)
								},
								Style: core.Style{Color: colorTextMuted, FontSize: 11, FontVariant: core.FontTabularNums},
							},
						},
					},
					ui.Button{
						TextFunc: func() string { return tr(c, "Clear History", "清空历史") },
						Variant:  ui.ButtonSecondary,
						Size:     ui.SizeSmall,
						OnPress:  c.ClearHistory,
					},
				},
			},
			hairlineDivider(),
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Gap: 2},
						Children: []core.Node{
							core.Text{
								Content: "Anhe Player v" + engine.AppVersion,
								Style:   core.Style{Color: colorTextPrimary, FontSize: 13},
							},
							core.Text{
								ContentFunc: func() string {
									if s := c.UpdateStatus.Get(); s != "" {
										return s
									}
									return tr(c, "Check GitHub Releases for updates.", "从 GitHub Releases 检查新版本。")
								},
								Style: core.Style{Color: colorTextMuted, FontSize: 11},
							},
						},
					},
					ui.Button{
						TestID:   "pref-check-update",
						TextFunc: func() string { return tr(c, "Check Updates", "检查更新") },
						Variant:  ui.ButtonSecondary,
						Size:     ui.SizeSmall,
						Busy:     c.UpdateChecking.Get,
						OnPress:  c.CheckForUpdatesAsync,
					},
				},
			},
		},
	}
}

func prefUIPane(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "On-Screen Controller layout", "屏显控制栏布局") },
				ui.Select[state.OSCLayout]{
					Label: "OSC Layout",
					OptionsFunc: func() []ui.Option[state.OSCLayout] {
						return []ui.Option[state.OSCLayout]{
							{Value: state.OSCFloating, Label: tr(c, "Floating (IINA Default)", "悬浮毛玻璃（IINA 默认）")},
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
			prefToggleRowFunc(
				func() string { return tr(c, "Auto-hide controller while playing", "播放时自动隐藏控制栏") },
				func() string {
					return tr(c, "Fade the on-screen controller away after pointer inactivity.", "一段时间无操作后自动隐藏控制栏。")
				},
				func() bool { return c.Store.Prefs.Get().AutoHideOSC },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.AutoHideOSC = on
						return p
					})
				},
			),
			settingRowWithValueFunc(
				func() string { return tr(c, "Auto-hide delay", "自动隐藏延迟") },
				func() string { return fmt.Sprintf("%d s", c.Store.Prefs.Get().OSCHideDelay) },
				ui.Slider{
					Label: "OSC Hide Delay",
					Min:   1,
					Max:   10,
					Step:  1,
					Value: func() float64 { return float64(c.Store.Prefs.Get().OSCHideDelay) },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.OSCHideDelay = int(v)
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			settingRowWithValueFunc(
				func() string { return tr(c, "OSD notification duration", "OSD 提示显示时长") },
				func() string { return fmt.Sprintf("%.1f s", c.Store.Prefs.Get().OSDDuration) },
				ui.Slider{
					Label: "OSD Duration",
					Min:   0.5,
					Max:   4.0,
					Step:  0.1,
					Value: func() float64 { return c.Store.Prefs.Get().OSDDuration },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.OSDDuration = v
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Show remaining time", "显示剩余时间") },
				func() string {
					return tr(c, "Display countdown time instead of total media duration in the controller.", "在控制栏右侧显示倒计时而非总时长。")
				},
				func() bool { return c.Store.Prefs.Get().ShowRemaining },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.ShowRemaining = on
						return p
					})
				},
			),
		},
	}
}

func prefPlaybackPane(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "When media finishes", "播放结束时") },
				ui.Select[state.EndAction]{
					Label: "End Action",
					OptionsFunc: func() []ui.Option[state.EndAction] {
						return []ui.Option[state.EndAction]{
							{Value: state.EndNext, Label: tr(c, "Play Next in Playlist", "自动播放下一项")},
							{Value: state.EndStop, Label: tr(c, "Pause at End", "停留在最后一帧")},
							{Value: state.EndClose, Label: tr(c, "Close Media (Return to Welcome)", "关闭媒体并返回欢迎页")},
						}
					},
					Value: func() state.EndAction { return c.Store.Prefs.Get().EndAction },
					OnChange: func(v state.EndAction) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.EndAction = v
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			settingRowFunc(
				func() string { return tr(c, "Default aspect ratio", "默认宽高比") },
				ui.Select[state.AspectRatioMode]{
					Label: "Default Aspect Ratio",
					OptionsFunc: func() []ui.Option[state.AspectRatioMode] {
						return []ui.Option[state.AspectRatioMode]{
							{Value: state.AspectDefault, Label: tr(c, "Default (Source)", "默认（原始比例）")},
							{Value: state.Aspect16x9, Label: "16:9"},
							{Value: state.Aspect4x3, Label: "4:3"},
							{Value: state.Aspect21x9, Label: tr(c, "21:9 Cinema", "21:9 电影宽屏")},
							{Value: state.Aspect1x1, Label: tr(c, "1:1 Square", "1:1 正方形")},
						}
					},
					Value: func() state.AspectRatioMode { return c.Store.Prefs.Get().AspectRatio },
					OnChange: func(v state.AspectRatioMode) {
						c.AspectRatio.Set(v)
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.AspectRatio = v
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Exact seeking", "精确帧定位") },
				func() string {
					return tr(c, "Seek precisely to the requested frame instead of the nearest keyframe.", "跳转到精确帧而非最近关键帧（略慢但更准）。")
				},
				func() bool { return c.Store.Prefs.Get().ExactSeek },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.ExactSeek = on
						return p
					})
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Double-click toggles fullscreen", "双击画面切换全屏") },
				func() string {
					return tr(c, "Double-click the video surface to enter or exit fullscreen mode.", "在视频区域双击即可进入或退出全屏。")
				},
				func() bool { return c.Store.Prefs.Get().DoubleClickFS },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.DoubleClickFS = on
						return p
					})
				},
			),
		},
	}
}

func prefSubtitlePane(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "Text color", "字幕颜色") },
				ui.Select[string]{
					Label: "Subtitle Color",
					OptionsFunc: func() []ui.Option[string] {
						return []ui.Option[string]{
							{Value: "#ffffff", Label: tr(c, "White (Default)", "纯白（默认）")},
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
					Label: "Font Size",
					Min:   14,
					Max:   48,
					Value: func() float64 { return float64(c.Store.Prefs.Get().SubtitleFontSize) },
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
				func() string { return tr(c, "Background box opacity", "字幕背景框透明度") },
				func() string { return fmt.Sprintf("%.0f%%", c.Store.Prefs.Get().SubtitleBgOpacity*100) },
				ui.Slider{
					Label: "Subtitle Background Opacity",
					Min:   0,
					Max:   0.85,
					Step:  0.05,
					Value: func() float64 { return float64(c.Store.Prefs.Get().SubtitleBgOpacity) },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.SubtitleBgOpacity = float32(v)
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			settingRowWithValueFunc(
				func() string { return tr(c, "Shadow radius", "字幕阴影半径") },
				func() string { return fmt.Sprintf("%.0f px", c.Store.Prefs.Get().SubtitleShadow) },
				ui.Slider{
					Label: "Subtitle Shadow",
					Min:   0,
					Max:   10,
					Step:  1,
					Value: func() float64 { return float64(c.Store.Prefs.Get().SubtitleShadow) },
					OnChange: func(v float64) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							p.SubtitleShadow = float32(v)
							return p
						})
					},
					Style: core.Style{Width: core.Pct(100)},
				},
			),
			prefToggleRowFunc(
				func() string { return tr(c, "Auto-load sibling subtitles", "自动加载同目录字幕") },
				func() string {
					return tr(c, "Automatically discover matching .srt / .vtt / .ass files next to the video.", "自动匹配视频同目录下的 .srt / .vtt / .ass 外挂字幕。")
				},
				func() bool { return c.Store.Prefs.Get().AutoLoadSub },
				func(on bool) {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.AutoLoadSub = on
						return p
					})
				},
			),
		},
	}
}

func prefShortcutsPane(c *engine.Controller) core.Node {
	editable := [][4]string{
		{"toggle_play", "Play / Pause", "播放 / 暂停", "space"},
		{"fullscreen", "Fullscreen", "全屏", "f"},
		{"playlist", "Playlist", "播放列表", "p"},
		{"ontop", "Float on Top", "窗口置顶", "t"},
		{"music_mode", "Music Mode", "音乐模式", "mod+m"},
	}
	items := make([]core.Node, 0, 24)
	items = append(items, core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Edges{Bottom: 4},
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return tr(c, "Custom bindings (restart to apply)", "自定义按键（重启生效）") },
				Style:       core.Style{Color: colorTextMuted, FontSize: 11},
			},
			ui.Button{
				TestID:   "pref-shortcuts-reset",
				TextFunc: func() string { return tr(c, "Reset Defaults", "恢复默认") },
				Variant:  ui.ButtonGhost,
				Size:     ui.SizeSmall,
				OnPress: func() {
					_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
						p.KeyBindings = nil
						return p
					})
				},
			},
		},
	})
	for _, r := range editable {
		action, en, zh, defKey := r[0], r[1], r[2], r[3]
		items = append(items, core.View{
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            12,
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return tr(c, en, zh) },
					Style:       core.Style{Color: colorTextPrimary, FontSize: 12},
				},
				ui.Input{
					TestID:      "keybind-" + action,
					Placeholder: defKey,
					Value: func() string {
						if m := c.Store.Prefs.Get().KeyBindings; m != nil && m[action] != "" {
							return m[action]
						}
						return defKey
					},
					OnChange: func(v string) {
						_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
							if p.KeyBindings == nil {
								p.KeyBindings = map[string]string{}
							}
							p.KeyBindings[action] = v
							return p
						})
					},
					Style: core.Style{Width: core.Pt(110)},
				},
			},
		})
	}
	// Conflict warning when two editable shortcuts share the same binding
	items = append(items, core.Show{
		When: func() bool {
			seen := map[string]bool{}
			m := c.Store.Prefs.Get().KeyBindings
			for _, r := range editable {
				k := r[3]
				if m != nil && m[r[0]] != "" {
					k = m[r[0]]
				}
				if seen[k] {
					return true
				}
				seen[k] = true
			}
			return false
		},
		Then: func(*core.Scope) core.Node {
			return core.Text{
				TestID: "pref-shortcuts-conflict",
				ContentFunc: func() string {
					return tr(c, "Duplicate shortcut detected — please assign unique keys.", "检测到重复快捷键，请为每个操作设置不同按键。")
				},
				Style: core.Style{Color: colorDanger, FontSize: 11},
			}
		},
	})
	items = append(items, hairlineDivider())

	rows := [][3]string{
		{"Seek ±5s / ±30s", "快退 / 快进 5s（30s）", "← → / Shift+← →"},
		{"Seek ±10s", "快退 / 快进 10s", "J / L"},
		{"Step Frame", "上一帧 / 下一帧", ", / ."},
		{"Prev / Next Chapter", "上一章 / 下一章", "Shift+P / Shift+N"},
		{"Volume ±5% / Mute", "音量 ±5% / 静音", "↑ ↓ / M"},
		{"Speed ± / Reset 1×", "倍速调节 / 重置 1×", "[ ] / Backspace"},
		{"Subtitle Delay ±0.1s / Reset", "字幕延迟 ±0.1s / 重置", "Z / X / Shift+Z"},
		{"Rotate 90° / Mirror H", "旋转 90° / 水平镜像", "Mod+R / Mod+Alt+H"},
		{"Reset Video Adjustments", "重置画面与色彩调节", "Shift+0"},
		{"A-B Loop / Snapshot", "A-B 循环 / 截图", "Shift+L / Mod+S"},
		{"Video / Audio / Sub", "视频 / 音频 / 字幕设置", "V / A / U"},
		{"Preferences / Inspector", "偏好设置 / 媒体检查器", "Mod+, / Mod+I"},
		{"Open File / Close Media", "打开文件 / 关闭媒体", "Mod+O / Mod+W"},
	}
	for _, r := range rows {
		en, zh, keys := r[0], r[1], r[2]
		items = append(items, core.View{
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(5, 0),
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return tr(c, en, zh) },
					Style:       core.Style{Color: colorTextSecondary, FontSize: 12},
				},
				shortcutChip(keys),
			},
		})
	}
	return core.View{
		Style:    core.Style{Gap: 6},
		Children: items,
	}
}
