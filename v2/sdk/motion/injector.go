package motion

// 只做候选设备排序。是否可写、轴范围及触点数量由C用ioctl确认，失败继续下一个候选。
import (
	"autogov1/v2/device/android/system/shell"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type touchCandidate struct {
	path, name                       string
	mx, my, pmax, mmax, slots, score int
	hasX, hasY, direct               bool
}

func validTouchPath(path string) bool {
	if !strings.HasPrefix(path, "/dev/input/event") {
		return false
	}
	suffix := strings.TrimPrefix(path, "/dev/input/event")
	if suffix == "" {
		return false
	}
	for _, digit := range suffix {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	_, err := strconv.Atoi(suffix)
	return err == nil
}
func touchCandidates() []touchCandidate {
	if path := os.Getenv("AGENT_TOUCH_DEVICE"); path != "" {
		if validTouchPath(path) {
			return []touchCandidate{{path: path}}
		}
		return nil
	}
	text, _ := shell.Out("getevent -pl")
	candidates := parseTouchCandidates(text)
	if len(candidates) == 0 {
		paths, _ := filepath.Glob("/dev/input/event*")
		for _, path := range paths {
			if validTouchPath(path) {
				candidates = append(candidates, touchCandidate{path: path})
			}
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		a, _ := strconv.Atoi(strings.TrimPrefix(candidates[i].path, "/dev/input/event"))
		b, _ := strconv.Atoi(strings.TrimPrefix(candidates[j].path, "/dev/input/event"))
		return a < b
	})
	return candidates
}
func parseTouchCandidates(text string) []touchCandidate {
	var out []touchCandidate
	var c touchCandidate
	finish := func() {
		if !c.hasX || !c.hasY || !validTouchPath(c.path) {
			return
		}
		c.score = int(math.Sqrt(float64(max(0, c.mx))*float64(max(0, c.my)))) + c.slots
		if c.direct {
			c.score += 1000000
		}
		if c.slots > 0 {
			c.score += 10000
		}
		if strings.Contains(strings.ToLower(c.name), "key") || strings.Contains(c.name, "_side") {
			c.score -= 20000
		}
		out = append(out, c)
	}
	for _, line := range strings.Split(text, "\n") {
		if i := strings.Index(line, "/dev/input/event"); i >= 0 {
			finish()
			c = touchCandidate{path: strings.Fields(line[i:])[0]}
			continue
		}
		switch {
		case strings.Contains(line, "name:"):
			c.name = strings.TrimSpace(strings.SplitN(line, "name:", 2)[1])
		case strings.Contains(line, "INPUT_PROP_DIRECT"):
			c.direct = true
		case strings.Contains(line, "ABS_MT_SLOT"):
			c.slots = parseMax(line) + 1
		case strings.Contains(line, "ABS_MT_POSITION_X"):
			c.hasX = true
			c.mx = parseMax(line)
		case strings.Contains(line, "ABS_MT_POSITION_Y"):
			c.hasY = true
			c.my = parseMax(line)
		case strings.Contains(line, "ABS_MT_PRESSURE"):
			c.pmax = parseMax(line)
		case strings.Contains(line, "ABS_MT_TOUCH_MAJOR"):
			c.mmax = parseMax(line)
		}
	}
	finish()
	return out
}
func parseMax(line string) int {
	if i := strings.Index(line, "max "); i >= 0 {
		parts := strings.FieldsFunc(line[i+4:], func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		if len(parts) > 0 {
			n, _ := strconv.Atoi(parts[0])
			return n
		}
	}
	return 0
}
