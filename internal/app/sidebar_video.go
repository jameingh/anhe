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
)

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
