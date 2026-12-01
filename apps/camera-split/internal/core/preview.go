package core

import "image"

// YUYVToRGBA uses limited-range BT.601 for display; capture buffers are unchanged.
func YUYVToRGBA(f Frame) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.Width, f.Height))
	if f.Width <= 0 || f.Width%2 != 0 || len(f.Data) != f.Width*f.Height*2 {
		return img
	}
	clip := func(v int) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}
	for i, j := 0, 0; i < len(f.Data); i, j = i+4, j+8 {
		d, e := int(f.Data[i+1])-128, int(f.Data[i+3])-128
		for k := 0; k < 2; k++ {
			c := int(f.Data[i+k*2]) - 16
			if c < 0 {
				c = 0
			}
			o := j + k*4
			img.Pix[o] = clip((298*c + 409*e + 128) >> 8)
			img.Pix[o+1] = clip((298*c - 100*d - 208*e + 128) >> 8)
			img.Pix[o+2] = clip((298*c + 516*d + 128) >> 8)
			img.Pix[o+3] = 255
		}
	}
	return img
}
