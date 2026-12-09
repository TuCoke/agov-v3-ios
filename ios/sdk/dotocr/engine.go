//go:build ios || android

package dotocr

/*
#include <stdlib.h>
#include "dotocr.h"
*/
import "C"

import (
	"bufio"
	"encoding/hex"
	"image"
	"math"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"
)

type packedGlyph struct {
	name   string
	native C.DotGlyph
}
type dictionary struct {
	glyphs []packedGlyph
	all    []C.DotGlyph
	rows   []uint64
}

var registry struct {
	sync.RWMutex
	entries []*dictionary
}

// A dictionary is immutable after registration. Matching never holds the registry lock.
func lookupDictionary(handle int) (*dictionary, bool) {
	registry.RLock()
	defer registry.RUnlock()
	if handle <= 0 || handle > len(registry.entries) {
		return nil, false
	}
	return registry.entries[handle-1], true
}

func parsePackedDictionary(content string) *dictionary {
	if len(content) == 0 || len(content) > 4000000 || !utf8.ValidString(content) || strings.IndexByte(content, 0) >= 0 {
		return nil
	}
	sc := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(content, "\uFEFF")))
	sc.Buffer(make([]byte, 4096), 4000001)
	d := new(dictionary)
	records := 0
	for sc.Scan() {
		raw := sc.Text()
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.SplitN(line, "$", 6)
		if len(f) < 5 || strings.TrimSpace(f[0]) == "" || f[2] == "" || f[3] == "" {
			return nil
		}
		w, e := strconv.Atoi(f[4])
		if e != nil || w <= 0 || len(f[1]) == 0 || len(f[1])%2 != 0 {
			return nil
		}
		pixels := len(f[1]) / 2 * 8
		if pixels/w < 1 || w*(pixels/w) > 1000000 {
			return nil
		}
		data, e := hex.DecodeString(f[1])
		if e != nil {
			return nil
		}
		records++
		// The old reader inferred height from the last set bit, not the byte padding.
		last := len(data) - 1
		for last >= 0 && data[last] == 0 {
			last--
		}
		if last < 0 {
			continue
		}
		h := (last*8+bits.Len8(data[last])-1)/w + 1
		pitch := (w + 63) / 64
		start := len(d.rows)
		if start > math.MaxInt32-h*pitch {
			return nil
		}
		d.rows = append(d.rows, make([]uint64, h*pitch)...)
		area := 0
		for i, b := range data[:last+1] {
			for b != 0 {
				z := bits.TrailingZeros8(b)
				n := i*8 + z
				x := n % w
				d.rows[start+(n/w)*pitch+x/64] |= uint64(1) << (x % 64)
				area++
				b &= b - 1
			}
		}
		name, _, _ := strings.Cut(raw, "$")
		id := len(d.glyphs)
		d.glyphs = append(d.glyphs, packedGlyph{name, C.DotGlyph{w: C.int(w), h: C.int(h), area: C.int(area), offset: C.int(start), id: C.int(id)}})
	}
	if records == 0 || sc.Err() != nil {
		return nil
	}
	d.all = make([]C.DotGlyph, len(d.glyphs))
	for i, g := range d.glyphs {
		d.all[i] = g.native
	}
	sort.SliceStable(d.all, func(i, j int) bool {
		a, b := d.all[i], d.all[j]
		if a.w != b.w {
			return a.w < b.w
		}
		if a.h != b.h {
			return a.h < b.h
		}
		if a.area != b.area {
			return a.area > b.area
		}
		return d.glyphs[a.id].name < d.glyphs[b.id].name
	})
	return d
}

func registerDictionary(content string) int {
	d := parsePackedDictionary(content)
	if d == nil {
		return -1
	}
	registry.Lock()
	defer registry.Unlock()
	if len(registry.entries) == int(^uint(0)>>1) {
		return -1
	}
	registry.entries = append(registry.entries, d)
	return len(registry.entries)
}

func hexPrefix(s string) uint32 {
	s = strings.TrimLeft(s, " \t\r\n")
	negative := strings.HasPrefix(s, "-")
	if negative || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	k := 0
	for k < len(s) {
		b := s[k]
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F') {
			break
		}
		k++
	}
	n, _ := strconv.ParseUint(s[:k], 16, 32)
	if negative {
		return -uint32(n)
	}
	return uint32(n)
}
func colors(s string) []C.DotColor {
	var list []C.DotColor
	for _, v := range strings.Split(s, "|") {
		if len(v) < 6 {
			continue
		}
		rgb := hexPrefix(v[:6])
		tol := uint32(0x0a0a0a)
		if len(v) > 7 {
			tol = hexPrefix(v[7:])
		}
		bounds := func(shift uint) (C.uint8_t, C.uint8_t) {
			a, b := int(rgb>>shift&255), int(tol>>shift&255)
			return C.uint8_t(max(0, a-b)), C.uint8_t(min(255, a+b))
		}
		lr, hr := bounds(16)
		lg, hg := bounds(8)
		lb, hb := bounds(0)
		list = append(list, C.DotColor{lr: lr, lg: lg, lb: lb, hr: hr, hg: hg, hb: hb})
	}
	return list
}

type hit struct {
	g    *packedGlyph
	x, y int
	sim  float32
}

func (h hit) w() int { return int(h.g.native.w) }
func (h hit) h() int { return int(h.g.native.h) }
func (h hit) overlaps(o hit) bool {
	return h.x < o.x+o.w() && h.x+h.w() > o.x && h.y < o.y+o.h() && h.y+h.h() > o.y
}

func recognize(img *image.NRGBA, startX, startY int, threshold string, sim float32, d *dictionary, target string) [][]hit {
	if img == nil || len(img.Pix) == 0 || threshold == "" || len(d.all) == 0 {
		return nil
	}
	// SubImage retains its parent stride; the final row needs only the visible pixels.
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w <= 0 || h <= 0 || w > math.MaxInt32/4 || h > math.MaxInt32/w || img.Stride < w*4 || len(img.Pix) < w*4 || h-1 > (len(img.Pix)-w*4)/img.Stride {
		return nil
	}
	gs := d.all
	if target != "" {
		gs = nil
		for _, g := range d.all {
			n := d.glyphs[g.id].name
			if strings.Contains(n, target) || strings.Contains(target, n) {
				gs = append(gs, g)
			}
		}
	}
	if len(gs) == 0 {
		return nil
	}
	var cs []C.DotColor
	var auto C.int
	if threshold == "auto" {
		auto = 1
	} else {
		cs = colors(threshold)
		if len(cs) == 0 {
			return nil
		}
	}
	var count C.size_t
	r := C.dot_scan((*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(img.Pix))), C.int(w), C.int(h), C.size_t(img.Stride), unsafe.SliceData(cs), C.int(len(cs)), auto, C.float(sim), unsafe.SliceData(gs), C.int(len(gs)), (*C.uint64_t)(unsafe.Pointer(unsafe.SliceData(d.rows))), &count)
	if r == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(r))
	cands := make([]hit, int(count))
	for i, v := range unsafe.Slice(r, int(count)) {
		cands[i] = hit{&d.glyphs[v.id], int(v.x) + startX, int(v.y) + startY, float32(v.sim)}
	}
	legacyOrder(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if delta := a.sim - b.sim; delta > 0.000001 || delta < -0.000001 {
			return a.sim > b.sim
		}
		aa, bb := a.w()*a.h(), b.w()*b.h()
		if aa != bb {
			return aa > bb
		}
		if a.y != b.y {
			return a.y < b.y
		}
		return a.x < b.x
	})
	selected := cands[:0]
outer:
	for _, a := range cands {
		for _, b := range selected {
			if a.overlaps(b) {
				continue outer
			}
		}
		selected = append(selected, a)
	}
	sort.SliceStable(selected, func(i, j int) bool {
		a, b := selected[i], selected[j]
		if a.y != b.y {
			return a.y < b.y
		}
		return a.x < b.x
	})
	var lines [][]hit
next:
	for _, v := range selected {
		for i, line := range lines {
			f := line[0]
			if !(v.y+v.h() < f.y-2 || v.y > f.y+f.h()+2) {
				lines[i] = append(line, v)
				continue next
			}
		}
		lines = append(lines, []hit{v})
	}
	for _, line := range lines {
		legacyOrder(line, func(i, j int) bool { return line[i].x < line[j].x })
	}
	legacyOrder(lines, func(i, j int) bool { return lines[i][0].y < lines[j][0].y })
	return lines
}

func findStr(img *image.NRGBA, x1, y1 int, text, threshold string, sim float32, d *dictionary) (int, int) {
	if text == "" {
		return -1, -1
	}
	for _, line := range recognize(img, x1, y1, threshold, sim, d, text) {
		var s strings.Builder
		for _, v := range line {
			s.WriteString(v.g.name)
		}
		pos := strings.Index(s.String(), text)
		if pos < 0 {
			continue
		}
		for _, v := range line {
			if pos < len(v.g.name) {
				return v.x, v.y
			}
			pos -= len(v.g.name)
		}
	}
	return -1, -1
}

// Match the previous wire format (including 1.0 and unescaped printable UTF-8).
func quoteName(b []byte, s string) []byte {
	const hex = "0123456789abcdef"
	b = append(b, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"', '\\':
			b = append(b, '\\', c)
		case '\b':
			b = append(b, '\\', 'b')
		case '\f':
			b = append(b, '\\', 'f')
		case '\n':
			b = append(b, '\\', 'n')
		case '\r':
			b = append(b, '\\', 'r')
		case '\t':
			b = append(b, '\\', 't')
		default:
			if c < 32 {
				b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&15])
			} else {
				b = append(b, c)
			}
		}
	}
	return append(b, '"')
}
func ocr(img *image.NRGBA, x1, y1 int, threshold string, sim float32, asJSON bool, d *dictionary) string {
	lines := recognize(img, x1, y1, threshold, sim, d, "")
	if len(lines) == 0 {
		return ""
	}
	var b []byte
	if asJSON {
		b = append(b, '[')
	}
	for _, line := range lines {
		for _, v := range line {
			if !asJSON {
				b = append(b, v.g.name...)
				continue
			}
			if len(b) > 1 {
				b = append(b, ',')
			}
			b = append(b, `{"height":`...)
			b = strconv.AppendInt(b, int64(v.h()), 10)
			b = append(b, `,"sim":`...)
			if v.sim == 1 {
				b = append(b, "1.0"...)
			} else if v.sim == 0 {
				b = append(b, "0.0"...)
			} else {
				b = strconv.AppendFloat(b, float64(v.sim), 'f', -1, 64)
			}
			b = append(b, `,"text":`...)
			b = quoteName(b, v.g.name)
			b = append(b, `,"width":`...)
			b = strconv.AppendInt(b, int64(v.w()), 10)
			b = append(b, `,"x":`...)
			b = strconv.AppendInt(b, int64(v.x), 10)
			b = append(b, `,"y":`...)
			b = strconv.AppendInt(b, int64(v.y), 10)
			b = append(b, '}')
		}
	}
	if asJSON {
		b = append(b, ']')
	}
	return string(b)
}
