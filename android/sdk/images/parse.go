//go:build android

package images

import (
	"strconv"
	"strings"

)

// 颜色串解析(胶水,非算法):"RRGGBB" / "RRGGBB-偏色" / "A|B" 多选 → []spec。
func hex2(s string) int { v, _ := strconv.ParseInt(s, 16, 32); return int(v) }

func parseSpec(s string) (spec, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	base, off := s, ""
	if i := strings.IndexByte(s, '-'); i >= 0 {
		base, off = s[:i], s[i+1:]
	}
	if len(base) != 6 {
		return spec{}, false
	}
	sp := spec{R: hex2(base[0:2]), G: hex2(base[2:4]), B: hex2(base[4:6])}
	if len(off) == 6 {
		sp.Dr, sp.Dg, sp.Db = hex2(off[0:2]), hex2(off[2:4]), hex2(off[4:6])
	}
	return sp, true
}

func parseList(s string) []spec {
	var out []spec
	for _, part := range strings.Split(s, "|") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if sp, ok := parseSpec(part); ok {
			out = append(out, sp)
		}
	}
	return out
}

// simBase sim(0..1)→ 每通道附加容差 round((1-sim)*255)。
func simBase(sim float64) int {
	if sim <= 0 {
		sim = 0.9
	}
	b := int((1.0-sim)*255.0 + 0.5)
	if b < 0 {
		b = 0
	}
	if b > 255 {
		b = 255
	}
	return b
}

// parseAbsMulti "x,y,color,..." → 绝对点(DetectsMultiColors 用)。
func parseAbsMulti(s string) (xs, ys []int, specs [][]spec) {
	t := strings.Split(s, ",")
	for i := 0; i+2 < len(t); i += 3 {
		x, _ := strconv.Atoi(strings.TrimSpace(t[i]))
		y, _ := strconv.Atoi(strings.TrimSpace(t[i+1]))
		sp := parseList(strings.TrimSpace(t[i+2]))
		if len(sp) == 0 {
			return nil, nil, nil
		}
		xs, ys, specs = append(xs, x), append(ys, y), append(specs, sp)
	}
	return
}

// parseRelMulti "anchorColor,dx,dy,color,..." → 锚点候选 + 相对点。
func parseRelMulti(s string) ([]spec, []relPt) {
	t := strings.Split(s, ",")
	if len(t) < 1 {
		return nil, nil
	}
	anchor := parseList(strings.TrimSpace(t[0]))
	var rel []relPt
	for i := 1; i+2 < len(t)+1 && i+2 < len(t); i += 3 {
		dx, _ := strconv.Atoi(strings.TrimSpace(t[i]))
		dy, _ := strconv.Atoi(strings.TrimSpace(t[i+1]))
		sp := parseList(strings.TrimSpace(t[i+2]))
		rel = append(rel, relPt{Dx: dx, Dy: dy, Specs: sp})
	}
	return anchor, rel
}
