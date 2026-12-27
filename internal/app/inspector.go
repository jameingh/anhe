package app

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"anhe/internal/engine"
	"anhe/internal/media"
)

func trackKindLabel(c *engine.Controller, k player.Kind) string {
	switch k {
	case player.Video:
		return tr(c, "Video", "视频")
	case player.Audio:
		return tr(c, "Audio", "音频")
	case player.Subtitle:
		return tr(c, "Subtitle", "字幕")
	default:
		return tr(c, "Track", "轨道")
	}
}

// inspectorModal renders IINA's detailed Media Inspector window (Mod+I).
func inspectorModal(_ *core.Scope, c *engine.Controller) core.Node {
	return core.Show{
		When: c.InspectorOpen.Get,
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID: "inspector-backdrop",
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(0),
					Right:          core.Pt(0),
					Bottom:         core.Pt(0),
					Left:           core.Pt(0),
					Background:     core.RGBA(0x000000, 0.50),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Padding:        core.All(28),
				},
				OnPress: func(core.PressEvent) {
					c.InspectorOpen.Set(false)
				},
				Children: []core.Node{
					core.View{
						TestID: "inspector-modal",
						Style: core.Style{
							Width:           core.Pt(460),
							MaxWidth:        core.Pct(94),
							MaxHeight:       core.Pct(85),
							CornerRadius:    radiusCard,
							BorderCurve:     core.BorderCurveContinuous,
							Background:      colorGlassModal,
							Gradients:       glassSheen,
							GlassEffect:     core.GlassRegular,
							BackdropFilters: glassBlurPanel,
							BorderColor:     colorBorderGlass,
							BorderWidth:     1,
							Shadows:         shadowCard,
							Padding:         core.All(20),
							Gap:             14,
						},
						OnPress: func(core.PressEvent) {},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return tr(c, "Media Inspector", "媒体检查器") },
										Style: core.Style{
											Color:      colorTextPrimary,
											FontSize:   15,
											FontWeight: core.FontWeightSemibold,
										},
									},
									ui.IconButton{
										TestID:    "inspector-close",
										Icon:      lucide.X,
										LabelFunc: func() string { return tr(c, "Close Inspector", "关闭检查器") },
										Shortcut:  "escape",
										OnPress:   func() { c.InspectorOpen.Set(false) },
									},
								},
							},
							core.View{
								Style: core.Style{
									Borders:      core.Edges{Bottom: 1},
									BorderColors: core.EdgeColors{Bottom: colorDivider},
								},
								Children: []core.Node{
									ui.Tabs[string]{
										TestID:  "inspector-tabs",
										Variant: ui.TabsUnderline,
										Equal:   true,
										OptionsFunc: func() []ui.Option[string] {
											return []ui.Option[string]{
												{Value: "general", Label: tr(c, "General", "概览")},
												{Value: "video", Label: tr(c, "Video", "视频")},
												{Value: "audio", Label: tr(c, "Audio", "音频")},
												{Value: "tracks", Label: tr(c, "Tracks", "轨道")},
											}
										},
										Value:    c.InspectorTab.Get,
										OnChange: c.InspectorTab.Set,
									},
								},
							},
							ui.ScrollView{
								Style:        core.Style{MaxHeight: core.Pt(320)},
								ContentStyle: core.Style{Gap: 10},
								Children: []core.Node{
									core.Show{
										When: func() bool { return c.InspectorTab.Get() == "general" },
										Then: func(*core.Scope) core.Node {
											return infoCardFunc(func() string { return tr(c, "Container & Source", "容器与来源") },
												kvRowFunc("insp-title", func() string { return tr(c, "Title", "标题") }, c.Title.Get),
												kvRowFunc("insp-format", func() string { return tr(c, "Format", "格式") }, func() string {
													if info := c.Player.Info(); info != nil && info.Format != "" {
														return info.Format
													}
													return "—"
												}),
												kvRowFunc("insp-duration", func() string { return tr(c, "Duration", "时长") }, func() string {
													return media.FormatClock(c.Player.Duration())
												}),
												kvRowFunc("insp-bitrate", func() string { return tr(c, "Bitrate", "码率") }, func() string {
													if info := c.Player.Info(); info != nil && info.BitRate > 0 {
														return fmt.Sprintf("%d kbps", info.BitRate/1000)
													}
													return "—"
												}),
												kvRowFunc("insp-buffered", func() string { return tr(c, "Buffered", "已缓冲") }, func() string {
													return media.FormatClock(c.Player.Buffered())
												}),
											)
										},
									},
									core.Show{
										When: func() bool { return c.InspectorTab.Get() == "video" },
										Then: func(*core.Scope) core.Node {
											return infoCardFunc(func() string { return tr(c, "Video Pipeline", "视频管线") },
												kvRowFunc("insp-vsize", func() string { return tr(c, "Resolution", "分辨率") }, func() string {
													w, h := c.Player.VideoSize()
													if w == 0 || h == 0 {
														return "—"
													}
													return fmt.Sprintf("%d × %d", w, h)
												}),
												kvRowFunc("insp-vhw", func() string { return tr(c, "Decoder", "解码器") }, func() string {
													if hw := c.Player.HardwareDevice(); hw != "" {
														return hw
													}
													return tr(c, "Software", "软件解码")
												}),
												kvRowFunc("insp-vaspect", func() string { return tr(c, "Aspect override", "宽高比") }, func() string {
													return string(c.AspectRatio.Get())
												}),
												kvRowFunc("insp-vrot", func() string { return tr(c, "Rotation", "旋转") }, func() string {
													return fmt.Sprintf("%d°", c.Rotation.Get())
												}),
											)
										},
									},
									core.Show{
										When: func() bool { return c.InspectorTab.Get() == "audio" },
										Then: func(*core.Scope) core.Node {
											return infoCardFunc(func() string { return tr(c, "Audio Output", "音频输出") },
												kvRowFunc("insp-amode", func() string { return tr(c, "Mode", "模式") }, func() string {
													o := c.Player.AudioOutput()
													if o.SampleRate == 0 {
														return tr(c, "Inactive", "未激活")
													}
													if o.Passthrough {
														return tr(c, "Passthrough (", "直通 (") + o.Codec + ")"
													}
													return "PCM"
												}),
												kvRowFunc("insp-arate", func() string { return tr(c, "Sample rate", "采样率") }, func() string {
													if o := c.Player.AudioOutput(); o.SampleRate > 0 {
														return fmt.Sprintf("%g kHz", float64(o.SampleRate)/1000)
													}
													return "—"
												}),
												kvRowFunc("insp-ach", func() string { return tr(c, "Channels", "声道") }, func() string {
													if o := c.Player.AudioOutput(); o.Channels > 0 {
														return fmt.Sprintf("%d ch", o.Channels)
													}
													return "—"
												}),
												kvRowFunc("insp-avol", func() string { return tr(c, "Volume", "音量") }, func() string {
													if c.Player.Muted() {
														return tr(c, "Muted", "静音")
													}
													return fmt.Sprintf("%.0f%%", c.Player.Volume()*100)
												}),
											)
										},
									},
									core.Show{
										When: func() bool { return c.InspectorTab.Get() == "tracks" },
										Then: func(*core.Scope) core.Node {
											return core.Show{
												When: func() bool {
													info := c.Player.Info()
													return info == nil || len(info.Tracks) == 0
												},
												Then: func(*core.Scope) core.Node {
													return emptyPanelStateFunc(lucide.Layers, func() string { return tr(c, "No tracks in active media", "当前媒体无轨道信息") })
												},
												Else: func(*core.Scope) core.Node {
													return core.Each(
														func() []player.Track {
															if info := c.Player.Info(); info != nil {
																return info.Tracks
															}
															return nil
														},
														func(trItem player.Track) int { return trItem.ID },
														func(_ *core.Scope, item func() player.Track, _ func() int) core.Node {
															return kvRowFunc("", func() string { return trackKindLabel(c, item().Kind) }, func() string {
																ti := item()
																label := ti.Title
																if label == "" {
																	label = ti.Codec
																}
																if ti.Language != "" && ti.Language != "und" {
																	label += " (" + ti.Language + ")"
																}
																if ti.External {
																	label += tr(c, " [Ext]", " [外挂]")
																}
																return label
															})
														},
													)
												},
											}
										},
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
