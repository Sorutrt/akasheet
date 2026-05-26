package filter

import (
	"image/color"
	"testing"
)

func TestMatcherMatchHSVThresholds(t *testing.T) {
	matcher := NewMatcher(color.NRGBA{R: 220, G: 30, B: 30, A: 255}, Thresholds{
		HueDegrees:     18,
		SaturationDiff: 0.25,
		ValueDiff:      0.30,
	})

	if !matcher.Match(color.NRGBA{R: 240, G: 55, B: 65, A: 255}) {
		t.Fatal("expected similar red to match")
	}
	if matcher.Match(color.NRGBA{R: 30, G: 30, B: 220, A: 255}) {
		t.Fatal("expected blue not to match")
	}
}

func TestMatcherBoundaryAndNormalization(t *testing.T) {
	matcher := NewMatcher(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, Thresholds{
		HueDegrees:     -1,
		SaturationDiff: 2,
		ValueDiff:      2,
	})

	if !matcher.Match(color.NRGBA{R: 250, G: 0, B: 0, A: 255}) {
		t.Fatal("expected exact hue to match after normalization")
	}
	if matcher.Match(color.NRGBA{R: 255, G: 255, B: 0, A: 255}) {
		t.Fatal("expected yellow not to match with zero hue tolerance")
	}
}

func TestReplaceColorPreservesAlpha(t *testing.T) {
	white := ReplaceColor(ReplacementWhite, 77)
	if white != (color.NRGBA{R: 255, G: 255, B: 255, A: 77}) {
		t.Fatalf("unexpected white replacement: %#v", white)
	}
	black := ReplaceColor(ReplacementBlack, 88)
	if black != (color.NRGBA{R: 0, G: 0, B: 0, A: 88}) {
		t.Fatalf("unexpected black replacement: %#v", black)
	}
}
