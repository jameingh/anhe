package app

import (
	"anhe/internal/engine"
	"anhe/internal/state"
	"fmt"
	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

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
						Gradients:       glassSheen,
						GlassEffect:     core.GlassRegular,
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
