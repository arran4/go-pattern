package pattern

import (
	"image"
	"image/color"
)

var Stipple16OutputFilename = "stipple16.png"
var Stipple16ZoomLevels = []int{4}

// ExampleNewStipple16 demonstrates a custom monochrome tiled fill inspired by
// GEM/TOS VDI user-defined fill patterns (section 7.4.6.19).
// https://aresluna.org/ui-style-guides/GEM%20and%20TOS/The%20documentation%20for%20TOS/vdi_attribute.html
// The diamond is an original illustration, not an indexed GEM preset.
func ExampleNewStipple16() image.Image {
	return NewStipple16(
		SetLineColor(color.Black),
		SetSpaceColor(color.White),
	)
}

func GenerateStipple16(b image.Rectangle) image.Image {
	return NewStipple16(
		SetBounds(b),
		SetLineColor(color.Black),
		SetSpaceColor(color.White),
	)
}

func init() {
	RegisterGenerator("Stipple16", GenerateStipple16)
}
