// Command genicons generates the PWA icons in web/.
//
// Run from the repo root: go run ./tools/genicons
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

var (
	bg    = color.RGBA{0x0a, 0x0a, 0x0c, 0xff}
	check = color.RGBA{0x7e, 0xe7, 0x87, 0xff}
)

func main() {
	write("web/icon-512.png", 512, 0)
	write("web/icon-192.png", 192, 0)
	write("web/icon-180.png", 180, 0) // apple-touch-icon
	write("web/icon-maskable-512.png", 512, 512/8)
}

func write(path string, size, pad int) {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	roundedRect(img, 0, 0, float64(size-1), float64(size-1), float64(size)/5, bg)

	// Checkmark polyline, scaled into [pad, size-pad].
	pts := [][2]float64{{0.26, 0.54}, {0.44, 0.70}, {0.75, 0.33}}
	width := float64(size) * 0.10
	scale := func(c float64) float64 {
		return float64(pad) + c*float64(size-2*pad)
	}
	for i := 0; i < len(pts)-1; i++ {
		p1, p2 := pts[i], pts[i+1]
		dx := p2[0] - p1[0]
		dy := p2[1] - p1[1]
		steps := int(math.Hypot(dx, dy) * float64(size))
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			filledCircle(img, scale(p1[0]+dx*t), scale(p1[1]+dy*t), width/2, check)
		}
	}

	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", path)
}

func roundedRect(img *image.RGBA, x0, y0, x1, y1, r float64, c color.RGBA) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			cx := math.Max(x0+r, math.Min(float64(x), x1-r))
			cy := math.Max(y0+r, math.Min(float64(y), y1-r))
			if (float64(x)-cx)*(float64(x)-cx)+(float64(y)-cy)*(float64(y)-cy) <= r*r {
				img.Set(int(x), int(y), c)
			}
		}
	}
}

func filledCircle(img *image.RGBA, cx, cy, r float64, c color.RGBA) {
	for dy := -int(r); dy <= int(r); dy++ {
		for dx := -int(r); dx <= int(r); dx++ {
			if float64(dx*dx+dy*dy) > r*r {
				continue
			}
			x, y := int(cx)+dx, int(cy)+dy
			if image.Pt(x, y).In(img.Rect) {
				img.Set(x, y, c)
			}
		}
	}
}
