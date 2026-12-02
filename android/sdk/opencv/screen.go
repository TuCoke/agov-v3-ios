//go:build android

package opencv

import (
	"image"
	"math"
	"path/filepath"

	"gomaton.dev/sdk/images"
	_ "gomaton.dev/sdk/internal/bmp"
	"gomaton.dev/sdk/resource"
)

// FindImage searches the selected display and returns a template's top-left pixel.
func FindImage(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	points := screenMatches(x1, y1, x2, y2, template, isGray, isTransparent, sim, displayId, true)
	if len(points) == 0 {
		return -1, -1
	}
	return points[0].X, points[0].Y
}

func FindImageAll(x1, y1, x2, y2 int, template *[]byte, isGray, isTransparent bool, sim float32, displayId int) []images.Point {
	return screenMatches(x1, y1, x2, y2, template, isGray, isTransparent, sim, displayId, false)
}

func screenMatches(x1, y1, x2, y2 int, template *[]byte, gray, transparent bool, sim float32, displayId int, first bool) []images.Point {
	if template == nil {
		return nil
	}
	img := images.CaptureScreen(x1, y1, x2, y2, displayId)
	if img == nil {
		return nil
	}
	return templateMatches(img, images.Decode(*template), gray, transparent, sim, image.Pt(max(0, x1), max(0, y1)), first)
}

func FindImageFromResource(x1, y1, x2, y2 int, name string, isGray, isTransparent bool, sim float32, displayId int) (int, int) {
	if !filepath.IsLocal(name) {
		return -1, -1
	}
	names := []string{name}
	if filepath.Ext(name) == "" {
		names = []string{name + ".png", name + ".bmp"}
	}
	var template []byte
	for _, candidate := range names {
		for _, path := range []string{candidate, filepath.Join("assets", candidate)} {
			data := resource.Image(path)
			if data == nil {
				continue
			}
			if template != nil {
				return -1, -1
			}
			template = *data
			break
		}
	}
	if len(template) == 0 {
		return -1, -1
	}
	return FindImage(x1, y1, x2, y2, &template, isGray, isTransparent, sim, displayId)
}

type sample struct{ x, y, r, g, b int }

func luminance(r, g, b int) int { return (299*r + 587*g + 114*b) / 1000 }

// Compare active pixels only. A color key is evaluated on original RGB before grayscale conversion.
func templateMatches(img, tpl *image.NRGBA, gray, transparent bool, sim float32, offset image.Point, first bool) []images.Point {
	if img == nil || tpl == nil || sim < 0.1 || sim > 1 || math.IsNaN(float64(sim)) {
		return nil
	}
	t := tpl.Bounds()
	b := img.Bounds()
	if t.Empty() || t.Dx() > b.Dx() || t.Dy() > b.Dy() {
		return nil
	}
	key := tpl.NRGBAAt(t.Min.X, t.Min.Y)
	var samples []sample
	for y := 0; y < t.Dy(); y++ {
		for x := 0; x < t.Dx(); x++ {
			c := tpl.NRGBAAt(t.Min.X+x, t.Min.Y+y)
			if transparent && c.R == key.R && c.G == key.G && c.B == key.B {
				continue
			}
			p := sample{x, y, int(c.R), int(c.G), int(c.B)}
			if gray {
				p.r = luminance(p.r, p.g, p.b)
			}
			samples = append(samples, p)
		}
	}
	if len(samples) == 0 {
		return nil
	}
	tolerance := int(math.Round(255 * (1 - float64(sim))))
	var points []images.Point
	for y := 0; y <= b.Dy()-t.Dy(); y++ {
	nextCandidate:
		for x := 0; x <= b.Dx()-t.Dx(); x++ {
			for _, p := range samples {
				i := (y+p.y)*img.Stride + (x+p.x)*4
				r, g, blue := int(img.Pix[i]), int(img.Pix[i+1]), int(img.Pix[i+2])
				if gray {
					r = luminance(r, g, blue)
				} else if g < p.g-tolerance || g > p.g+tolerance || blue < p.b-tolerance || blue > p.b+tolerance {
					continue nextCandidate
				}
				if r < p.r-tolerance || r > p.r+tolerance {
					continue nextCandidate
				}
			}
			points = append(points, images.Point{X: x + offset.X, Y: y + offset.Y})
			if first {
				return points
			}
		}
	}
	return points
}
