package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// locateFastboot 找 fastboot 可执行:①工具自带(tools\fastboot.exe / 同目录)②PATH ③开发机 android-sdk 兜底。
// 和控制台找 adb 一个套路:发出去的包把 fastboot 摆在 tools\ 里即可,不写死路径。
func locateFastboot() string {
	name := "fastboot"
	if runtime.GOOS == "windows" {
		name = "fastboot.exe"
	}
	if self, err := os.Executable(); err == nil {
		dir := filepath.Dir(self)
		for _, c := range []string{filepath.Join(dir, "tools", name), filepath.Join(dir, name)} {
			if fileExists(c) {
				return c
			}
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, c := range []string{`C:\Users\Public\android-sdk\platform-tools\fastboot.exe`} {
		if fileExists(c) {
			return c
		}
	}
	return name // 交给 PATH;真找不到时命令会报错,由上层显示
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// firstExisting 在 dir 里按顺序找第一个存在的文件名,返回绝对路径;都没有返回空串。
func firstExisting(dir string, names ...string) string {
	for _, n := range names {
		p := filepath.Join(dir, n)
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func now() string { return time.Now().Format("15:04:05") }

// runOut 跑一条 fastboot 拿全部输出(getvar 之类,输出多在 stderr,故合并)。
func (a *app) runOut(serial string, args ...string) (string, error) {
	c := exec.Command(a.fb, append([]string{"-s", serial}, args...)...)
	hideWindow(c)
	out, err := c.CombinedOutput()
	return string(out), err
}

// runStream 跑一条 fastboot,把 stdout+stderr 按行喂给 onLine(刷机进度靠它解析)。
func (a *app) runStream(serial string, onLine func(string), args ...string) error {
	c := exec.Command(a.fb, append([]string{"-s", serial}, args...)...)
	hideWindow(c)
	stdout, _ := c.StdoutPipe()
	stderr, _ := c.StderrPipe()
	if err := c.Start(); err != nil {
		return err
	}
	scan := func(r io.Reader, done chan<- struct{}) {
		s := bufio.NewScanner(r)
		s.Buffer(make([]byte, 64*1024), 1024*1024)
		for s.Scan() {
			if l := strings.TrimSpace(s.Text()); l != "" {
				onLine(l)
			}
		}
		done <- struct{}{}
	}
	done := make(chan struct{}, 2)
	go scan(stdout, done)
	go scan(stderr, done)
	<-done
	<-done
	return c.Wait()
}

// getvar 取一个 fastboot 变量(product / unlocked …)。输出形如 "product: tiffany"。
func (a *app) getvar(serial, key string) string {
	out, _ := a.runOut(serial, "getvar", key)
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, key+":") {
			return strings.TrimSpace(strings.TrimPrefix(ln, key+":"))
		}
	}
	return ""
}

// listDevices 枚举处于 fastboot 模式的设备,并逐台取 product / unlocked(机型校验 + 解锁判断用)。
func (a *app) listDevices() []Device {
	c := exec.Command(a.fb, "devices")
	hideWindow(c)
	out, _ := c.CombinedOutput()
	var ds []Device
	for _, ln := range strings.Split(string(out), "\n") {
		f := strings.Fields(ln)
		if len(f) >= 2 && f[1] == "fastboot" {
			serial := f[0]
			d := Device{Serial: serial}
			d.Product = a.getvar(serial, "product")
			d.Unlocked = strings.EqualFold(a.getvar(serial, "unlocked"), "yes")
			d.Model = d.Product
			ds = append(ds, d)
		}
	}
	return ds
}

var sparseRe = regexp.MustCompile(`(\d+)\s*/\s*(\d+)`)

func atoi(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }

// flashPart 刷一个分区,把 sparse 分片进度(Sending sparse 'system' 3/8 …)解析成百分比回调。
func (a *app) flashPart(serial, part, img string, onPct func(int), log func(level, text string)) error {
	return a.runStream(serial, func(l string) {
		log("info", l)
		if onPct != nil && strings.Contains(strings.ToLower(l), "sending") {
			if m := sparseRe.FindStringSubmatch(l); m != nil {
				if tot := atoi(m[2]); tot > 0 {
					onPct(atoi(m[1]) * 100 / tot)
				}
			}
		}
	}, "flash", part, img)
}

// flashOne 一台设备的完整刷入流水线(校验 → vbmeta → system → boot → reboot),全程发进度事件。
func (a *app) flashOne(d Device, rom ROM, opts Opts) {
	set := func(state, level, text string, pct int, phase string) {
		a.hub.emit(Event{Type: "progress", Serial: d.Serial, State: state, Level: level, Text: text, Pct: pct, Phase: phase, At: now()})
	}
	logln := func(level, text string) {
		a.hub.emit(Event{Type: "log", Serial: d.Serial, Level: level, Text: text, At: now()})
	}

	// —— 安全校验:机型必须与包一致 + BL 必须解锁(刷错包/未解锁 = 变砖或直接失败)——
	set("run", "info", "校验设备…", 0, "check")
	if a.stopped() {
		set("fail", "warn", "已取消", 100, "check")
		return
	}
	if rom.Product != "" && d.Product != "" && !strings.EqualFold(d.Product, rom.Product) {
		set("fail", "err", fmt.Sprintf("机型不符:设备=%s 包=%s,已跳过", d.Product, rom.Product), 100, "check")
		logln("err", "机型不符 → 拒刷(防变砖)")
		return
	}
	if !d.Unlocked {
		set("fail", "warn", "bootloader 未解锁,已跳过 — 先解锁再重扫", 100, "check")
		logln("warn", "BL 未解锁 → 跳过")
		return
	}

	// —— verity 开时先关 vbmeta 校验,否则改过的 system/boot 不开机 ——
	if rom.Verity && opts.DisableVbmeta {
		if rom.Vbmeta == "" {
			logln("warn", "verity 开但包里没有 vbmeta.img,跳过 disable(可能刷完不开机)")
		} else {
			set("run", "info", "关 vbmeta 校验…", 5, "vbmeta")
			if err := a.runStream(d.Serial, func(l string) { logln("info", l) },
				"--disable-verity", "--disable-verification", "flash", "vbmeta", rom.Vbmeta); err != nil {
				set("fail", "err", "刷 vbmeta 失败", 100, "vbmeta")
				return
			}
		}
	}

	// —— system(大、带分片进度)——
	set("run", "info", "刷 system…", 10, "system")
	if err := a.flashPart(d.Serial, "system", rom.System,
		func(p int) { set("run", "info", fmt.Sprintf("刷 system… %d%%", p), 10+p*70/100, "system") }, logln); err != nil {
		set("fail", "err", "刷 system 失败(见日志)", 100, "system")
		return
	}
	if a.stopped() {
		set("fail", "warn", "已取消", 100, "system")
		return
	}

	// —— boot ——
	set("run", "info", "刷 boot…", 85, "boot")
	if err := a.flashPart(d.Serial, "boot", rom.Boot, nil, logln); err != nil {
		set("fail", "err", "刷 boot 失败(见日志)", 100, "boot")
		return
	}

	// —— reboot ——
	if opts.Reboot {
		set("run", "info", "重启…", 95, "reboot")
		_ = a.runStream(d.Serial, func(l string) { logln("info", l) }, "reboot")
	}
	txt := "完成"
	if opts.Reboot {
		txt = "完成 · 已重启"
	}
	set("done", "ok", txt, 100, "done")
	logln("ok", "完成")
}
