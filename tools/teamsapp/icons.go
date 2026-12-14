package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// The icons are drawn here, so the package has no third-party artwork: four
// rounded tiles, like a word game's, in the theme's colors (web/css/theme.css).
var (
	bg     = color.NRGBA{0x0b, 0x12, 0x20, 0xff} // --color-bg
	blue   = color.NRGBA{0x3b, 0x82, 0xf6, 0xff} // --color-blue
	green  = color.NRGBA{0x4c, 0xbb, 0x17, 0xff} // --color-green
	orange = color.NRGBA{0xff, 0x8a, 0x1f, 0xff} // --color-orange
	purple = color.NRGBA{0xa8, 0x55, 0xf7, 0xff} // --color-purple
	white  = color.NRGBA{0xff, 0xff, 0xff, 0xff}
)

// colorIcon is the 192x192 full-color icon: tiles on the dark background.
func colorIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 192, 192))
	fillRect(img, img.Bounds(), bg, 0)
	tiles(img, 36, 54, 12, 10, [4]color.NRGBA{blue, green, orange, purple})
	return encode(img)
}

// outlineIcon is the 32x32 outline icon: white tiles on transparency.
func outlineIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	tiles(img, 6, 9, 2, 2, [4]color.NRGBA{white, white, white, white})
	return encode(img)
}

// tiles draws a 2x2 grid of rounded squares of side size, starting at margin.
func tiles(img *image.NRGBA, margin, size, gap, radius int, colors [4]color.NRGBA) {
	for i, c := range colors {
		x := margin + (i%2)*(size+gap)
		y := margin + (i/2)*(size+gap)
		fillRect(img, image.Rect(x, y, x+size, y+size), c, radius)
	}
}

// fillRect fills r with c, leaving out corners outside a radius-r circle.
func fillRect(img *image.NRGBA, r image.Rectangle, c color.NRGBA, radius int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if outsideCorner(x-r.Min.X, y-r.Min.Y, r.Dx(), r.Dy(), radius) {
				continue
			}
			img.SetNRGBA(x, y, c)
		}
	}
}

func outsideCorner(x, y, w, h, radius int) bool {
	if radius == 0 {
		return false
	}
	cx, cy := -1, -1
	switch {
	case x < radius:
		cx = radius
	case x >= w-radius:
		cx = w - radius - 1
	}
	switch {
	case y < radius:
		cy = radius
	case y >= h-radius:
		cy = h - radius - 1
	}
	if cx < 0 || cy < 0 {
		return false
	}
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy > radius*radius
}

func encode(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
