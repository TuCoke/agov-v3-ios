//go:build android

package dotocr

import (
	"encoding/base64"
	"encoding/json"
	"gomaton.dev/sdk/internal/displayid"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/resource"
)

var dictionaries sync.Map
var nextDictionary atomic.Int64

func SetDict(content string) int {
	if len(content) == 0 || len(content) > 1<<20 {
		return -1
	}
	dictionary, err := parseDictionary([]byte(content))
	if err != nil || (dictionary.packed == nil && len(dictionary.Glyphs) == 0) {
		return -1
	}
	id := int(nextDictionary.Add(1))
	if id <= 0 {
		return -1
	}
	dictionaries.Store(id, dictionary)
	return id
}

// SetDictFromResource loads a point-matrix dictionary entry from resources/agov.rc.
func SetDictFromResource(filename string) int {
	if filename == "" {
		filename = "fonts.txt"
	}
	if path.Base(filename) != filename || strings.Contains(filename, `\`) {
		return -1
	}
	data, err := files.ReadRC("agov.rc", filename)
	if err == nil {
		return SetDict(string(data))
	}
	if os.IsNotExist(err) {
		if content, ok := resource.Text(filename); ok {
			return SetDict(content)
		}
	}
	return -1
}

func dictionaryFor(id int, threshold string) *Dictionary {
	raw, ok := dictionaries.Load(id)
	if !ok {
		return nil
	}
	d := raw.(*Dictionary)
	if d.packed != nil || threshold == "" {
		return d
	}
	if len(parseInkColors(threshold)) == 0 {
		return nil
	}
	copyOf := *d
	copyOf.Glyphs = append([]glyph(nil), d.Glyphs...)
	for i := range copyOf.Glyphs {
		copyOf.Glyphs[i].Color = threshold
	}
	return &copyOf
}

func FindStr(x1, y1, x2, y2 int, text, threshold string, sim float32, dictHandle int, displayIDs ...int) (int, int) {
	displayId := displayid.First(displayIDs)
	img := images.CaptureScreen(x1, y1, x2, y2, displayId)
	x, y := FindStrFromImage(img, text, threshold, sim, dictHandle)
	if x >= 0 {
		return x + max(x1, 0), y + max(y1, 0)
	}
	return -1, -1
}
func FindStrFromImage(img *image.NRGBA, text, threshold string, sim float32, dictHandle int) (int, int) {
	d := dictionaryFor(dictHandle, threshold)
	if d != nil && d.packed != nil {
		return findStr(img, 0, 0, text, threshold, sim, d.packed)
	}
	return d.FindStrFromImage(img, text, float64(sim))
}
func FindStrFromBase64(b64, text, threshold string, sim float32, dictHandle int) (int, int) {
	return FindStrFromImage(decode64(b64), text, threshold, sim, dictHandle)
}
func FindStrFromPath(path, text, threshold string, sim float32, dictHandle int) (int, int) {
	return FindStrFromImage(decodePath(path), text, threshold, sim, dictHandle)
}
func decode64(s string) *image.NRGBA {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil
	}
	return images.Decode(data)
}
func decodePath(path string) *image.NRGBA {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	if n, ok := img.(*image.NRGBA); ok {
		return n
	}
	dst := image.NewNRGBA(img.Bounds())
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	return dst
}

func Ocr(x1, y1, x2, y2 int, threshold string, sim float32, asJSON bool, dictHandle int, displayIDs ...int) string {
	displayId := displayid.First(displayIDs)
	img := images.CaptureScreen(x1, y1, x2, y2, displayId)
	return outputOCR(dictionaryFor(dictHandle, threshold), threshold, img, float64(sim), asJSON, image.Pt(max(x1, 0), max(y1, 0)))
}
func OcrFromImage(img *image.NRGBA, threshold string, sim float32, asJSON bool, dictHandle int) string {
	return outputOCR(dictionaryFor(dictHandle, threshold), threshold, img, float64(sim), asJSON, image.Point{})
}
func OcrFromBase64(b64, threshold string, sim float32, asJSON bool, dictHandle int) string {
	return OcrFromImage(decode64(b64), threshold, sim, asJSON, dictHandle)
}
func OcrFromPath(path, threshold string, sim float32, asJSON bool, dictHandle int) string {
	return OcrFromImage(decodePath(path), threshold, sim, asJSON, dictHandle)
}

type recognition struct {
	Text   string  `json:"text"`
	X      int     `json:"x"`
	Y      int     `json:"y"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Score  float64 `json:"score"`
}

func outputOCR(d *Dictionary, threshold string, img *image.NRGBA, sim float64, asJSON bool, offset image.Point) string {
	if d == nil || img == nil || img.Bounds().Empty() || math.IsNaN(sim) || sim <= 0 || sim > 1 {
		return ""
	}
	if d.packed != nil {
		return ocr(img, offset.X, offset.Y, threshold, float32(sim), asJSON, d.packed)
	}
	// Read in scan order. A cell occupied by a matching template is consumed
	// once; among templates anchored to the same point use the closest match.
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	bitmaps := map[string][]byte{}
	type prepared struct {
		glyph
		ink, paper int
		bits       []byte
	}
	templates := make([]prepared, 0, len(d.Glyphs))
	for _, g := range d.Glyphs {
		bits := bitmaps[g.Color]
		if bits == nil {
			bits = make([]byte, w*h)
			d.binarize(img, bits, parseInkColors(g.Color))
			bitmaps[g.Color] = bits
		}
		ink := 0
		for _, row := range g.Rows {
			ink += strings.Count(row, "1")
		}
		templates = append(templates, prepared{g, ink, len(g.Rows)*len(g.Rows[0]) - ink, bits})
	}
	results := []recognition{}
	occupied := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if occupied[y*w+x] {
				continue
			}
			var best recognition
			for _, g := range templates {
				gw, gh := len(g.Rows[0]), len(g.Rows)
				if x+gw > w || y+gh > h {
					continue
				}
				missInk, missPaper := 0, 0
				maxInk, maxPaper := int((1-sim)*float64(g.ink)+1e-9), int((1-sim)*float64(g.paper)+1e-9)
				match := true
			scan:
				for j, row := range g.Rows {
					for i := 0; i < gw; i++ {
						pos := (y+j)*w + x + i
						if occupied[pos] {
							match = false
							break scan
						}
						if row[i] != g.bits[pos] {
							if row[i] == '1' {
								missInk++
							} else {
								missPaper++
							}
						}
						if missInk > maxInk || missPaper > maxPaper {
							match = false
							break scan
						}
					}
				}
				if !match {
					continue
				}
				score := 1 - max(float64(missInk)/float64(g.ink), float64(missPaper)/float64(g.paper))
				if best.Width == 0 || score > best.Score || (score == best.Score && gw*gh > best.Width*best.Height) {
					best = recognition{g.Text, x + b.Min.X + offset.X, y + b.Min.Y + offset.Y, gw, gh, score}
				}
			}
			if best.Width == 0 {
				continue
			}
			results = append(results, best)
			for j := 0; j < best.Height; j++ {
				for i := 0; i < best.Width; i++ {
					occupied[(y+j)*w+x+i] = true
				}
			}
		}
	}
	if asJSON {
		data, _ := json.Marshal(results)
		return string(data)
	}
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Y != results[j].Y {
			return results[i].Y < results[j].Y
		}
		return results[i].X < results[j].X
	})
	var s strings.Builder
	for _, result := range results {
		s.WriteString(result.Text)
	}
	return s.String()
}
