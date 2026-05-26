package filter

import (
	"image"
	"image/color"
)

// Apply rewrites pixels that match the sampled color while keeping all others intact.
func Apply(src image.Image, matcher Matcher, mode ReplacementMode) *image.NRGBA {
	bounds := src.Bounds()
	dst := image.NewNRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			if matcher.Match(pixel) {
				dst.SetNRGBA(x, y, ReplaceColor(mode, pixel.A))
				continue
			}
			dst.SetNRGBA(x, y, pixel)
		}
	}

	return dst
}
