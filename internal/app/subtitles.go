package app

import (
	"image"
	"strings"

	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"

	"anhe/internal/engine"
	"anhe/internal/state"
)

type placedBitmap struct {
	cue    player.Cue
	bitmap player.Bitmap
}

func parseSubtitleColor(hex string) core.Color {
	switch strings.ToLower(strings.TrimSpace(hex)) {
	case "#fde047":
		return core.RGB(0xfde047)
	case "#bae6fd":
		return core.RGB(0xbae6fd)
	case "#e4e4e7":
		return core.RGB(0xe4e4e7)
	default:
		return core.RGB(0xffffff)
	}
}

// textSubtitles renders SRT / WebVTT / ASS text cues with user-configured font size,
// color, background box opacity, shadow radius, and vertical offset.
func textSubtitles(c *engine.Controller) core.Node {
	return core.View{
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			prefs := c.Store.Prefs.Get()
			bottom := core.Points(prefs.SubtitleOffset)
			if c.OSCVisible.Get() && prefs.OSCLayout == state.OSCFloating {
				bottom += 92
			} else if c.OSCVisible.Get() && prefs.OSCLayout == state.OSCBottom {
				bottom += 74
			}
			return core.Style{
				Position:   core.Absolute,
				Left:       core.Pt(36),
				Right:      core.Pt(36),
				Bottom:     core.Pt(bottom),
				AlignItems: core.AlignCenter,
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool {
					for _, cue := range c.Player.Cues() {
						if cue.Text != "" {
							return true
						}
					}
					return false
				},
				Then: func(*core.Scope) core.Node {
					return core.View{
						StyleFunc: func() core.Style {
							bgAlpha := c.Store.Prefs.Get().SubtitleBgOpacity
							if bgAlpha <= 0.01 {
								return core.Style{}
							}
							return core.Style{
								Padding:      core.Symmetric(4, 12),
								CornerRadius: 6,
								BorderCurve:  core.BorderCurveContinuous,
								Background:   core.RGBA(0x000000, bgAlpha),
							}
						},
						Children: []core.Node{
							core.Text{
								TestID: "subtitle-cue",
								ContentFunc: func() string {
									var lines []string
									for _, cue := range c.Player.Cues() {
										if cue.Text != "" {
											lines = append(lines, cue.Text)
										}
									}
									return strings.Join(lines, "\n")
								},
								StyleFunc: func() core.Style {
									prefs := c.Store.Prefs.Get()
									size := prefs.SubtitleFontSize
									if size < 12 {
										size = 24
									}
									shadow := prefs.SubtitleShadow
									if shadow < 0 {
										shadow = 0
									}
									return core.Style{
										Color:              parseSubtitleColor(prefs.SubtitleColor),
										FontSize:           core.Points(size),
										FontWeight:         core.FontWeightMedium,
										LineHeightMultiple: 1.35,
										TextAlign:          core.TextAlignCenter,
										TextShadowColor:    core.RGBA(0x000000, 0.94),
										TextShadowOffset:   core.Point{X: 0, Y: 1},
										TextShadowRadius:   core.Points(shadow),
									}
								},
							},
						},
					}
				},
			},
		},
	}
}

// bitmapSubtitles renders PGS, DVD, DVB and VobSub bitmap cues positioned over the video picture.
func bitmapSubtitles(cx *core.Scope, c *engine.Controller) core.Node {
	box := core.NewSignal(cx, core.Size{})
	return core.View{
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Position: core.Absolute,
			Left:     core.Pt(0),
			Right:    core.Pt(0),
			Top:      core.Pt(0),
			Bottom:   core.Pt(0),
		},
		OnLayout: func(b core.Bounds) { box.Set(b.Size) },
		Children: []core.Node{
			core.Each(
				func() []placedBitmap {
					var out []placedBitmap
					for _, cue := range c.Player.Cues() {
						for _, bm := range cue.Bitmaps {
							out = append(out, placedBitmap{cue: cue, bitmap: bm})
						}
					}
					return out
				},
				func(item placedBitmap) *image.RGBA { return item.bitmap.Image },
				func(_ *core.Scope, item func() placedBitmap, _ func() int) core.Node {
					return core.Image{
						TestID:     "bitmap-cue",
						SourceFunc: func() core.ImageSource { return core.ImageSource{Pixels: item().bitmap.Image} },
						ResizeMode: core.Stretch,
						StyleFunc: func() core.Style {
							it := item()
							r := it.cue.Place(it.bitmap, c.Player.PictureBounds(box.Get(), c.Fit.Get()))
							return core.Style{
								Position: core.Absolute,
								Left:     core.Pt(r.Origin.X),
								Top:      core.Pt(r.Origin.Y),
								Width:    core.Pt(r.Size.Width),
								Height:   core.Pt(r.Size.Height),
							}
						},
						ElementsHidden: true,
					}
				},
			),
		},
	}
}
