package main

import "image/color"

// RGB is a linear-ish color in 0..1 floats, convenient for blending.
type RGB struct{ R, G, B float64 }

func rgb(r, g, b uint8) RGB {
	return RGB{float64(r) / 255, float64(g) / 255, float64(b) / 255}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// lerp blends from c toward o by t (0..1).
func (c RGB) lerp(o RGB, t float64) RGB {
	t = clamp01(t)
	return RGB{
		R: c.R + (o.R-c.R)*t,
		G: c.G + (o.G-c.G)*t,
		B: c.B + (o.B-c.B)*t,
	}
}

func (c RGB) nrgba() color.NRGBA {
	return color.NRGBA{
		R: uint8(clamp01(c.R) * 255),
		G: uint8(clamp01(c.G) * 255),
		B: uint8(clamp01(c.B) * 255),
		A: 255,
	}
}

// "Embers on cold glass" palette.
var (
	colBGStart = rgb(0x14, 0x18, 0x28) // deep indigo-blue — alive, intimate
	colBGEnd   = rgb(0x20, 0x21, 0x24) // drained grey-black at the end
	colYou     = rgb(0xF2, 0xA6, 0x5A) // soft amber — warmth, longing
	colThem    = rgb(0xB4, 0x97, 0xE0) // soft lilac-purple — distance, but wistful
	colLost    = rgb(0x4A, 0x51, 0x59) // muted slate — the silence both fade toward
)

// speakerColor returns the base color for a speaker, blended toward the lost
// grey by decay (0 = vivid, 1 = fully gone).
func speakerColor(s Speaker, decay float64) RGB {
	var base RGB
	switch s {
	case You:
		base = colYou
	case Them:
		base = colThem
	default:
		base = colLost
	}
	return base.lerp(colLost, decay)
}
