package converter

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
)

func flattenOnWhite(src image.Image) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, b, src, b.Min, draw.Over)
	return dst
}

func resizeSquare(src image.Image, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	var r image.Rectangle
	if w > h {
		nh := max(1, size*h/w)
		y := (size - nh) / 2
		r = image.Rect(0, y, size, y+nh)
	} else {
		nw := max(1, size*w/h)
		x := (size - nw) / 2
		r = image.Rect(x, 0, x+nw, size)
	}

	draw.CatmullRom.Scale(dst, r, src, b, draw.Over, nil)
	return dst
}
