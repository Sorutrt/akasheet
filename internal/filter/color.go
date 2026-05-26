package filter

import (
	"image/color"
	"math"
)

// ReplacementMode controls how matching pixels are rewritten.
type ReplacementMode string

const (
	ReplacementWhite ReplacementMode = "white"
	ReplacementBlack ReplacementMode = "black"
)

// Thresholds describe how close a color must be to match the sampled target.
type Thresholds struct {
	HueDegrees     float64
	SaturationDiff float64
	ValueDiff      float64
}

// Matcher checks whether a pixel should be replaced.
type Matcher struct {
	target     hsv
	thresholds Thresholds
}

type hsv struct {
	h float64
	s float64
	v float64
}

// NewMatcher builds a matcher around a sampled color and thresholds.
func NewMatcher(sample color.Color, thresholds Thresholds) Matcher {
	return Matcher{
		target:     rgbToHSV(sample),
		thresholds: thresholds.Normalize(),
	}
}

// Normalize returns defensive defaults for thresholds.
func (t Thresholds) Normalize() Thresholds {
	if t.HueDegrees < 0 {
		t.HueDegrees = 0
	}
	if t.SaturationDiff < 0 {
		t.SaturationDiff = 0
	}
	if t.ValueDiff < 0 {
		t.ValueDiff = 0
	}
	if t.HueDegrees > 180 {
		t.HueDegrees = 180
	}
	if t.SaturationDiff > 1 {
		t.SaturationDiff = 1
	}
	if t.ValueDiff > 1 {
		t.ValueDiff = 1
	}
	return t
}

// Match reports whether the provided color falls within the configured thresholds.
func (m Matcher) Match(c color.Color) bool {
	value := rgbToHSV(c)
	return hueDistance(m.target.h, value.h) <= m.thresholds.HueDegrees &&
		math.Abs(m.target.s-value.s) <= m.thresholds.SaturationDiff &&
		math.Abs(m.target.v-value.v) <= m.thresholds.ValueDiff
}

// ReplaceColor returns the configured replacement color while preserving alpha.
func ReplaceColor(mode ReplacementMode, alpha uint8) color.NRGBA {
	switch mode {
	case ReplacementBlack:
		return color.NRGBA{R: 0, G: 0, B: 0, A: alpha}
	default:
		return color.NRGBA{R: 255, G: 255, B: 255, A: alpha}
	}
}

func rgbToHSV(c color.Color) hsv {
	nrgba := color.NRGBAModel.Convert(c).(color.NRGBA)
	r := float64(nrgba.R) / 255
	g := float64(nrgba.G) / 255
	b := float64(nrgba.B) / 255

	maxv := math.Max(r, math.Max(g, b))
	minv := math.Min(r, math.Min(g, b))
	delta := maxv - minv

	var h float64
	switch {
	case delta == 0:
		h = 0
	case maxv == r:
		h = 60 * math.Mod((g-b)/delta, 6)
	case maxv == g:
		h = 60 * (((b - r) / delta) + 2)
	default:
		h = 60 * (((r - g) / delta) + 4)
	}
	if h < 0 {
		h += 360
	}

	s := 0.0
	if maxv > 0 {
		s = delta / maxv
	}

	return hsv{h: h, s: s, v: maxv}
}

func hueDistance(a, b float64) float64 {
	diff := math.Abs(a - b)
	if diff > 180 {
		return 360 - diff
	}
	return diff
}
