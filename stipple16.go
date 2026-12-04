package pattern

import (
	"image"
	"image/color"
)

// Stipple16 repeats a monochrome 16-by-16 bitmap mask on the pixel grid.
// It supports the single-plane fill format described by the GEM/TOS VDI
// documentation (vsf_udpat); it is not an emulation of VDI drawing modes.
// https://aresluna.org/ui-style-guides/GEM%20and%20TOS/The%20documentation%20for%20TOS/vdi_attribute.html
type Stipple16 struct {
	Null
	LineColor
	SpaceColor
	rows [16]uint16
}

var _ image.Image = (*Stipple16)(nil)

// At maps the most significant bit of each row to its leftmost pixel.
// The tile is anchored at (0, 0), independently of the image bounds.
func (p *Stipple16) At(x, y int) color.Color {
	if p.rows[y&15]&(uint16(0x8000)>>uint(x&15)) != 0 {
		return p.LineColor.LineColor
	}
	return p.SpaceColor.SpaceColor
}

// NewStipple16 creates a repeating mask with black foreground and transparent
// background. Its default diamond is an original example, not a historical preset.
func NewStipple16(ops ...func(any)) image.Image {
	p := &Stipple16{
		Null:       Null{bounds: image.Rect(0, 0, 255, 255)},
		LineColor:  LineColor{LineColor: color.Black},
		SpaceColor: SpaceColor{SpaceColor: color.Transparent},
		rows:       [16]uint16{
			0x0100, 0x0280, 0x0440, 0x0820,
			0x1010, 0x2008, 0x4004, 0x8002,
			0x4004, 0x2008, 0x1010, 0x0820,
			0x0440, 0x0280, 0x0100, 0x0000,
		},
	}
	for _, op := range ops {
		op(p)
	}
	return p
}

// SetStipple16Rows replaces all sixteen rows of the mask. A set bit selects
// the foreground (line) color; an unset bit selects the background (space) color.
func SetStipple16Rows(rows [16]uint16) func(any) {
	return func(a any) {
		if p, ok := a.(*Stipple16); ok {
			p.rows = rows
		}
	}
}
