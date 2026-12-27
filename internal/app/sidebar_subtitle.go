package app

import (
	"anhe/internal/engine"
	"anhe/internal/state"
	"fmt"
	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"time"
)

func subtitleSettingsPanel(c *engine.Controller) core.Node {
	return core.View{
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			settingRowFunc(
				func() string { return tr(c, "Subtitle track", "字幕轨道") },
				ui.Select[int]{
					TestID:          "setting-sub-track",
					Label:           "Subtitles",
					PlaceholderFunc: func() string { return tr(c, "No Subtitles", "无字幕") },
					OptionsFunc: func() []ui.Option[int] {
						return trackOptions(c, player.Subtitle, tr(c, "No Subtitles", "关闭字幕"))
					},
					Value:    c.Player.SubtitleTrack,
					OnChange: func(id int) { _ = c.Player.SelectSubtitle(id) },
					Style:    core.Style{Width: core.Pct(100)},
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
