package app

import (
	"anhe/internal/engine"
	"fmt"
	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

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
					TestID:          "setting-audio-track",
					Label:           "Audio Track",
					PlaceholderFunc: func() string { return tr(c, "No Audio", "无音轨") },
					OptionsFunc:     func() []ui.Option[int] { return trackOptions(c, player.Audio, tr(c, "No Sound", "静音 / 无音轨")) },
					Value:           c.Player.AudioTrack,
					OnChange:        func(id int) { _ = c.Player.SelectAudio(id) },
					Style:           core.Style{Width: core.Pct(100)},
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
