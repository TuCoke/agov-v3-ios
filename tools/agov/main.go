// agov —— autogov SDK 的 CLI 内核(对标 AutoGo 的 ag)。
// IDE 插件是零逻辑壳,所有编译/部署/运行都调这个可执行文件。
//
// 命令:
//
//	agov init <name>              新建用户项目(模板 + 释放 stub 空壳 + resources 布局)
//	agov build [-t abi] [-g]      换身(replace→自包含 sdk 真身)+ NDK 交叉编译 → build/<abi>/<name>
//	agov run   [-jni] [-t abi] [-s dev]  build + deploy + 起进程 + 跟日志(= IDE 的 F7)
//	agov stop  [-s dev]           按名停止设备上的进程(= F8)
//	agov deploy [-fresh] [-t abi] [-s dev] 推 libs + resources + utils.dex + 二进制到 /data/local/tmp/<name>/
//	agov devices                  列设备(adb devices)
//	agov doctor                   自检 go / NDK / adb / sdk / libagovkit
//	agov version
//
// 路径可用环境变量覆盖:AGOV_HOME(agent-sdk 目录)/ AGOV_GO / AGOV_NDK / AGOV_ADB。
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"

	"strings"
	"time"
)

const version = "0.4.0"

// env 解析出的工具链与目录。
type env struct {
	home    string // agent-sdk 目录(含 sdk/ stub/)
	repo    string // 仓库根(home 的上一级)
	sdkReal string // 自包含真身 sdk 目录
	stub    string // 空壳 stub 目录
	goBin   string
	ndk     string
	adb     string
}

var progress io.Writer = os.Stdout

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	if os.Args[1] == "ios" {
		if err := cmdIOS(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agov:", err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "mobile" {
		if err := cmdMobile(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agov:", err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "sdk-docs" && len(os.Args) == 4 {
		if err := generateSDKDocs(os.Args[2], os.Args[3]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "ci" {
		if err := cmdIOSCI(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "kit" {
		if err := cmdKit(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agov:", err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "run" || os.Args[1] == "debug" {
		fmt.Println("正在编译…")
		progress = io.Discard
	}
	if os.Args[1] == "debug-overlay" {
		if err := writeDebugOverlay(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	e := resolveEnv()
	// 触碰 adb 的命令:先以 detached(stdio 指向 NUL)方式把 adb 常驻服务拉起来。
	// 否则若某条 adb 命令顺手 fork 出 server,server 会继承 agov 的 stdout/stderr 管道句柄赖着不放,
	// 导致 IDE 工具窗/被管道接的终端一直等不到 EOF,agov 明明退出了却像卡死。
	switch os.Args[1] {
	case "run", "debug", "deploy", "sync-resources", "stop", "devices", "nodes", "displays", "screenshot", "inspect", "debug-adapter":
		// 新电脑零配置:adb 没找到就自动下载(会打印进度到控制台),再拉起常驻服务。
		// doctor 只报告不下载,故不在此列。
		_ = ensureADB(&e)
		startAdbDetached(e.adb)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(e, os.Args[2:])
	case "update-sdk":
		err = cmdUpdateSDK(e, os.Args[2:])
	case "build":
		_, err = cmdBuild(e, os.Args[2:])
	case "run":
		err = cmdRun(e, os.Args[2:])
	case "debug":
		err = cmdDebug(e, os.Args[2:])
	case "stop":
		err = cmdStop(e, os.Args[2:])
	case "sync-resources":
		err = cmdSyncResources(e, os.Args[2:])
	case "deploy":
		err = cmdDeploy(e, os.Args[2:])
	case "devices":
		err = stream(backgroundCommand(e.adb, "devices", "-l"))
	case "setup":
		err = cmdSetup(&e)
	case "nodes":
		err = cmdNodes(e, os.Args[2:])
	case "configure":
		err = cmdConfigure(os.Args[2:])
	case "displays":
		err = cmdDisplays(e, os.Args[2:])
	case "screenshot":
		err = cmdScreenshot(e, os.Args[2:])
	case "inspect":
		err = cmdInspect(e, os.Args[2:])
	case "debug-adapter":
		err = cmdDebugAdapter(e, os.Args[2:])
	case "doctor":
		err = cmdDoctor(e, os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println("agov", version)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "agov: "+err.Error())
		var remote *remoteExitError
		if errors.As(err, &remote) {
			os.Exit(remote.code)
		}
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `agov `+version+` —— autogov SDK CLI
  agov init <name>              新建项目
  agov build [-t abi] [-g | -debug | -jni] 编译
  agov run   [-jni] [-t abi] [-s dev]  编译 + 部署 + 运行(跟日志)
  agov debug [-s dev]           编译 + 部署 + 启动 ARM64 Delve 调试会话
  agov stop  [-s dev]           停止
  agov deploy [-fresh] [-jni] [-t abi] [-s dev] 部署
  agov update-sdk [项目目录]    刷新项目 SDK 补全桩
  agov sync-resources [-s dev] 只同步项目 resources
  agov devices                  列设备
  agov setup                    准备环境(检查并自动下载缺失的 go/ndk/adb)
  agov nodes  [-s dev]          节点助手(浏览器里看控件树+截图,点击定位)
  agov doctor [-t abi]          自检
  agov ios <action>             iOS 初始化、编译与真机运行
  agov version
`)
}

// ---- 环境解析 ----

func resolveEnv() env {
	var e env
	e.home = findHome()
	e.repo = filepath.Dir(e.home)
	e.sdkReal = scriptModule(e.home)
	e.stub = stubModule(e.home)
	e.goBin = firstExist(os.Getenv("AGOV_GO"), portableTool("go", "bin", "go"+exeSuffix()), which("go"), `C:\Program Files\Go\bin\go.exe`, "go")
	e.ndk = firstExist(os.Getenv("AGOV_NDK"), portableTool("android", ndkVer), `C:\Users\Public\android-ndk-r27c`)
	e.adb = firstExist(adbCandidates(e.repo)...)
	return e
}

func portableTool(parts ...string) string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	if filepath.Base(dir) != "agov" || filepath.Base(filepath.Dir(dir)) != "toolchains" {
		return ""
	}
	return filepath.Join(append([]string{filepath.Dir(dir)}, parts...)...)
}

// adbCandidates 依次:AGOV_ADB → 仓库自带 → PATH → Android SDK 常见位置 → 裸 "adb"。
func adbCandidates(repo string) []string {
	var c []string
	add := func(s string) {
		if s != "" {
			c = append(c, s)
		}
	}
	exe := "adb"
	if runtime.GOOS == "windows" {
		exe = "adb.exe"
	}
	add(os.Getenv("AGOV_ADB"))
	add(portableTool("android", "platform-tools", exe))
	if repo != "" {
		add(filepath.Join(repo, "tools", "adb", "adb.exe"))
	}
	add(which("adb"))
	if h := os.Getenv("ANDROID_HOME"); h != "" {
		add(filepath.Join(h, "platform-tools", exe))
	}
	if h := os.Getenv("ANDROID_SDK_ROOT"); h != "" {
		add(filepath.Join(h, "platform-tools", exe))
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		add(filepath.Join(la, "Android", "Sdk", "platform-tools", exe))
	}
	if up := os.Getenv("USERPROFILE"); up != "" {
		add(filepath.Join(up, "AppData", "Local", "Android", "Sdk", "platform-tools", exe))
	}
	// agov setup 自动下载的 platform-tools(新电脑零配置的落点)
	add(filepath.Join(autogovDir(), "platform-tools", "platform-tools", exe))
	if runtime.GOOS == "windows" {
		add(`C:\Users\Public\android-sdk\platform-tools\adb.exe`)
	}
	add("adb")
	return c
}

// scriptModule recognizes repository and existing portable package layouts.
func scriptModule(home string) string {
	if home == "" {
		return ""
	}
	for _, dir := range []string{filepath.Join("android", "sdk"), filepath.Join("v3", "android", "sdk")} {
		path := filepath.Join(home, dir)
		if fileExists(filepath.Join(path, "go.mod")) {
			return path
		}
	}
	return ""
}

func stubModule(home string) string {
	if home == "" {
		return ""
	}
	for _, dir := range []string{filepath.Join("android", "ide-sdk"), filepath.Join("v3", "stub")} {
		path := filepath.Join(home, dir)
		if fileExists(filepath.Join(path, "go.mod")) {
			return path
		}
	}
	return ""
}

// findHome 找 agent-sdk 目录(含 sdk/go.mod 与 stub/go.mod):env AGOV_HOME → 可执行文件旁 → 逐级上溯 cwd。
func findHome() string {
	if h := os.Getenv("AGOV_HOME"); h != "" {
		return h
	}
	var cands []string
	if v3 := os.Getenv("AGOV_V3_ROOT"); v3 != "" {
		cands = append(cands, v3)
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		parent := filepath.Dir(d)
		cands = append(cands, d, parent, filepath.Join(d, "sdk"), filepath.Join(parent, "platform"), filepath.Join(filepath.Dir(parent), "platform"))
	}
	if cwd, err := os.Getwd(); err == nil {
		for d := cwd; ; {
			cands = append(cands, d, filepath.Join(d, "sdk"))
			p := filepath.Dir(d)
			if p == d {
				break
			}
			d = p
		}
	}
	for _, c := range cands {
		if scriptModule(c) != "" && stubModule(c) != "" {
			return c
		}
	}
	return "" // doctor 会报缺
}

// ---- doctor ----

func cmdDoctor(e env, args []string) error {
	options := parseOpts(args)
	abi := options.abi
	if abi == "" {
		abi = "arm64-v8a"
	}
	ok := true
	check := func(name, path string, exist bool) {
		mark := "✓"
		if !exist {
			mark, ok = "✗", false
		}
		fmt.Printf("  %s %-10s %s\n", mark, name, path)
	}
	fmt.Println("agov doctor:")
	check("home", e.home, e.home != "")
	check("sdk", e.sdkReal, dirExists(e.sdkReal))
	check("stub", e.stub, dirExists(e.stub))
	check("go", e.goBin, isExecResolvable(e.goBin))
	compiler, ndkErr := probeNDK(e.ndk, abi)
	if ndkErr != nil && os.Getenv("AGOV_NDK") == "" {
		cached := filepath.Join(autogovDir(), "ndk", ndkVer)
		if fallback, err := probeNDK(cached, abi); err == nil {
			compiler, ndkErr = fallback, nil
		}
	}
	if ndkErr != nil {
		check("ndk", ndkErr.Error(), false)
	} else {
		check("ndk", compiler.cc+" --target="+compiler.target, true)
	}
	libs, libsErr := resolveLibs(e, options.proj, abi)
	if libsErr != nil {
		libs = libsErr.Error()
	}
	check("native", libs, libsErr == nil)
	check("adb", e.adb, isExecResolvable(e.adb))
	if !ok {
		return fmt.Errorf("环境不完整 —— 运行「准备环境」(agov setup)自动下载缺失项")
	}
	fmt.Println("  OK")
	return nil
}

// cmdSetup 环境自检 + 一键补齐 Android 工具链:检查各项,缺 ndk/adb 就自动下载,进度全打到控制台。
// 供插件「准备环境」动作调用 —— 让用户看得见在下什么、下到哪,而不是构建时突然卡住不知所以。
//
// 【Go 只检查不下载】:在 GoLand 里开发本就配好了 Go,agov 不代下 Go;找不到就提示去 GoLand 配。
// 真正 GoLand 不提供、需要我们补的是 NDK(交叉编译)和 adb(连设备)。
func cmdSetup(e *env) error {
	fmt.Println("agov setup:检查并准备 Android 工具链(缺的会自动下载,仅首次;NDK 较大)")
	report := func(name, path string, okItem bool) {
		mark := "✓"
		if !okItem {
			mark = "✗"
		}
		fmt.Printf("  %s %-7s %s\n", mark, name, path)
	}

	// home/sdk/stub 由插件内嵌释放,缺了只能重装插件,不能下载。
	if e.home == "" || !dirExists(e.sdkReal) || !dirExists(e.stub) {
		report("home", e.home, e.home != "")
		return fmt.Errorf("SDK 家目录缺失 —— 请重装插件(或设 AGOV_HOME 指向 agent-sdk)")
	}
	report("home", e.home, true)

	// Go:只检查不下载(GoLand 自带)。找不到只提示,不阻塞 NDK/adb 的下载。
	goOK := isExecResolvable(e.goBin)
	report("go", e.goBin, goOK)
	if !goOK {
		fmt.Println("  ! go 未找到 —— 在 GoLand 配好 Go SDK 即可(agov 不代下 Go)")
	}

	if err := ensureNDK(e); err != nil {
		report("ndk", e.ndk, false)
		return err
	}
	report("ndk", e.ndk, true)

	if err := ensureADB(e); err != nil {
		report("adb", e.adb, false)
		return err
	}
	report("adb", e.adb, true)

	// garble 只在代码混淆构建(-g)时需要,且要 go;go 没找到就跳过,装不上也不致命。
	if goOK {
		if g, err := ensureGarble(*e); err != nil {
			fmt.Println("  ! garble  未就绪(仅代码混淆需要,可后补):", err)
		} else {
			report("garble", g, true)
		}
	}

	if goOK {
		fmt.Println("环境就绪 —— 现在可以「编译」/「运行」了。")
	} else {
		fmt.Println("Android 工具链(NDK/adb)就绪;Go 请在 GoLand 里配好后再「编译」。")
	}
	return nil
}

// ---- init ----

// cmdInit:无参 = 就地初始化当前工程(推荐,对标 AutoGo);带名字 = 在当前目录下建子项目。
func cmdInit(e env, args []string) error {
	if e.home == "" {
		return fmt.Errorf("找不到 SDK(设 AGOV_HOME 指向 agent-sdk 目录)")
	}
	// -demo:带上「每个能力怎么用」的可运行示例(demo/ 子包 + 分发器 main.go)。
	withDemo := false
	var rest []string
	for _, a := range args {
		if a == "-demo" || a == "--demo" {
			withDemo = true
			continue
		}
		rest = append(rest, a)
	}
	var proj string
	if len(rest) >= 1 {
		proj, _ = filepath.Abs(rest[0])
		must(os.MkdirAll(proj, 0o755))
	} else {
		proj, _ = os.Getwd()
	}
	return initProject(e, proj, withDemo)
}

// modelsReadme 放进新项目的 resources/models/README.md,说明模型布局与自定义方式。
const modelsReadme = "# 模型目录\n\n" +
	"端上 OCR / YOLO 走 ncnn 推理。**默认模型(OCR + yolov8n)在部署时由 SDK 自动打底提供,这里留空也能用。**\n" +
	"把你自己的模型放进对应子目录即可**覆盖**默认:\n\n" +
	"```\n" +
	"resources/models/\n" +
	"  ocr/           # 换 OCR:det.param/det.bin/rec.param/rec.bin(留空用默认)\n" +
	"  yolo/          # 换 YOLO:你的 .param/.bin(+ 可选 labels.txt,每行一个类名)\n" +
	"```\n\n" +
	"YOLO 用法(代码里用 files.Path 取设备路径):\n\n" +
	"```go\n" +
	"y := yolo.New(\"v8\", 2,\n" +
	"    files.Path(\"models/yolo/best.param\"),\n" +
	"    files.Path(\"models/yolo/best.bin\"),\n" +
	"    files.Path(\"models/yolo/labels.txt\"))\n" +
	"```\n\n" +
	"格式必须是 ncnn 的 .param/.bin;从 YOLO 的 .pt/ONNX 转 ncnn 后放进来即可。\n"

// initProject 幂等地把 proj 变成/补成 agov 项目:go.mod(require+replace ./sdk + go>=1.25.1)、
// main.go(缺才建,不覆盖用户代码)、./sdk 空壳、resources/META-INF、resources/models 结构。
func initProject(e env, proj string, withDemo bool) error {
	name := filepath.Base(proj)
	if err := ensureGoMod(proj, name); err != nil {
		return err
	}
	// main.go:缺才建极简示例,不覆盖用户已有代码。
	// 【不用 demo 的分发器 main.go】—— 它 import 全部 14 个 demo 子包,会让 agov run 去跑全部测试,
	// 还可能触发个别能力的重活/崩溃。demo/ 只作参考,主入口保持极简。
	mainGo := filepath.Join(proj, "main.go")
	if !fileExists(mainGo) {
		writeFile(mainGo, `package main

import (
	"fmt"

	"gomaton.dev/sdk/device"
)

func main() {
	width, height, dpi, rotation := device.GetDisplayInfo()
	fmt.Printf("v3 SDK：%s %s，Android %s (API %d)\n", device.Brand, device.Model, device.Release, device.SdkInt)
	fmt.Printf("主屏：%d × %d，DPI %d，旋转 %d\n", width, height, dpi, rotation)
}
`)
	}
	// ./sdk 空壳:缺才铺(补全用)
	if !dirExists(filepath.Join(proj, "sdk")) {
		if err := copyTree(e.stub, filepath.Join(proj, "sdk"), nil); err != nil {
			return err
		}
	}
	// demo:只带 demo/ 文件夹作「每个能力怎么用」的参考示例(缺才铺;子包相对 import 的模块名改写成本项目名)。
	// 不进二进制(main.go 不 import 它),纯参考。
	if withDemo {
		if src := resolveDemo(e); src != "" && !dirExists(filepath.Join(proj, "demo")) {
			if err := copyDemo(src, filepath.Join(proj, "demo"), "testdemoSDK", name); err != nil {
				return err
			}
		}
	}
	// resources/META-INF
	must(os.MkdirAll(filepath.Join(proj, "resources", "META-INF"), 0o755))
	if !fileExists(filepath.Join(proj, "resources", "META-INF", "autogov.toml")) {
		writeFile(filepath.Join(proj, "resources", "META-INF", "autogov.toml"),
			"appPackage=\"com.autogov."+name+"\"\nappName=\""+name+"\"\n")
	}
	// resources/models:给出结构 + 说明,让用户在 IDE 里一眼看到模型放哪。
	// OCR/YOLO 默认在部署时由内嵌 SDK 打底提供;把自定义模型放这里即覆盖。
	must(os.MkdirAll(filepath.Join(proj, "resources", "models", "yolo"), 0o755))
	if !fileExists(filepath.Join(proj, "resources", "models", "README.md")) {
		writeFile(filepath.Join(proj, "resources", "models", "README.md"), modelsReadme)
	}
	if !fileExists(filepath.Join(proj, "resources", "models", "yolo", ".gitkeep")) {
		writeFile(filepath.Join(proj, "resources", "models", "yolo", ".gitkeep"), "")
	}
	if !fileExists(filepath.Join(proj, ".gitignore")) {
		// 忽略模型二进制(体积大),但保留 README/.gitkeep 让目录结构进版本库
		writeFile(filepath.Join(proj, ".gitignore"),
			"/build/\n/resources/libs/*/lib*.so\n/resources/models/**/*.param\n/resources/models/**/*.bin\n")
	}
	fmt.Printf("已初始化 agov 项目:%s\n  直接可运行:agov run(原生库/模型由内嵌 SDK 自动提供,只管写代码)\n", proj)
	return nil
}

// ensureGoMod 保证 go.mod 存在且接上 SDK(require+replace ./sdk)、go 指令 >=1.25.1。幂等。
func ensureGoMod(proj, name string) error {
	gomod := filepath.Join(proj, "go.mod")
	if !fileExists(gomod) {
		writeFile(gomod, "module "+name+"\n\ngo 1.25.1\n\nrequire gomaton.dev/sdk v0.0.0\n\nreplace gomaton.dev/sdk => ./sdk\n")
		return nil
	}
	b, err := os.ReadFile(gomod)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	hasGo, hasSDK := false, false
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "go ") {
			hasGo = true
			if goLess(strings.TrimSpace(strings.TrimPrefix(t, "go ")), "1.25") {
				lines[i] = "go 1.25.1"
			}
		}
		if strings.Contains(t, "gomaton.dev/sdk") {
			hasSDK = true
		}
	}
	out := strings.Join(lines, "\n")
	if !hasGo {
		out += "\ngo 1.25.1\n"
	}
	if !hasSDK {
		out += "\nrequire gomaton.dev/sdk v0.0.0\nreplace gomaton.dev/sdk => ./sdk\n"
	}
	return os.WriteFile(gomod, []byte(out), 0o644)
}

// goLess 比较 go 版本 a < b(只看 major.minor)。
func goLess(a, b string) bool {
	pa, pb := verNums(a), verNums(b)
	for i := 0; i < 2; i++ {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return false
}

func verNums(s string) [2]int {
	var out [2]int
	parts := strings.Split(s, ".")
	for i := 0; i < 2 && i < len(parts); i++ {
		n := 0
		for _, c := range parts[i] {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		out[i] = n
	}
	return out
}

// ---- build ----

// buildOpts 解析 -t/-g。
type buildOpts struct {
	abi        string
	garble     bool
	debug      bool
	fast       bool
	jni        bool
	fresh      bool
	onlyUsedSo bool
	embedSo    bool
	apkShell   string
	serial     string
	proj       string
}

func parseOpts(args []string) buildOpts {
	o := buildOpts{} // abi 空 = 自动探测设备 ABI(见 resolveAbi)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-t":
			if i+1 < len(args) {
				i++
				o.abi = args[i]
			}
		case "-s":
			if i+1 < len(args) {
				i++
				o.serial = args[i]
			}
		case "-g":
			o.garble = true
		case "-fresh":
			o.fresh = true
		case "-debug":
			o.debug = true
		case "-d":
			o.fast = true
		case "-only-used-so":
			o.onlyUsedSo = true
		case "-e":
			o.embedSo = true
		case "-apk-shell":
			if i+1 < len(args) {
				i++
				o.apkShell = args[i]
			}
		case "-jni":
			o.jni = true
		default:
			if !strings.HasPrefix(args[i], "-") && o.proj == "" {
				o.proj = args[i]
			}
		}
	}
	if o.proj == "" {
		o.proj, _ = os.Getwd()
	}
	o.proj, _ = filepath.Abs(o.proj)
	if strings.EqualFold(filepath.Base(o.proj), "sdk") && fileExists(filepath.Join(filepath.Dir(o.proj), "go.mod")) {
		if raw, err := os.ReadFile(filepath.Join(o.proj, "go.mod")); err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				t := strings.TrimSpace(line)
				if t == "module gomaton.dev/sdk" || strings.HasPrefix(t, "module gomaton.dev/sdk ") {
					o.proj = filepath.Dir(o.proj)
					break
				}
			}
		}
	}
	return o
}

func triple(abi string) (goarch, tri string, err error) {
	switch abi {
	case "arm64-v8a":
		return "arm64", "aarch64-linux-android21", nil
	case "x86_64":
		return "amd64", "x86_64-linux-android21", nil
	case "x86":
		return "386", "i686-linux-android21", nil
	}
	return "", "", fmt.Errorf("未知 abi: %s", abi)
}

// resolveLibs 原生库目录:项目 resources/libs/<abi> 优先(含 libagovkit.so),否则回退内嵌 home/libs/<abi>。
// 这样 agov init 出来的空项目也能直接编译运行——库由内嵌 home 提供,用户只写代码。
var requiredNativeLibraries = []string{"libyolo.so", "libppocr.so"}

func resolveLibs(e env, proj, abi string) (string, error) {
	var failures []string
	for _, d := range []string{
		filepath.Join(proj, "resources", "libs", abi),
		filepath.Join(e.home, "libs", abi),
		filepath.Join(e.home, "resources", "libs", abi),
		filepath.Join(filepath.Dir(e.home), "apps", "sdk", "examples", "resources", "libs", abi),
	} {
		var missing []string
		for _, lib := range requiredNativeLibraries {
			if !fileExists(filepath.Join(d, lib)) {
				missing = append(missing, lib)
			}
		}
		if len(missing) == 0 {
			return d, nil
		}
		failures = append(failures, fmt.Sprintf("%s 缺少 %s", d, strings.Join(missing, ", ")))
	}
	return "", fmt.Errorf("%s 原生库不完整: %s", abi, strings.Join(failures, "; "))
}

// resolveModelsBase 内嵌默认模型目录(OCR/YOLO 打底,部署时先推它再让项目覆盖)。
// home/models 优先(插件分发里带);dev 下回退同级 agent/resources/models(带默认 ocr + yolov8n)。
func resolveModelsBase(e env) string {
	if p := filepath.Join(e.home, "models"); dirExists(p) {
		if es, _ := os.ReadDir(p); len(es) > 0 {
			return p
		}
	}
	if p := filepath.Join(filepath.Dir(e.home), "agent", "resources", "models"); dirExists(p) {
		return p
	}
	return ""
}

// detectAbi 探测已连接设备的 CPU ABI(getprop);取不到或不是我们支持的三种返回 ""。
func detectAbi(e env, serial string) string {
	a := []string{}
	if serial != "" {
		a = append(a, "-s", serial)
	}
	a = append(a, "shell", "getprop ro.product.cpu.abi")
	out, err := backgroundCommand(e.adb, a...).Output()
	if err != nil {
		return ""
	}
	abi := strings.TrimSpace(string(out))
	switch abi {
	case "arm64-v8a", "x86_64", "x86":
		return abi
	}
	return ""
}

// deviceOnline 是否有一台在线设备(serial 为空=任意一台;否则匹配序列号)。
func deviceOnline(e env, serial string) bool {
	out, _ := backgroundCommand(e.adb, "devices").Output()
	for _, ln := range strings.Split(string(out), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "List of devices") {
			continue
		}
		f := strings.Fields(ln)
		if len(f) >= 2 && f[1] == "device" && (serial == "" || f[0] == serial) {
			return true
		}
	}
	return false
}

func waitOnline(e env, serial string, secs int) bool {
	for i := 0; i < secs; i++ {
		if deviceOnline(e, serial) {
			return true
		}
		time.Sleep(time.Second)
	}
	return deviceOnline(e, serial)
}

// deviceEntry 是 `adb devices` 里的一行:序列号 + 状态。
type deviceEntry struct{ serial, state string }

// listDevices 解析 `adb devices` 的所有条目。
func listDevices(e env) []deviceEntry {
	out, _ := backgroundCommand(e.adb, "devices").Output()
	var ds []deviceEntry
	for _, ln := range strings.Split(string(out), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "List of devices") {
			continue
		}
		if f := strings.Fields(ln); len(f) >= 2 {
			ds = append(ds, deviceEntry{f[0], f[1]})
		}
	}
	return ds
}

// onlineSerials 返回处于 "device" 在线态的序列号。
func onlineSerials(e env) []string {
	var s []string
	for _, d := range listDevices(e) {
		if d.state == "device" {
			s = append(s, d.serial)
		}
	}
	return s
}

// pruneGhosts 清掉 TCP 幽灵条目(ip:port 且非在线态)——多是重复 `adb connect` 给已连设备造出的
// offline 僵尸;留着会让不带 -s 的命令报 "more than one device",并把 deviceOnline 判断搅乱。
func pruneGhosts(e env) {
	for _, d := range listDevices(e) {
		if d.state != "device" && strings.Contains(d.serial, ":") {
			run(backgroundCommand(e.adb, "disconnect", d.serial))
		}
	}
}

// resolveSerial 未显式 -s 时,自动锁定到唯一在线设备,让后续所有 adb 命令都带 -s,
// 避免多设备/幽灵共存时的 "more than one device"。多台在线则真机优先于 emulator。
func resolveSerial(e env, o *buildOpts) {
	if o.serial != "" {
		return
	}
	on := onlineSerials(e)
	if len(on) == 1 {
		o.serial = on[0]
		return
	}
	if len(on) > 1 {
		for _, s := range on {
			if !strings.HasPrefix(s, "emulator-") && !strings.Contains(s, ":") {
				o.serial = s
				return
			}
		}
		o.serial = on[0]
	}
}

// ensureDevice 保证有在线设备——离线就【自动恢复】(reconnect / 重启 adb / 连常见模拟器端口),
// 让用户不必手动折腾 adb。都恢复不了才报错。
func ensureDevice(e env, serial string) error {
	pruneGhosts(e) // 先清 offline 幽灵,免得僵尸条目把判断和后续命令搅乱
	if deviceOnline(e, serial) {
		return nil
	}
	fmt.Fprintln(progress, "== 设备离线,自动恢复 adb …")
	run(backgroundCommand(e.adb, "reconnect", "offline"))
	if waitOnline(e, serial, 3) {
		pruneGhosts(e)
		return nil
	}
	// 只有【完全没有在线设备】时才重启 server + 连模拟器端口;否则会给已连设备造 offline 幽灵。
	if len(onlineSerials(e)) == 0 {
		run(backgroundCommand(e.adb, "kill-server"))
		run(backgroundCommand(e.adb, "start-server"))
		for _, p := range []string{
			"127.0.0.1:62001", "127.0.0.1:62025", "127.0.0.1:62026", "127.0.0.1:62027", // Nox
			"127.0.0.1:5555", "127.0.0.1:5557", "127.0.0.1:21503", "127.0.0.1:7555", // 雷电/MuMu/通用
		} {
			run(backgroundCommand(e.adb, "connect", p))
		}
	}
	// 显式给了 TCP 序列号(ip:port)才主动 connect;USB 序列号 connect 无意义
	if serial != "" && strings.Contains(serial, ":") {
		run(backgroundCommand(e.adb, "connect", serial))
	}
	ok := waitOnline(e, serial, 6)
	pruneGhosts(e) // 连端口可能又造了幽灵,收尾再清一次
	if ok {
		return nil
	}
	return fmt.Errorf("没有在线设备。确认模拟器/真机已启动;真机需授权 USB 调试。可点「连接设备」查看")
}

// resolveAbi 定 o.abi:显式 -t 优先;否则探测设备;都没有回退 arm64-v8a。
func resolveAbi(e env, o *buildOpts) {
	if o.abi != "" {
		return
	}
	if d := detectAbi(e, o.serial); d != "" {
		o.abi = d
		fmt.Fprintln(progress, "== 自动选用设备 ABI:", d)
		return
	}
	o.abi = "arm64-v8a"
}

// cmdBuild 换身编译,返回产物二进制路径。
func cmdBuild(e env, args []string) (string, error) {
	o := parseOpts(args)
	if abis, isApk, err := parseApkTarget(o.abi); isApk {
		if err != nil {
			return "", err
		}
		return cmdBuildApk(e, o, abis)
	}
	resolveAbi(e, &o)
	return buildWith(e, o)
}

// buildWith 用已定好的 buildOpts 换身编译。
func buildWith(e env, o buildOpts) (string, error) {
	if _, _, err := androidTargetSpec(o.abi); err != nil || o.jni {
		return "", fmt.Errorf("unsupported Android build target: abi=%s debug=%v jni=%v garble=%v", o.abi, o.debug, o.jni, o.garble)
	}
	root := filepath.Join(e.home, "v3")
	if !dirExists(filepath.Join(root, "android", "java")) && dirExists(filepath.Join(e.home, "android", "java")) {
		root = e.home
	}
	output := filepath.Join(o.proj, "build", o.abi, filepath.Base(o.proj))
	if o.debug {
		output = filepath.Join(o.proj, "build", o.abi, "debug", filepath.Base(o.proj))
	}
	libs, err := resolveLibs(e, o.proj, o.abi)
	if err != nil {
		return "", err
	}
	if err := buildAndroidNative(e, o, root, output, libs); err != nil {
		return "", err
	}
	return output, nil
}

// ---- deploy / run / stop ----

func (o buildOpts) adbArgs(rest ...string) []string {
	var a []string
	if o.serial != "" {
		a = append(a, "-s", o.serial)
	}
	return append(a, rest...)
}

func cmdDeploy(e env, args []string) error {
	o := parseOpts(args)
	if o.jni && (o.debug || o.garble) {
		return fmt.Errorf("-jni 不能和 -debug 或 -g 一起使用")
	}
	if err := ensureDevice(e, o.serial); err != nil {
		return err
	}
	resolveSerial(e, &o) // 锁定唯一在线设备,后续 adb 命令统一带 -s
	if o.fresh && o.abi == "" {
		o.abi = detectAbi(e, o.serial)
		if o.abi == "" {
			return fmt.Errorf("无法确认目标设备的 Android ABI")
		}
		fmt.Fprintln(progress, "== 自动选用设备 ABI:", o.abi)
	} else {
		resolveAbi(e, &o)
	}
	outDir := filepath.Join(o.proj, "build", o.abi)
	if o.debug {
		outDir = filepath.Join(outDir, "debug")
	} else if o.jni {
		outDir = filepath.Join(outDir, "jni")
	}
	bin := filepath.Join(outDir, filepath.Base(o.proj))
	if o.fresh {
		fmt.Fprintln(progress, "== 本机 SDK:", e.sdkReal)
	}
	if o.fresh || !fileExists(bin) {
		var err error
		if bin, err = buildWith(e, o); err != nil {
			return err
		}
	}
	return deploy(e, o, bin)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func deploy(e env, o buildOpts, bin string) error {
	if _, err := ensureInspectorConfig(o.proj); err != nil {
		return err
	}
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	libsDir, err := resolveLibs(e, o.proj, o.abi)
	if err != nil {
		return err
	}
	libs, err := filepath.Glob(filepath.Join(libsDir, "*.so"))
	if err != nil {
		return err
	}
	if err := validateAndroidELF(o.abi, bin, libs); err != nil {
		return err
	}

	files := []resourceFile{{bin, name}, {filepath.Join(o.proj, "build", ".agov-inspector.json"), "resources/.agov-inspector.json"}}
	for _, lib := range libs {
		files = append(files, resourceFile{lib, "libs/" + filepath.Base(lib)})
	}
	res := filepath.Join(o.proj, "resources")
	if dirExists(res) {
		entries, err := resourceFiles(res)
		if err != nil {
			return fmt.Errorf("读取项目资源: %w", err)
		}
		for _, f := range entries {
			if !strings.HasPrefix(f.relative, "libs/") && !strings.HasPrefix(f.relative, "models/") {
				files = append(files, resourceFile{f.local, "resources/" + f.relative})
			}
		}
	}
	models := map[string]resourceFile{}
	for _, dir := range []string{resolveModelsBase(e), filepath.Join(res, "models")} {
		if dir == "" || !dirExists(dir) {
			continue
		}
		entries, err := resourceFiles(dir)
		if err != nil {
			return fmt.Errorf("读取模型资源: %w", err)
		}
		for _, f := range entries {
			relative := "resources/models/" + f.relative
			models[relative] = resourceFile{f.local, relative}
		}
	}
	for _, f := range models {
		files = append(files, f)
	}
	if dex := filepath.Join(e.sdkReal, "internal", "bridge", "utils.dex"); fileExists(dex) {
		files = append(files, resourceFile{dex, "utils.dex"})
	} else if o.jni {
		return fmt.Errorf("JNI 运行需要 SDK 的 utils.dex: %s", dex)
	}
	return deployBundle(e, o, dev, name, files)
}

func stopCommand(name string) string {
	pattern := "^(([.]/|" + regexp.QuoteMeta("/data/local/tmp/"+name+"/") + ")" + regexp.QuoteMeta(name) + "|" + regexp.QuoteMeta("agov-jni-"+name) + ")( |$)"
	return "status=0; pkill -f -- " + shellQuote(pattern) + " || status=$?; [ \"$status\" -le 1 ] || exit \"$status\""
}

type remoteExitError struct{ code int }

func (e *remoteExitError) Error() string {
	return fmt.Sprintf("设备运行失败，adb shell 退出码 %d", e.code)
}

func runDeviceProcess(cmd *exec.Cmd) error {
	err := stream(cmd)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return &remoteExitError{code: exit.ExitCode()}
	}
	return err
}

func cmdRun(e env, args []string) error {
	o := parseOpts(args)
	if isIOSDeviceSerial(o.serial) || strings.EqualFold(o.abi, "ios") {
		iosArgs := []string{"run"}
		if o.serial != "" {
			iosArgs = append(iosArgs, "-s", o.serial)
		}
		return cmdNativeIOS("run", "", "", iosArgs)
	}
	if o.fast {
		return cmdRunFast(e, o)
	}
	if err := ensureDevice(e, o.serial); err != nil {
		return err
	}
	resolveSerial(e, &o) // 锁定唯一在线设备,后续 adb 命令统一带 -s
	resolveAbi(e, &o)
	bin, err := buildWith(e, o)
	if err != nil {
		return err
	}
	if err := deploy(e, o, bin); err != nil {
		return err
	}
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	progress = os.Stdout // Stream the script output directly from this point.
	command := shellQuote("./" + name)
	if o.jni {
		command = "/system/bin/app_process " + shellQuote("-Djava.class.path="+dev+"/utils.dex") +
			" / " + shellQuote("--nice-name=agov-jni-"+name) +
			" com.autogov.utils.Utils sdk-jni " + shellQuote(dev+"/"+name)
	}
	line := "cd " + shellQuote(dev) + " && LD_LIBRARY_PATH=" + shellQuote(dev+"/libs") +
		" AGOV_RES=" + shellQuote(dev+"/resources") + " exec " + command
	return runDeviceProcess(backgroundCommand(e.adb, o.adbArgs("shell", "-T", line)...))
}

func cmdStop(e env, args []string) error {
	o := parseOpts(args)
	pruneGhosts(e)
	resolveSerial(e, &o) // 多设备/幽灵时也能精确停到目标设备
	name := filepath.Base(o.proj)
	fmt.Fprintln(progress, "== stop", name)
	return stream(backgroundCommand(e.adb, o.adbArgs("shell", stopCommand(name))...))
}

// ---- 工具 ----

func stream(cmd *exec.Cmd) error {
	if progress == io.Discard {
		output, err := cmd.CombinedOutput()
		if err != nil && len(output) != 0 {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
		}
		return err
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// run 跑一条不关心输出的 adb 命令。stdio 必须指向真实的 NUL 文件句柄,不能用 io.Discard:
// io.Discard 会让 exec 在内部开管道 + 拷贝协程,一旦该命令 fork 出常驻 adb server,
// server 继承管道写端不放,cmd.Wait() 永远等不到 EOF → 卡死(尤其自愈里的 start-server)。
func run(cmd *exec.Cmd) {
	if devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0); err == nil {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, devnull, devnull
		_ = cmd.Run()
		_ = devnull.Close()
		return
	}
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	_ = cmd.Run()
}

// startAdbDetached 预启动 adb 常驻服务,把它的 stdio 指向 NUL(而非 agov 自己的输出管道),
// 这样后续任何 adb push/shell 都只是连上已有 server 的短命客户端,退出即释放句柄,agov 收尾不再卡。
func startAdbDetached(adb string) {
	if adb == "" {
		return
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return
	}
	defer devnull.Close()
	cmd := backgroundCommand(adb, "start-server")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, devnull, devnull
	_ = cmd.Run()
}

func copyTree(src, dst string, skipDir map[string]bool) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if info.IsDir() {
			if skipDir != nil && skipDir[info.Name()] {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
}

// resolveDemo 定位 demo 模板目录:插件分发里 home/demo;dev 回退 home/testdemoSDK/demo。
func resolveDemo(e env) string {
	if p := filepath.Join(e.home, "demo"); dirExists(p) {
		return p
	}
	for _, p := range []string{
		filepath.Join(e.home, "examples", "demo"),
		filepath.Join(filepath.Dir(e.home), "apps", "sdk", "examples", "demo"),
	} {
		if dirExists(p) {
			return p
		}
	}
	return ""
}

// copyDemo 拷贝 demo 模板到新项目,并把 .go 里的模块名 oldMod 改写为 newMod
// (demo 子包互相 import 用模块相对路径,如 testdemoSDK/demo/tk → <项目名>/demo/tk)。
func copyDemo(src, dst, oldMod, newMod string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(p, ".go") {
			b = []byte(strings.ReplaceAll(string(b), oldMod, newMod))
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
}

func firstExist(cands ...string) string {
	for _, c := range cands {
		if c == "" {
			continue
		}
		if fileExists(c) || dirExists(c) {
			return c
		}
	}
	// 都不存在时返回最后一个(可能是 PATH 名如 "go"/"adb")
	for i := len(cands) - 1; i >= 0; i-- {
		if cands[i] != "" {
			return cands[i]
		}
	}
	return ""
}

func which(name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

func isExecResolvable(p string) bool {
	if p == "" {
		return false
	}
	if fileExists(p) {
		return true
	}
	_, err := exec.LookPath(p)
	return err == nil
}

func fileExists(p string) bool { fi, err := os.Stat(p); return err == nil && !fi.IsDir() }
func dirExists(p string) bool  { fi, err := os.Stat(p); return err == nil && fi.IsDir() }

func writeFile(p, s string) {
	must(os.MkdirAll(filepath.Dir(p), 0o755))
	must(os.WriteFile(p, []byte(s), 0o644))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "agov:", err)
		os.Exit(1)
	}
}
