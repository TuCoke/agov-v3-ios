// Package resource owns the single in-memory AutoGo resource archive.
package resource

import (
	"archive/zip"
	"bufio"
	"bytes"
	_ "embed"
	"encoding/csv"
	"encoding/hex"
	"io"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

//go:embed autogo.rc
var embedded []byte

const archiveLimit = 256 * 1024 * 1024
const imageLimit = 32 * 1024 * 1024
const textLimit = 4_000_000

type FindColor struct {
	X1, Y1, X2, Y2 int
	Colors         string
	Sim            float32
	Dir, DisplayID int
}
type CompareColor struct {
	Colors    string
	Sim       float32
	DisplayID int
}
type archiveState struct {
	images       map[string]*[]byte
	decoded      map[*[]byte]*imageResource
	decodedBytes atomic.Uint64
	texts        map[string]string
	find         map[string]FindColor
	compare      map[string]CompareColor
}

var active atomic.Pointer[archiveState]

func init() { UseArchive(embedded) }

func empty() *archiveState {
	return &archiveState{images: map[string]*[]byte{}, decoded: map[*[]byte]*imageResource{}, texts: map[string]string{}, find: map[string]FindColor{}, compare: map[string]CompareColor{}}
}

// UseArchive atomically replaces the entire project snapshot. Invalid/missing data
// clears old caches too, so a new interpreter project cannot see stale resources.
// All encoded image bytes and point records are loaded once, before user code runs.
func UseArchive(data []byte) bool {
	state, ok := decodeArchive(data)
	active.Store(state)
	return ok
}

func decodeArchive(data []byte) (*archiveState, bool) {
	state := empty()
	if len(data) == 0 || len(data) > archiveLimit {
		return state, false
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(reader.File) > 10000 {
		return state, false
	}
	seen := map[string]bool{}
	var total uint64
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		name := strings.ToLower(file.Name)
		image := strings.HasPrefix(name, "images/") && (strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".bmp")) && !strings.Contains(strings.TrimPrefix(name, "images/"), "/")
		text := !strings.Contains(name, "/") && strings.HasSuffix(name, ".txt")
		if !image && !text {
			continue
		}
		if seen[name] || strings.ContainsAny(name, "\\\x00") {
			return empty(), false
		}
		seen[name] = true
		limit := uint64(imageLimit)
		if text {
			limit = textLimit
		}
		total += file.UncompressedSize64
		if file.UncompressedSize64 > limit || total > archiveLimit {
			return empty(), false
		}
		stream, err := file.Open()
		if err != nil {
			return empty(), false
		}
		payload, err := io.ReadAll(io.LimitReader(stream, int64(limit)+1))
		closeErr := stream.Close()
		if err != nil || closeErr != nil || uint64(len(payload)) > limit {
			return empty(), false
		}
		if image {
			if !imagePayload(name, payload) {
				continue
			}
			key := strings.TrimPrefix(name, "images/")
			if key != "" && !strings.ContainsAny(key, "/\\") {
				state.images[key] = &payload
				state.decoded[&payload] = &imageResource{data: payload}
			}
		} else if utf8.Valid(payload) && !bytes.ContainsRune(payload, 0) {
			state.texts[name] = strings.TrimPrefix(string(payload), "\uFEFF")
		}
	}
	// Bare names are aliases only when a single format exists. Explicit extensions
	// always select their exact cached bytes, never whichever ZIP member came last.
	aliases := map[string]*[]byte{}
	ambiguous := map[string]bool{}
	for filename, payload := range state.images {
		stem := filename[:strings.LastIndexByte(filename, '.')]
		if _, exists := aliases[stem]; exists {
			ambiguous[stem] = true
		}
		aliases[stem] = payload
	}
	for stem, payload := range aliases {
		if !ambiguous[stem] {
			if _, exists := state.images[stem]; !exists {
				state.images[stem] = payload
			}
		}
	}
	parseRecords(state.texts["find-colors.txt"], func(name, value string) {
		if parsed, ok := parseFind(value); ok {
			state.find[name] = parsed
		}
	})
	parseRecords(state.texts["compare-colors.txt"], func(name, value string) {
		if parsed, ok := parseCompare(value); ok {
			state.compare[name] = parsed
		}
	})
	return state, true
}

func imagePayload(name string, data []byte) bool {
	if strings.HasSuffix(name, ".bmp") {
		return len(data) >= 14 && bytes.HasPrefix(data, []byte("BM"))
	}
	return bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
}

func key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// Image returns the same preloaded byte-slice pointer on subsequent calls.
// Treat the returned bytes as read-only, as the matching wrappers do.
func Image(name string) *[]byte {
	state := active.Load()
	if state == nil {
		return nil
	}
	name = key(name)
	name = strings.TrimPrefix(name, "images/")
	return state.images[name]
}
func Text(name string) (string, bool) {
	state := active.Load()
	if state == nil {
		return "", false
	}
	name = key(name)
	if !strings.HasSuffix(name, ".txt") {
		name += ".txt"
	}
	value, ok := state.texts[name]
	return value, ok
}
func FindColors(name string) (FindColor, bool) {
	state := active.Load()
	if state == nil {
		return FindColor{}, false
	}
	value, ok := state.find[key(name)]
	return value, ok
}
func CompareColors(name string) (CompareColor, bool) {
	state := active.Load()
	if state == nil {
		return CompareColor{}, false
	}
	value, ok := state.compare[key(name)]
	return value, ok
}

func parseRecords(text string, add func(string, string)) {
	lines := bufio.NewScanner(strings.NewReader(text))
	lines.Buffer(make([]byte, 4096), textLimit+1)
	records := map[string]string{}
	duplicates := map[string]bool{}
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		name = key(name)
		if !ok || name == "" {
			continue
		}
		if _, exists := records[name]; exists {
			duplicates[name] = true
		}
		records[name] = value
	}
	if lines.Err() != nil {
		return
	}
	for name, value := range records {
		if !duplicates[name] {
			add(name, value)
		}
	}
}
func arguments(value string, count int) ([]string, bool) {
	reader := csv.NewReader(strings.NewReader(value))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = count
	record, err := reader.Read()
	if err != nil {
		return nil, false
	}
	if _, err = reader.Read(); err != io.EOF {
		return nil, false
	}
	for i := range record {
		record[i] = strings.TrimSpace(record[i])
	}
	return record, true
}
func integer(value string) (int, bool) { n, err := strconv.Atoi(value); return n, err == nil }
func similarity(value string) (float32, bool) {
	n, err := strconv.ParseFloat(value, 32)
	return float32(n), err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) && n >= 0 && n <= 1
}
func color(value string) bool {
	parts := strings.Split(value, "-")
	if len(parts) > 2 {
		return false
	}
	for _, part := range parts {
		if len(part) != 6 {
			return false
		}
		if _, err := hex.DecodeString(part); err != nil {
			return false
		}
	}
	return true
}
func colors(value string, find bool) (string, bool) {
	value = strings.NewReplacer("[", "", "]", "", "#", "", " ", "", "\t", "", "\"", "").Replace(value)
	parts := strings.Split(value, ",")
	start := 0
	if find {
		if len(parts) < 4 || len(parts)%3 != 1 || !color(parts[0]) {
			return "", false
		}
		start = 1
	} else if len(parts) < 3 || len(parts)%3 != 0 {
		return "", false
	}
	for i := start; i < len(parts); i += 3 {
		x, ok := integer(parts[i])
		if !ok {
			return "", false
		}
		y, ok := integer(parts[i+1])
		if !ok || (!find && (x < 0 || y < 0)) || !color(parts[i+2]) {
			return "", false
		}
	}
	return value, true
}
func parseFind(value string) (FindColor, bool) {
	fields, ok := arguments(value, 8)
	if !ok {
		return FindColor{}, false
	}
	var out FindColor
	values := []*int{&out.X1, &out.Y1, &out.X2, &out.Y2}
	for i, p := range values {
		n, ok := integer(fields[i])
		if !ok || n < 0 {
			return FindColor{}, false
		}
		*p = n
	}
	if out.X2 != 0 && out.X2 <= out.X1 || out.Y2 != 0 && out.Y2 <= out.Y1 {
		return FindColor{}, false
	}
	out.Colors, ok = colors(fields[4], true)
	if !ok {
		return FindColor{}, false
	}
	out.Sim, ok = similarity(fields[5])
	if !ok {
		return FindColor{}, false
	}
	out.Dir, ok = integer(fields[6])
	if !ok || out.Dir < 0 || out.Dir > 3 {
		return FindColor{}, false
	}
	out.DisplayID, ok = integer(fields[7])
	return out, ok && out.DisplayID >= 0
}
func parseCompare(value string) (CompareColor, bool) {
	fields, ok := arguments(value, 3)
	if !ok {
		return CompareColor{}, false
	}
	var out CompareColor
	out.Colors, ok = colors(fields[0], false)
	if !ok {
		return CompareColor{}, false
	}
	out.Sim, ok = similarity(fields[1])
	if !ok {
		return CompareColor{}, false
	}
	out.DisplayID, ok = integer(fields[2])
	return out, ok && out.DisplayID >= 0
}
