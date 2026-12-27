package app

import (
	"github.com/nsgo-dev/nsgo/core"

	"anhe/internal/engine"
)

// osdOverlay renders a minimal smoked-glass top-left On-Screen Display pill.
func osdOverlay(c *engine.Controller) core.Node {
	return core.Show{
		When: c.OSDVisible.Get,
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:        "osd",
				PointerEvents: core.PointerEventsNone,
				Style: core.Style{
					Position:        core.Absolute,
					Top:             core.Pt(22),
					Left:            core.Pt(22),
					Padding:         core.Symmetric(7, 15),
					Background:      colorGlassOSD,
					Gradients:       glassSheen,
					GlassEffect:     core.GlassRegular,
					BackdropFilters: glassBlurLight,
					BorderColor:     colorBorderGlass,
					BorderWidth:     1,
					CornerRadius:    radiusPill,
					BorderCurve:     core.BorderCurveContinuous,
					Shadows:         shadowOSD,
				},
				Children: []core.Node{
					core.Text{
						TestID:      "osd-text",
						ContentFunc: c.OSDText.Get,
						Style: core.Style{
							Color:         colorTextPrimary,
							FontSize:      13,
							FontWeight:    core.FontWeightMedium,
							FontVariant:   core.FontTabularNums,
							LetterSpacing: 0.1,
						},
					},
				},
			}
		},
	}
}
