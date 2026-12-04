package pattern

import (
	"image"
	"image/color"
	"testing"
)

func TestStipple16(t *testing.T) {
	bounds := image.Rect(-32, -32, 48, 48)
	fg := color.RGBA{R: 128, A: 128}
	bg := color.Transparent
	rows := [16]uint16{0x8001, 0x4000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0002}
	img := NewStipple16(SetStipple16Rows(rows), SetBounds(bounds), SetLineColor(fg), SetSpaceColor(bg))
	if img.Bounds() != bounds {
		t.Fatalf("Bounds() = %v; want %v", img.Bounds(), bounds)
	}
	for _, tc := range []struct {
		x, y int
		on   bool
	}{
		{0, 0, true}, {15, 0, true}, {1, 0, false},
		{1, 1, true}, {0, 1, false}, {14, 15, true},
		{-2, -1, true}, {-1, -1, false}, {-16, -16, true},
		{16, 16, true}, {31, 16, true},
	} {
		want := color.RGBA{}
		if tc.on {
			want = fg
		}
		got := color.RGBAModel.Convert(img.At(tc.x, tc.y))
		if got != want {
			t.Errorf("At(%d, %d) = %v; want %v", tc.x, tc.y, got, want)
		}
	}
	for y := -16; y < 16; y++ {
		for x := -16; x < 16; x++ {
			if img.At(x, y) != img.At(x+16, y) || img.At(x, y) != img.At(x, y+16) {
				t.Fatalf("mask is not periodic at (%d, %d)", x, y)
			}
		}
	}
}

func TestStipple16SolidAndEmpty(t *testing.T) {
	var rows [16]uint16
	empty := NewStipple16(SetStipple16Rows(rows))
	for i := range rows {
		rows[i] = 0xffff
	}
	solid := NewStipple16(SetStipple16Rows(rows))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if _, _, _, a := empty.At(x, y).RGBA(); a != 0 {
				t.Fatalf("empty mask is not transparent at (%d, %d)", x, y)
			}
			if _, _, _, a := solid.At(x, y).RGBA(); a != 0xffff {
				t.Fatalf("solid mask is not opaque at (%d, %d)", x, y)
			}
		}
	}
}
