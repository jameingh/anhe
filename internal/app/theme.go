package app

import "github.com/nsgo-dev/nsgo/core"

// Unified cinema-grade design tokens for Anhe Player.
// Aesthetic: Restrained obsidian monochrome, smoked glass overlays,
// hairline specular rims, and crisp luminous off-white primary actions.
var (
	// Canvas & Backdrop
	colorStageBg    = core.RGB(0x000000)
	colorBackdropBg = core.RGB(0x09090b)

	// Surfaces (tuned for NSGo's native GlassRegular Liquid Glass shader)
	colorCardBg       = core.RGB(0x111114)
	colorCardElevated = core.RGB(0x18181c)
	colorGlassPanel   = core.RGBA(0x0f0f13, 0.28)
	colorGlassDocked  = core.RGBA(0x0c0c10, 0.36)
	colorGlassOSD     = core.RGBA(0x101014, 0.32)
	colorGlassModal   = core.RGBA(0x121216, 0.38)

	// Interactive row fills
	colorRowIdle    = core.RGBA(0xffffff, 0.025)
	colorRowHover   = core.RGBA(0xffffff, 0.065)
	colorRowPressed = core.RGBA(0xffffff, 0.105)
	colorRowActive  = core.RGBA(0xffffff, 0.10)
	colorRowActHov  = core.RGBA(0xffffff, 0.14)

	// Borders & hairlines
	colorBorderSubtle = core.RGBA(0xffffff, 0.08)
	colorBorderGlass  = core.RGBA(0xffffff, 0.20)
	colorBorderActive = core.RGBA(0xffffff, 0.28)
	colorDivider      = core.RGBA(0xffffff, 0.08)

	// Typography
	colorTextPrimary   = core.RGB(0xf4f4f5)
	colorTextSecondary = core.RGB(0xa1a1aa)
	colorTextMuted     = core.RGB(0x71717a)

	// Monochrome Luminous Accent (clean cinema aesthetic)
	colorAccent        = core.RGB(0xf4f4f5)
	colorAccentLight   = core.RGB(0xe4e4e7)
	colorAccentHover   = core.RGB(0xffffff)
	colorAccentPressed = core.RGB(0xd4d4d8)
	colorAccentInk     = core.RGB(0x09090b)

	// Semantic
	colorDanger       = core.RGB(0xf87171)
	colorDangerText   = core.RGB(0xfecaca)
	colorDangerBg     = core.RGBA(0x201012, 0.90)
	colorDangerBorder = core.RGBA(0xf87171, 0.30)

	// Shadows
	shadowCard = []core.BoxShadow{
		{Offset: core.Point{X: 0, Y: 24}, Blur: 56, Spread: -16, Color: core.RGBA(0x000000, 0.72)},
		{Offset: core.Point{X: 0, Y: 2}, Blur: 10, Spread: 0, Color: core.RGBA(0x000000, 0.40)},
	}
	shadowFloating = []core.BoxShadow{
		{Offset: core.Point{X: 0, Y: 16}, Blur: 40, Spread: -8, Color: core.RGBA(0x000000, 0.62)},
		{Offset: core.Point{X: 0, Y: 1}, Blur: 4, Spread: 0, Color: core.RGBA(0x000000, 0.36)},
	}
	shadowOSD = []core.BoxShadow{
		{Offset: core.Point{X: 0, Y: 10}, Blur: 28, Spread: -6, Color: core.RGBA(0x000000, 0.56)},
	}
	shadowSidebar = []core.BoxShadow{
		{Offset: core.Point{X: -14}, Blur: 40, Spread: -6, Color: core.RGBA(0x000000, 0.60)},
	}

	// Shared backdrop blur filters (blur + vibrancy saturation boost like macOS/Acrylic)
	glassBlurLight = []core.Filter{core.Blur(22), core.Saturate(1.65), core.Brightness(1.06)}
	glassBlurPanel = []core.Filter{core.Blur(28), core.Saturate(1.75), core.Brightness(1.08)}
	glassBlurBar   = []core.Filter{core.Blur(26), core.Saturate(1.65), core.Brightness(1.06)}

	// Subtle top specular glass sheen layered over translucent fills
	glassSheen = []core.Gradient{
		core.LinearGradient(180, core.RGBA(0xffffff, 0.11), core.RGBA(0xffffff, 0.02), core.Transparent),
	}
)

// Corner radii scale
const (
	radiusCard  core.Points = 18
	radiusFloat core.Points = 16
	radiusTile  core.Points = 14
	radiusRow   core.Points = 10
	radiusSub   core.Points = 8
	radiusPill  core.Points = 999
)

// appTheme returns a refined monochrome dark NSGo theme so all ui.* controls feel cohesive and native.
func appTheme() *core.Theme {
	t := core.DefaultTheme().Clone()
	t.Radius = 9
	t.Dark = core.Palette{
		Background:     colorBackdropBg,
		Surface:        colorCardBg,
		SurfaceHover:   colorRowHover,
		SurfacePressed: colorRowPressed,
		Border:         colorBorderGlass,
		Text:           colorTextPrimary,
		TextMuted:      colorTextSecondary,
		Accent:         colorAccentLight,
		AccentHover:    colorAccentHover,
		AccentPressed:  colorAccentPressed,
		AccentText:     colorAccentInk,
		Danger:         colorDanger,
		Warning:        core.RGB(0xfbbf24),
		Success:        core.RGB(0x34d399),
		Selection:      core.RGBA(0xffffff, 0.16),
		Focus:          core.RGBA(0xffffff, 0.45),
		Scrollbar:      core.RGBA(0xffffff, 0.20),
		Colors:         t.Dark.Colors,
	}
	if t.Dark.Colors == nil {
		t.Dark.Colors = map[string]core.Color{}
	}
	for k, v := range map[string]core.Color{
		"inset":       core.RGBA(0xffffff, 0.04),
		"raised":      colorCardElevated,
		"field":       core.RGBA(0xffffff, 0.045),
		"fieldBorder": colorBorderGlass,
		"line":        colorDivider,
		"faint":       colorTextMuted,
		"accentFill":  colorAccent,
		"light":       colorTextPrimary,
		"onLight":     colorAccentInk,
		"track":       core.RGBA(0xffffff, 0.18),
		"knob":        core.RGB(0xffffff),
		"code":        colorTextPrimary,
		"info":        colorTextSecondary,
		"down":        colorDanger,
	} {
		t.Dark.SetColor(k, v)
	}
	return t
}

// hairlineDivider renders a quiet 1px horizontal separator.
func hairlineDivider() core.Node {
	return core.View{
		Style: core.Style{
			Height:     core.Pt(1),
			Width:      core.Pct(100),
			Background: colorDivider,
		},
	}
}

// verticalDivider renders a slim 1px vertical separator between toolbar control groups.
func verticalDivider(height core.Points) core.Node {
	return core.View{
		Style: core.Style{
			Width:      core.Pt(1),
			Height:     core.Pt(height),
			Background: core.RGBA(0xffffff, 0.12),
			Margin:     core.Symmetric(0, 4),
		},
	}
}

// infoCard wraps inspector telemetry in a quiet, low-contrast panel.
func infoCard(title string, children ...core.Node) core.Node {
	items := make([]core.Node, 0, len(children)+1)
	items = append(items, core.Text{
		Content: title,
		Style: core.Style{
			Color:      colorTextSecondary,
			FontSize:   12,
			FontWeight: core.FontWeightMedium,
			Margin:     core.Edges{Bottom: 4},
		},
	})
	items = append(items, children...)
	return core.View{
		Style: core.Style{
			Padding:      core.Symmetric(12, 14),
			CornerRadius: radiusRow,
			BorderCurve:  core.BorderCurveContinuous,
			Background:   colorRowIdle,
			BorderColor:  colorBorderSubtle,
			BorderWidth:  1,
			Gap:          7,
		},
		Children: items,
	}
}

// infoCardFunc is a reactive variant of infoCard for instant i18n language switching.
func infoCardFunc(title func() string, children ...core.Node) core.Node {
	items := make([]core.Node, 0, len(children)+1)
	items = append(items, core.Text{
		ContentFunc: title,
		Style: core.Style{
			Color:      colorTextSecondary,
			FontSize:   12,
			FontWeight: core.FontWeightMedium,
			Margin:     core.Edges{Bottom: 4},
		},
	})
	items = append(items, children...)
	return core.View{
		Style: core.Style{
			Padding:      core.Symmetric(12, 14),
			CornerRadius: radiusRow,
			BorderCurve:  core.BorderCurveContinuous,
			Background:   colorRowIdle,
			BorderColor:  colorBorderSubtle,
			BorderWidth:  1,
			Gap:          7,
		},
		Children: items,
	}
}

// kvRowFunc is a reactive variant of kvRow for instant i18n language switching.
func kvRowFunc(testID string, label, value func() string) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            12,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: label,
				Style: core.Style{
					Color:    colorTextMuted,
					FontSize: 12,
				},
			},
			core.Text{
				TestID:      testID,
				ContentFunc: value,
				Style: core.Style{
					Color:       colorTextPrimary,
					FontSize:    12,
					FontWeight:  core.FontWeightMedium,
					FontVariant: core.FontTabularNums,
					TextAlign:   core.TextAlignRight,
					FlexShrink:  core.Shrink(1),
				},
			},
		},
	}
}

// kvRow renders a clean left-label / right-value telemetry row.
func kvRow(testID, label string, value func() string) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            12,
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style: core.Style{
					Color:    colorTextMuted,
					FontSize: 12,
				},
			},
			core.Text{
				TestID:      testID,
				ContentFunc: value,
				Style: core.Style{
					Color:       colorTextPrimary,
					FontSize:    12,
					FontWeight:  core.FontWeightMedium,
					FontVariant: core.FontTabularNums,
					TextAlign:   core.TextAlignRight,
					FlexShrink:  core.Shrink(1),
				},
			},
		},
	}
}

// shortcutChip renders a minimal keyboard keycap badge.
func shortcutChip(keys string) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.Symmetric(2, 6),
			CornerRadius: 5,
			BorderCurve:  core.BorderCurveContinuous,
			Background:   core.RGBA(0xffffff, 0.05),
			BorderColor:  core.RGBA(0xffffff, 0.09),
			BorderWidth:  1,
		},
		Children: []core.Node{
			core.Text{
				Content: keys,
				Style: core.Style{
					Color:      colorTextSecondary,
					FontSize:   10,
					FontWeight: core.FontWeightMedium,
				},
			},
		},
	}
}

// formatPill renders a quiet media format badge (e.g. "MP4", "MKV", "HLS").
func formatPill(label string) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.Symmetric(3, 8),
			CornerRadius: radiusPill,
			BorderCurve:  core.BorderCurveContinuous,
			Background:   core.RGBA(0xffffff, 0.045),
			BorderColor:  core.RGBA(0xffffff, 0.08),
			BorderWidth:  1,
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style: core.Style{
					Color:         colorTextMuted,
					FontSize:      10,
					FontWeight:    core.FontWeightMedium,
					LetterSpacing: 0.3,
				},
			},
		},
	}
}
