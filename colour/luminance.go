package colour

import (
	"image/color" //nolint:misspell
	"math"
)

// RelativeLuminance returns the relative luminance of the given colour. This
// is a value between 0 and 1 with black having a relative luminance of 0.0.
// and white having 1.0. The RGB colours are adjusted to match human
// perception using the BT.709 values. This uses the IEC standard for sRGB
// and uses the threshold of 0.04045 not the earlier value of 0.03928 which
// was from an early draft.
func RelativeLuminance(rgb color.RGBA) float64 { //nolint:misspell
	r := float64(rgb.R) / math.MaxUint8
	g := float64(rgb.G) / math.MaxUint8
	b := float64(rgb.B) / math.MaxUint8

	ri := SRGBIntensity(r)
	gi := SRGBIntensity(g)
	bi := SRGBIntensity(b)

	return ri*wtRedBT709 +
		gi*wtGreenBT709 +
		bi*wtBlueBT709
}

// SRGBIntensity returns the sRGB intensity for the given colour
// component. Note that it uses a threshold of 0.04045 (which is correct) not
// the 0.03928 given in WCAG 2.x.
func SRGBIntensity(c float64) float64 {
	const (
		threshold = 0.04045
		divisor   = 12.92
		bump      = 0.055
		exp       = 2.4
	)

	if c <= threshold {
		return c / divisor
	}

	c = (c + bump) / (1 + bump)

	return math.Pow(c, exp)
}
