package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
)

type perfSample struct {
	Time                             time.Time
	Phase, Name                      string
	PID, DisplayID, Status           int
	CPUOneCorePercent                *float64
	CPUSecondsDelta, IntervalSeconds float64
	RSSMiB, GoHeapMiB, AllocMiB      float64
	GCs                              uint32
	Thermal                          int
	ScreenOn, Unlocked               bool
}
type roiMeasurement struct {
	Name         string
	DisplayID    int
	Milliseconds float64
	OK           bool
}
type performanceMonitor struct {
	file          *os.File
	previous      map[string]processCounter
	records       []perfSample
	regions       []roiMeasurement
	steadySamples int
	started       time.Time
	baseAlloc     uint64
	baseGC        uint32
}

func newPerformanceMonitor() (*performanceMonitor, error) {
	dir := filepath.Join("test-output", time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	f, err := os.Create(filepath.Join(dir, "performance.jsonl"))
	if err != nil {
		return nil, err
	}
	fmt.Println("[报告] 手机脚本目录：", dir, "；JSONL逐条落盘，Windows控制台同时显示摘要")
	return &performanceMonitor{file: f, previous: map[string]processCounter{}, started: time.Now()}, nil
}
func (p *performanceMonitor) write(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		fmt.Println("[报告错误]", err)
		return
	}
	if _, err = p.file.Write(append(b, '\n')); err != nil {
		fmt.Println("[报告写入失败]", err)
	}
}
func (p *performanceMonitor) recordSetup(expected int, screens []screen) {
	type entry struct {
		Name, Bundle string
		DisplayID    int
	}
	entries := make([]entry, 0, len(screens))
	for _, s := range screens {
		entries = append(entries, entry{s.target.name, s.target.bundle, s.v.GetDisplayId()})
	}
	state := "READY"
	if len(screens) != expected {
		state = "PARTIAL"
	}
	p.write(map[string]any{"type": "setup", "source": "v4 bcad904", "state": state, "requested": expected, "opened": len(screens), "screens": entries, "interaction": "manual verification required"})
	_ = p.file.Sync()
}
func (p *performanceMonitor) beginSteady() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	p.baseAlloc = m.TotalAlloc
	p.baseGC = m.NumGC
	p.previous = map[string]processCounter{}
	fmt.Println("[正式统计] 预热结束；CPU按实际采样间隔计算，100%=一个逻辑核，允许超过100%；首样本无CPU差值")
}
func (p *performanceMonitor) measureFor(ctx context.Context, phase string, screens []screen, d time.Duration) bool {
	p.sample(phase, screens, false)
	end := time.NewTimer(d)
	defer end.Stop()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-end.C:
			return true
		case <-tick.C:
			p.sample(phase, screens, false)
		}
	}
}
func (p *performanceMonitor) sample(phase string, screens []screen, probe bool) {
	if phase == "steady" {
		p.steadySamples++
	}
	on, unlocked, thermal := device.IsScreenOn(), device.IsScreenUnlock(), thermalState()
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	type item struct {
		name, root string
		pid, id    int
	}
	items := []item{{name: "脚本宿主", pid: os.Getpid()}}
	for _, s := range screens {
		pid := targetPID(s.target)
		items = append(items, item{s.target.name, s.target.installPath, pid, s.v.GetDisplayId()})
	}
	for _, it := range items {
		c := readProcessCounter(it.pid, it.root)
		key := fmt.Sprintf("%s/%d", phase, it.id)
		r := perfSample{Time: c.At, Phase: phase, Name: it.name, PID: it.pid, DisplayID: it.id, Status: c.Status, RSSMiB: float64(c.RSSBytes) / (1 << 20), Thermal: thermal, ScreenOn: on, Unlocked: unlocked}
		if it.id == 0 {
			r.GoHeapMiB = float64(mem.HeapAlloc) / (1 << 20)
			r.AllocMiB = float64(mem.TotalAlloc) / (1 << 20)
			r.GCs = mem.NumGC
		}
		if prev, ok := p.previous[key]; ok && prev.Status == 0 && c.Status == 0 && prev.PID == c.PID && c.CPUSeconds >= prev.CPUSeconds {
			elapsed := c.At.Sub(prev.At).Seconds()
			if elapsed > 0 {
				r.CPUSecondsDelta = c.CPUSeconds - prev.CPUSeconds
				r.IntervalSeconds = elapsed
				v := (c.CPUSeconds - prev.CPUSeconds) / elapsed * 100
				r.CPUOneCorePercent = &v
			}
		}
		p.previous[key] = c
		p.write(r)
		if phase == "steady" {
			p.records = append(p.records, r)
		}
		cpu := "N/A"
		if r.CPUOneCorePercent != nil {
			cpu = fmt.Sprintf("%.2f%%", *r.CPUOneCorePercent)
		}
		if it.id == 0 || p.steadySamples%6 == 0 || phase != "steady" {
			fmt.Printf("[性能/%s] %s PID=%d displayId=%d CPU=%s RSS=%.2fMiB status=%d thermal=%d 亮屏=%t 解锁=%t\n", phase, it.name, it.pid, it.id, cpu, r.RSSMiB, c.Status, thermal, on, unlocked)
		}
	}
	if phase == "steady" && probe {
		for _, s := range screens {
			t := time.Now()
			im := images.CaptureScreen(16, 16, 80, 80, s.v.GetDisplayId())
			r := roiMeasurement{s.target.name, s.v.GetDisplayId(), float64(time.Since(t).Microseconds()) / 1000, im != nil && im.Bounds().Dx() == 64 && im.Bounds().Dy() == 64}
			p.regions = append(p.regions, r)
			p.write(r)
			fmt.Printf("[采集] %s displayId=%d ROI64×64=%.2fms OK=%t（不是预览FPS）\n", r.Name, r.DisplayID, r.Milliseconds, r.OK)
		}
	}
	if phase == "steady" && p.steadySamples%12 == 0 {
		p.summary()
	}
	// Keep observations bounded during indefinite runs. Recent window, never a leak.
	if len(p.records) > 7200 {
		p.records = append([]perfSample(nil), p.records[len(p.records)-3600:]...)
	}
	if len(p.regions) > 1200 {
		p.regions = append([]roiMeasurement(nil), p.regions[len(p.regions)-600:]...)
	}
}
func percentile(v []float64, q float64) float64 {
	if len(v) == 0 {
		return 0
	}
	sort.Float64s(v)
	return v[int(float64(len(v)-1)*q)]
}
func (p *performanceMonitor) summary() {
	type result struct {
		Name                                                       string
		Samples, Unavailable, CPUValidSamples                      int
		CPUAvg, CPUP50, CPUP95, RSSStartMiB, RSSEndMiB, RSSPeakMiB float64
		State                                                      string
		ProcessChanges                                             int
	}
	var results []result
	names := map[string]bool{}
	for _, r := range p.records {
		names[r.Name] = true
	}
	for name := range names {
		v := result{Name: name}
		var cpus []float64
		var cpuSeconds, intervalSeconds float64
		previousPID := 0
		first := true
		for _, r := range p.records {
			if r.Name != name {
				continue
			}
			v.Samples++
			if r.Status != 0 {
				v.Unavailable++
				continue
			}
			if first {
				v.RSSStartMiB = r.RSSMiB
				first = false
			}
			if previousPID != 0 && previousPID != r.PID {
				v.ProcessChanges++
			}
			previousPID = r.PID
			v.RSSEndMiB = r.RSSMiB
			v.RSSPeakMiB = max(v.RSSPeakMiB, r.RSSMiB)
			if r.CPUOneCorePercent != nil && r.ScreenOn && r.Unlocked {
				cpus = append(cpus, *r.CPUOneCorePercent)
				cpuSeconds += r.CPUSecondsDelta
				intervalSeconds += r.IntervalSeconds
			}
		}
		v.CPUValidSamples = len(cpus)
		v.State = "INSUFFICIENT_DATA"
		if intervalSeconds > 0 {
			v.CPUAvg = cpuSeconds / intervalSeconds * 100
			v.State = "MEASURED"
		}
		v.CPUP50 = percentile(cpus, .5)
		v.CPUP95 = percentile(cpus, .95)
		fmt.Printf("[汇总] %s 样本=%d 无权限/无进程=%d CPU有效=%d 平均/P50/P95=%.2f/%.2f/%.2f%% RSS首/末/峰=%.2f/%.2f/%.2fMiB\n", name, v.Samples, v.Unavailable, len(cpus), v.CPUAvg, v.CPUP50, v.CPUP95, v.RSSStartMiB, v.RSSEndMiB, v.RSSPeakMiB)
		results = append(results, v)
		fmt.Printf("[统计状态] %s %s，PID变化=%d；零有效样本不代表CPU为零\n", name, v.State, v.ProcessChanges)
	}
	var latency []float64
	failed := 0
	for _, r := range p.regions {
		if r.OK {
			latency = append(latency, r.Milliseconds)
		} else {
			failed++
		}
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	p.write(map[string]any{"type": "summary", "elapsedSeconds": time.Since(p.started).Seconds(), "processes": results, "roiP50ms": percentile(latency, .5), "roiP95ms": percentile(latency, .95), "roiFailures": failed, "steadyAllocatedMiB": float64(m.TotalAlloc-p.baseAlloc) / (1 << 20), "steadyGCs": m.NumGC - p.baseGC, "scope": "recent bounded samples; no FPS or whole-device power claim"})
	fmt.Printf("[汇总] ROI失败=%d P50/P95=%.2f/%.2fms；正式阶段Go累计分配=%.2fMiB GC=%d。没有旧版同负载基线，不自动宣称优化百分比\n", failed, percentile(latency, .5), percentile(latency, .95), float64(m.TotalAlloc-p.baseAlloc)/(1<<20), m.NumGC-p.baseGC)
}
func (p *performanceMonitor) close() {
	if p.baseAlloc > 0 {
		p.summary()
	}
	_ = p.file.Sync()
	_ = p.file.Close()
}
