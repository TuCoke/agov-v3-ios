//go:build android

// Package dotocr finds fixed-size, labeled bitmap templates in screenshots.
package dotocr

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"gomaton.dev/sdk/files"
)

type glyph struct {
	Text  string   `json:"text"`
	Rows  []string `json:"rows"`
	Color string   `json:"color,omitempty"`
}

// Dictionary is a collection of templates sharing one binarization threshold.
type Dictionary struct {
	packed    *dictionary
	Version   int     `json:"version"`
	Threshold int     `json:"threshold"`
	Light     bool    `json:"light"`
	Glyphs    []glyph `json:"glyphs"`
}

// Load reads fonts.txt from an RC archive in the deployed resources directory.
func Load(relativePath string) (*Dictionary, error) {
	if relativePath == "" || !filepath.IsLocal(relativePath) {
		return nil, fmt.Errorf("dotocr: expected a relative resource path")
	}
	if !strings.EqualFold(filepath.Ext(relativePath), ".rc") {
		return nil, fmt.Errorf("dotocr: expected a .rc dictionary")
	}
	data, err := files.ReadRC(relativePath, "fonts.txt")
	if err != nil {
		return nil, err
	}
	return parseDictionary(data)
}

func parseDictionary(data []byte) (*Dictionary, error) {
	trimmed := strings.TrimSpace(string(data))
	if !strings.HasPrefix(trimmed, "{") {
		packed := parsePackedDictionary(trimmed)
		if packed == nil || len(packed.glyphs) == 0 {
			return nil, fmt.Errorf("dotocr: invalid packed dictionary")
		}
		return &Dictionary{packed: packed}, nil
	}
	d := new(Dictionary)
	if err := json.Unmarshal(data, d); err != nil {
		return nil, err
	}
	if d.Version != 1 || d.Threshold < 1 || d.Threshold > 254 || len(d.Glyphs) > 128 {
		return nil, fmt.Errorf("dotocr: invalid dictionary header")
	}
	for _, g := range d.Glyphs {
		if strings.TrimSpace(g.Text) == "" || len(g.Rows) == 0 || len(g.Rows) > 128 || len(g.Rows[0]) == 0 || len(g.Rows[0]) > 128 {
			return nil, fmt.Errorf("dotocr: invalid template %q", g.Text)
		}
		if g.Color != "" && len(parseInkColors(g.Color)) == 0 {
			return nil, fmt.Errorf("dotocr: invalid foreground color for %q", g.Text)
		}
		foreground, background := false, false
		for _, row := range g.Rows {
			if len(row) != len(g.Rows[0]) || strings.Trim(row, "01") != "" {
				return nil, fmt.Errorf("dotocr: invalid bitmap for %q", g.Text)
			}
			foreground = foreground || strings.Contains(row, "1")
			background = background || strings.Contains(row, "0")
		}
		if !foreground || !background {
			return nil, fmt.Errorf("dotocr: template %q needs foreground and background pixels", g.Text)
		}
	}
	return d, nil
}

// FindStrFromImage locates the best matching fixed-size template, in image coordinates.
func (d *Dictionary) FindStrFromImage(img *image.NRGBA, text string, similarity float64) (int, int) {
	if d != nil && d.packed != nil {
		return findStr(img, 0, 0, text, "auto", float32(similarity), d.packed)
	}

	if d == nil || img == nil || img.Bounds().Empty() || math.IsNaN(similarity) || similarity <= 0 || similarity > 1 {
		return -1, -1
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	bits := make([]byte, w*h)
	var activeColor string
	ready := false
	bestX, bestY, best := -1, -1, similarity
	for _, g := range d.Glyphs {
		if g.Text != text {
			continue
		}
		if !ready || activeColor != g.Color {
			d.binarize(img, bits, parseInkColors(g.Color))
			ready, activeColor = true, g.Color
		}
		gw, gh := len(g.Rows[0]), len(g.Rows)
		ink := 0
		for _, row := range g.Rows {
			ink += strings.Count(row, "1")
		}
		paper := gw*gh - ink
		for y := 0; y <= h-gh; y++ {
			for x := 0; x <= w-gw; x++ {
				missInk, missPaper := 0, 0
				inkLimit, paperLimit := int((1-best)*float64(ink)+1e-9), int((1-best)*float64(paper)+1e-9)
				for dy, row := range g.Rows {
					for dx := 0; dx < gw; dx++ {
						if row[dx] != bits[(y+dy)*w+x+dx] {
							if row[dx] == '1' {
								missInk++
							} else {
								missPaper++
							}
							if missInk > inkLimit || missPaper > paperLimit {
								break
							}
						}
					}
					if missInk > inkLimit || missPaper > paperLimit {
						break
					}
				}
				if missInk > inkLimit || missPaper > paperLimit {
					continue
				}
				score := 1 - max(float64(missInk)/float64(ink), float64(missPaper)/float64(paper))
				if score == 1 {
					return x + b.Min.X, y + b.Min.Y
				}
				if bestX < 0 || score > best {
					bestX, bestY, best = x+b.Min.X, y+b.Min.Y, score
				}
			}
		}
	}
	return bestX, bestY
}

type inkColor struct{ rgb, tolerance uint32 }

func parseInkColors(text string) []inkColor {
	if text == "" {
		return nil
	}
	var result []inkColor
	for _, value := range strings.Split(text, "|") {
		base, tolerance, hasTolerance := strings.Cut(strings.TrimSpace(value), "-")
		if !hasTolerance {
			tolerance = "0a0a0a"
		}
		base, tolerance = strings.TrimPrefix(base, "#"), strings.TrimPrefix(tolerance, "#")
		if len(base) != 6 || len(tolerance) != 6 {
			return nil
		}
		rgb, err := strconv.ParseUint(base, 16, 24)
		offset, offsetErr := strconv.ParseUint(tolerance, 16, 24)
		if err != nil || offsetErr != nil {
			return nil
		}
		result = append(result, inkColor{uint32(rgb), uint32(offset)})
	}
	return result
}

func (d *Dictionary) binarize(img *image.NRGBA, bits []byte, colors []inkColor) {
	b := img.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			p := img.NRGBAAt(x+b.Min.X, y+b.Min.Y)
			ink := false
			if p.A != 0 {
				if len(colors) == 0 {
					light := (299*int(p.R)+587*int(p.G)+114*int(p.B))/1000 >= d.Threshold
					ink = light == d.Light
				} else {
					for _, rule := range colors {
						if within(p.R, rule, 16) && within(p.G, rule, 8) && within(p.B, rule, 0) {
							ink = true
							break
						}
					}
				}
			}
			bits[y*b.Dx()+x] = '0'
			if ink {
				bits[y*b.Dx()+x] = '1'
			}
		}
	}
}

func within(value uint8, rule inkColor, shift uint) bool {
	delta := int(value) - int((rule.rgb>>shift)&255)
	tolerance := int((rule.tolerance >> shift) & 255)
	return delta >= -tolerance && delta <= tolerance
}
