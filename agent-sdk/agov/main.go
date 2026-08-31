// agov —— autogov SDK 的 CLI 内核(对标 AutoGo 的 ag)。
// IDE 插件是零逻辑壳,所有编译/部署/运行都调这个可执行文件。
//
// 命令:
//
//	agov init <name>              新建用户项目(模板 + 释放 stub 空壳 + resources 布局)
//	agov build [-t abi] [-g]      换身(replace→自包含 sdk 真身)+ NDK 交叉编译 → build/<abi>/<name>
//	agov run   [-t abi] [-s dev]  build + deploy + 起进程 + 跟日志(= IDE 的 F7)
//	agov stop  [-s dev]           按名停止设备上的进程(= F8)
//	agov deploy [-t abi] [-s dev] 推 libs + resources + utils.dex + 二进制到 /data/local/tmp/<name>/
//	agov devices                  列设备(adb devices)
//	agov doctor                   自检 go / NDK / adb / sdk / libagovkit
//	agov version
//
// 路径可用环境变量覆盖:AGOV_HOME(agent-sdk 目录)/ AGOV_GO / AGOV_NDK / AGOV_ADB。
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const version = "0.1.0"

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

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	e := resolveEnv()
	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(e, os.Args[2:])
	case "build":
		_, err = cmdBuild(e, os.Args[2:])
	case "run":
		err = cmdRun(e, os.Args[2:])
	case "stop":
		err = cmdStop(e, os.Args[2:])
	case "deploy":
		err = cmdDeploy(e, os.Args[2:])
	case "devices":
		err = stream(exec.Command(e.adb, "devices", "-l"))
	case "doctor":
		err = cmdDoctor(e)
	case "version", "-v", "--version":
		fmt.Println("agov", version)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "agov: "+err.Error())
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `agov `+version+` —— autogov SDK CLI
  agov init <name>              新建项目
  agov build [-t abi] [-g]      编译
  agov run   [-t abi] [-s dev]  编译 + 部署 + 运行(跟日志)
  agov stop  [-s dev]           停止
  agov deploy [-t abi] [-s dev] 部署
  agov devices                  列设备
  agov doctor                   自检
  agov version
`)
}

// ---- 环境解析 ----

func resolveEnv() env {
	var e env
	e.home = findHome()
	e.repo = filepath.Dir(e.home)
	e.sdkReal = filepath.Join(e.home, "sdk")
	e.stub = filepath.Join(e.home, "stub")
	e.goBin = firstExist(os.Getenv("AGOV_GO"), which("go"), `C:\Program Files\Go\bin\go.exe`, "go")
	e.ndk = firstExist(os.Getenv("AGOV_NDK"), `C:\Users\Public\android-ndk-r27c`)
	e.adb = firstExist(os.Getenv("AGOV_ADB"), filepath.Join(e.repo, "tools", "adb", "adb.exe"), which("adb"), "adb")
	return e
}

// findHome 找 agent-sdk 目录(含 sdk/go.mod 与 stub/go.mod):env AGOV_HOME → 可执行文件旁 → 逐级上溯 cwd。
func findHome() string {
	if h := os.Getenv("AGOV_HOME"); h != "" {
		return h
	}
	var cands []string
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		cands = append(cands, d, filepath.Dir(d), filepath.Join(d, "agent-sdk"))
	}
	if cwd, err := os.Getwd(); err == nil {
		for d := cwd; ; {
			cands = append(cands, d, filepath.Join(d, "agent-sdk"))
			p := filepath.Dir(d)
			if p == d {
				break
			}
			d = p
		}
	}
	for _, c := range cands {
		if fileExists(filepath.Join(c, "sdk", "go.mod")) && fileExists(filepath.Join(c, "stub", "go.mod")) {
			return c
		}
	}
	return "" // doctor 会报缺
}

// ---- doctor ----

func cmdDoctor(e env) error {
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
	check("ndk", e.ndk, dirExists(e.ndk))
	check("adb", e.adb, isExecResolvable(e.adb))
	if !ok {
		return fmt.Errorf("环境不完整(用 AGOV_HOME/AGOV_GO/AGOV_NDK/AGOV_ADB 覆盖路径)")
	}
	fmt.Println("  OK")
	return nil
}

// ---- init ----

func cmdInit(e env, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: agov init <name>")
	}
	name := args[0]
	if e.home == "" {
		return fmt.Errorf("找不到 SDK(设 AGOV_HOME 指向 agent-sdk 目录)")
	}
	proj, _ := filepath.Abs(name)
	if dirExists(proj) {
		return fmt.Errorf("目录已存在: %s", proj)
	}
	// go.mod
	must(os.MkdirAll(proj, 0o755))
	writeFile(filepath.Join(proj, "go.mod"),
		"module "+name+"\n\ngo 1.22\n\nrequire autogov.dev/sdk v0.0.0\n\nreplace autogov.dev/sdk => ./sdk\n")
	// main.go(像素坐标)
	writeFile(filepath.Join(proj, "main.go"),
		"package main\n\nimport (\n\t\"autogov.dev/sdk/app\"\n\t\"autogov.dev/sdk/motion\"\n\t\"autogov.dev/sdk/utils\"\n)\n\nfunc main() {\n\tmotion.Init()\n\tapp.Launch(\"com.android.settings\")\n\tutils.Sleep(1000)\n\tmotion.Tap(540, 960)\n\tutils.Log(\"done\")\n}\n")
	// stub 空壳 → ./sdk
	if err := copyTree(e.stub, filepath.Join(proj, "sdk"), nil); err != nil {
		return err
	}
	// resources 布局 + 提示
	for _, d := range []string{"resources/libs/arm64-v8a", "resources/models", "resources/META-INF"} {
		must(os.MkdirAll(filepath.Join(proj, d), 0o755))
	}
	writeFile(filepath.Join(proj, "resources", "META-INF", "autogov.toml"),
		"appPackage=\"com.autogov."+name+"\"\nappName=\""+name+"\"\n")
	writeFile(filepath.Join(proj, ".gitignore"), "/build/\n/resources/libs/*/lib*.so\n/resources/models/\n")
	fmt.Printf("已创建项目 %s\n  下一步:把 libagovkit/opencv/yolo/ppocr .so 放入 resources/libs/<abi>/,agov run\n", proj)
	return nil
}

// ---- build ----

// buildOpts 解析 -t/-g。
type buildOpts struct {
	abi    string
	garble bool
	serial string
	proj   string
}

func parseOpts(args []string) buildOpts {
	o := buildOpts{abi: "arm64-v8a"}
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

// cmdBuild 换身编译,返回产物二进制路径。
func cmdBuild(e env, args []string) (string, error) {
	o := parseOpts(args)
	if e.home == "" {
		return "", fmt.Errorf("找不到 SDK(设 AGOV_HOME)")
	}
	name := filepath.Base(o.proj)
	goarch, tri, err := triple(o.abi)
	if err != nil {
		return "", err
	}
	projLibs := filepath.Join(o.proj, "resources", "libs", o.abi)
	if !fileExists(filepath.Join(projLibs, "libagovkit.so")) {
		return "", fmt.Errorf("缺 %s\\libagovkit.so(先构建原生库 sdk/native/build-kit.ps1 -Abi %s)", projLibs, o.abi)
	}
	// 临时目录换身
	tmp := filepath.Join(os.TempDir(), "agov-build", name)
	_ = os.RemoveAll(tmp)
	must(os.MkdirAll(tmp, 0o755))
	if err := copyTree(o.proj, tmp, map[string]bool{"build": true, "resources": true, "sdk": true, ".git": true, ".idea": true}); err != nil {
		return "", err
	}
	// go.mod:替换 replace autogov.dev/sdk => 自包含真身
	gomod := filepath.Join(tmp, "go.mod")
	txt, err := os.ReadFile(gomod)
	if err != nil {
		return "", fmt.Errorf("读 go.mod: %w", err)
	}
	var keep []string
	for _, ln := range strings.Split(string(txt), "\n") {
		if !strings.Contains(ln, "replace") || !strings.Contains(ln, "autogov.dev/sdk") {
			keep = append(keep, ln)
		}
	}
	realSl := filepath.ToSlash(e.sdkReal)
	out := strings.TrimRight(strings.Join(keep, "\n"), "\n") + "\nreplace autogov.dev/sdk => " + realSl + "\n"
	must(os.WriteFile(gomod, []byte(out), 0o644))

	// NDK 编译
	outDir := filepath.Join(o.proj, "build", o.abi)
	must(os.MkdirAll(outDir, 0o755))
	bin := filepath.Join(outDir, name)
	tc := filepath.Join(e.ndk, "toolchains", "llvm", "prebuilt", "windows-x86_64", "bin")
	libSl := filepath.ToSlash(projLibs)
	goBuild := "build"
	buildArgs := []string{"build", "-trimpath", "-ldflags", "-s -w", "-o", bin, "."}
	_ = goBuild
	cmd := exec.Command(e.goBin, buildArgs...)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(),
		"CGO_ENABLED=1", "GOOS=android", "GOARCH="+goarch,
		"CC="+filepath.Join(tc, tri+"-clang.cmd"),
		"CXX="+filepath.Join(tc, tri+"-clang++.cmd"),
		"CGO_LDFLAGS=-L"+libSl+" -lagovkit -lopencv_java4 -lyolo -lppocr -llog",
	)
	fmt.Printf("== build %s [%s]\n", name, o.abi)
	if err := stream(cmd); err != nil {
		return "", fmt.Errorf("go build 失败: %w", err)
	}
	if fi, err := os.Stat(bin); err == nil {
		fmt.Printf("   -> %s (%.2f MB)\n", bin, float64(fi.Size())/1024/1024)
	}
	if o.garble {
		fmt.Println("   (注:-g garble 尚未接入,产物未混淆)")
	}
	return bin, nil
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
	bin := filepath.Join(o.proj, "build", o.abi, filepath.Base(o.proj))
	if !fileExists(bin) {
		var err error
		if bin, err = cmdBuild(e, args); err != nil {
			return err
		}
	}
	return deploy(e, o, bin)
}

func deploy(e env, o buildOpts, bin string) error {
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	projLibs := filepath.Join(o.proj, "resources", "libs", o.abi)
	res := filepath.Join(o.proj, "resources")
	run(exec.Command(e.adb, o.adbArgs("shell", "mkdir -p "+dev+"/libs "+dev+"/resources")...))
	fmt.Println("== deploy libs")
	libs, _ := filepath.Glob(filepath.Join(projLibs, "*.so"))
	for _, l := range libs {
		run(exec.Command(e.adb, o.adbArgs("push", l, dev+"/libs/"+filepath.Base(l))...))
	}
	if dirExists(res) {
		entries, _ := os.ReadDir(res)
		for _, en := range entries {
			if en.Name() == "libs" {
				continue
			}
			run(exec.Command(e.adb, o.adbArgs("push", filepath.Join(res, en.Name()), dev+"/resources/")...))
		}
	}
	// utils.dex(框架桥,agent 编译产物,以 dex 二进制随 SDK 走)
	dex := filepath.Join(e.sdkReal, "internal", "bridge", "utils.dex")
	if fileExists(dex) {
		run(exec.Command(e.adb, o.adbArgs("push", dex, "/data/local/tmp/utils.dex")...))
	}
	run(exec.Command(e.adb, o.adbArgs("shell", "pkill -f "+dev+"/"+name+" >/dev/null 2>&1; true")...))
	run(exec.Command(e.adb, o.adbArgs("push", bin, dev+"/"+name)...))
	run(exec.Command(e.adb, o.adbArgs("shell", "chmod 755 "+dev+"/"+name)...))
	fmt.Println("   ->", dev)
	return nil
}

func cmdRun(e env, args []string) error {
	o := parseOpts(args)
	bin, err := cmdBuild(e, args)
	if err != nil {
		return err
	}
	if err := deploy(e, o, bin); err != nil {
		return err
	}
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	fmt.Println("== run", dev+"/"+name)
	line := "cd " + dev + " && LD_LIBRARY_PATH=" + dev + "/libs AGOV_RES=" + dev + "/resources ./" + name + "; echo EXIT=$?"
	return stream(exec.Command(e.adb, o.adbArgs("shell", line)...))
}

func cmdStop(e env, args []string) error {
	o := parseOpts(args)
	name := filepath.Base(o.proj)
	dev := "/data/local/tmp/" + name
	fmt.Println("== stop", name)
	return stream(exec.Command(e.adb, o.adbArgs("shell", "pkill -f "+dev+"/"+name+"; echo stopped")...))
}

// ---- 工具 ----

func stream(cmd *exec.Cmd) error {
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func run(cmd *exec.Cmd) { cmd.Stdout, cmd.Stderr = io.Discard, io.Discard; _ = cmd.Run() }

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
