package app

import (
	"github.com/nsgo-dev/nsgo/core"

	"anhe/internal/engine"
	"anhe/internal/state"
)

// videoTransformStyle builds real-time geometry (rotation, mirror, aspect override)
// and color filter styles (brightness, contrast, saturation, hue) for the video layer.
func videoTransformStyle(c *engine.Controller) core.Style {
	s := core.Style{
		FlexGrow:   1,
		FlexShrink: core.Shrink(1),
		Width:      core.Pct(100),
		Height:     core.Pct(100),
	}

	// Aspect ratio override
	switch c.AspectRatio.Get() {
	case state.Aspect16x9:
		s.AspectRatio = 16.0 / 9.0
		s.FlexGrow = 0
		s.Width = core.Pct(100)
		s.Height = core.Length{}
		s.MaxHeight = core.Pct(100)
	case state.Aspect4x3:
		s.AspectRatio = 4.0 / 3.0
		s.FlexGrow = 0
		s.Width = core.Length{}
		s.Height = core.Pct(100)
		s.MaxWidth = core.Pct(100)
	case state.Aspect21x9:
		s.AspectRatio = 21.0 / 9.0
		s.FlexGrow = 0
		s.Width = core.Pct(100)
		s.Height = core.Length{}
		s.MaxHeight = core.Pct(100)
	case state.Aspect1x1:
		s.AspectRatio = 1.0
		s.FlexGrow = 0
		s.Width = core.Length{}
		s.Height = core.Pct(100)
		s.MaxWidth = core.Pct(100)
	}

	// Rotation & mirror transform
	rot := float32(c.Rotation.Get())
	sx := float32(1)
	sy := float32(1)
	if c.FlipH.Get() {
		sx = -1
	}
	if c.FlipV.Get() {
		sy = -1
	}
	if rot != 0 || sx != 1 || sy != 1 {
		s.Transform = core.Transform{
			Rotate: rot,
			ScaleX: sx,
			ScaleY: sy,
		}
	}

	// Color adjustment filters
	var filters []core.Filter
	if b := c.Brightness.Get(); b != 1.0 {
		filters = append(filters, core.Brightness(b))
	}
	if ct := c.Contrast.Get(); ct != 1.0 {
		filters = append(filters, core.Contrast(ct))
	}
	if sat := c.Saturation.Get(); sat != 1.0 {
		filters = append(filters, core.Saturate(sat))
	}
	if hue := c.Hue.Get(); hue != 0.0 {
		filters = append(filters, core.HueRotate(hue))
	}
	if len(filters) > 0 {
		s.Filters = filters
	}

	return s
}
