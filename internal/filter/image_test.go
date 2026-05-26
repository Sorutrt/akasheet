package filter

import (
	"image"
	"image/color"
	"testing"
)

func TestApplyReplacesOnlyMatchingPixels(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	src.SetNRGBA(0, 0, color.NRGBA{R: 230, G: 30, B: 30, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{R: 20, G: 30, B: 230, A: 255})
	src.SetNRGBA(0, 1, color.NRGBA{R: 240, G: 50, B: 50, A: 128})
	src.SetNRGBA(1, 1, color.NRGBA{R: 50, G: 50, B: 50, A: 255})

	dst := Apply(src, NewMatcher(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, Thresholds{
		HueDegrees:     20,
		SaturationDiff: 0.35,
		ValueDiff:      0.4,
	}), ReplacementWhite)

	if got := dst.NRGBAAt(0, 0); got != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("unexpected replacement at 0,0: %#v", got)
	}
	if got := dst.NRGBAAt(0, 1); got != (color.NRGBA{R: 255, G: 255, B: 255, A: 128}) {
		t.Fatalf("unexpected replacement at 0,1: %#v", got)
	}
	if got := dst.NRGBAAt(1, 0); got != src.NRGBAAt(1, 0) {
		t.Fatalf("expected non-match to stay unchanged: %#v", got)
	}
}

func TestApplyThresholdExtremes(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 1, 2))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	src.SetNRGBA(0, 1, color.NRGBA{R: 0, G: 255, B: 0, A: 255})

	none := Apply(src, NewMatcher(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, Thresholds{}), ReplacementBlack)
	if got := none.NRGBAAt(0, 1); got != src.NRGBAAt(0, 1) {
		t.Fatalf("expected green to stay when thresholds are zero: %#v", got)
	}

	all := Apply(src, NewMatcher(color.NRGBA{R: 255, G: 0, B: 0, A: 255}, Thresholds{
		HueDegrees:     180,
		SaturationDiff: 1,
		ValueDiff:      1,
	}), ReplacementBlack)
	if got := all.NRGBAAt(0, 1); got != (color.NRGBA{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("expected green to be replaced with wide thresholds: %#v", got)
	}
}
