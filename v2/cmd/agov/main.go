// agov —— AutoAgent 构建器（最小可用版）。
//
// 子命令：
//
//	agov init  [-dir .]            从内置模板生成一个安卓项目
//	agov build [-project .] [-abi arm64-v8a] [-out bin/app] [-real <真身SDK目录>] [-ndk <NDK目录>]
//	agov run   [-serial <设备>] [-bin bin/app]
//
// 设计要点：
//   - 公开壳（github.com/TuCoke/agov-sdk）只用于编译期检查；
//     build 时把真身复制到临时目录、把真身的 module 行改成项目 require 的路径，
//     再用 -modfile 注入 replace，不修改用户项目里的任何文件。
//   - 依赖内置工具链：NDK clang（<exe>/../toolchains/android/ndk）。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const sdkModule = "github.com/TuCoke/agov-sdk"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(os.Args[2:])
	case "build":
		err = cmdBuild(os.Args[2:])
	case "run":
		err = cmdRun(os.Args[2:])
	case "deploy":
		err = cmdDeploy(os.Args[2:])
	case "sync-resources":
		err = cmdDeploy(os.Args[2:])
	case "debug":
		err = cmdDebug(os.Args[2:])
	case "devices":
		err = cmdDevices(os.Args[2:])
	case "-h", "--help", "help":
		usage()
		return
	default:
		err = fmt.Errorf("未知子命令 %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "agov:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`agov —— AutoAgent 构建器

  agov init  [-dir .]                 生成安卓项目（模板来自 <exe>/../templates/android-app）
  agov build [-project .] [-abi arm64-v8a] [-out bin/app] [-real SDK] [-ndk NDK]
  agov run   [-serial SERIAL] [-bin bin/app]
                                        推二进制 + .so + 全量 resources 后启动（设 AGOV_RES）
  agov deploy [-serial SERIAL] [-project .] [-abi arm64-v8a]
                                        只同步 resources 与 .so（不重启程序）
  agov sync-resources                 同 deploy（兼容 IDE 新配置）
  agov debug  [-serial SERIAL] [-t arm64-v8a]
                                        调试构建（-N -l，保留符号）并部署运行
  agov devices                        列出 adb 设备

  说明：-t 与 -abi 等价；agov run 不给 -bin 时会先自动构建。`)
}

// exeDir 返回 agov.exe 所在目录（便携布局的根）。
func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return wd
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return filepath.Dir(p)
}

// resolveToolchain 在若干候选位置里找目录。
func resolveToolchain(flagVal string, rel ...string) (string, error) {
	if flagVal != "" {
		if st, err := os.Stat(flagVal); err == nil && st.IsDir() {
			return flagVal, nil
		}
		return "", fmt.Errorf("目录不存在: %s", flagVal)
	}
	root := exeDir()
	for _, r := range rel {
		p := filepath.Join(root, r)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p, nil
		}
		// 再往上一层找（agov.exe 在 toolchains/agov 下时）
		p2 := filepath.Join(root, "..", "..", r)
		if st, err := os.Stat(p2); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(p2)
			return abs, nil
		}
	}
	return "", fmt.Errorf("找不到工具链目录（相对 %s / ../../ 下的 %v）", root, rel)
}

// ---------- init ----------

func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	dir := fs.String("dir", ".", "目标目录")
	if err := fs.Parse(args); err != nil {
		return err
	}
	tpl, err := resolveToolchain("", "templates/android-app")
	if err != nil {
		return fmt.Errorf("找不到模板: %w", err)
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	stub := filepath.Join(tpl, "..", "..", "..", "..", "sdk", "stub")
	_, stubErr := os.Stat(filepath.Join(stub, "go.mod"))
	externalStub := len(stubPayload) > 0 || stubErr == nil
	if !externalStub {
		if _, err := os.Stat(filepath.Join(tpl, "sdk", "go.mod")); err != nil {
			return fmt.Errorf("找不到 SDK 补全桩，请使用内嵌构建的 agov")
		}
	}
	n := 0
	err = filepath.Walk(tpl, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(tpl, p)
		if err != nil {
			return err
		}
		if externalStub && rel == "sdk" && info.IsDir() {
			return filepath.SkipDir
		}
		dst := filepath.Join(*dir, rel)
		if info.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if err := copyFile(p, dst); err != nil {
			return err
		}
		n++
		return nil
	})
	if err != nil {
		return err
	}
	if externalStub {
		dest := filepath.Join(*dir, "sdk")
		if len(stubPayload) > 0 {
			data, err := decryptPayload(stubPayload, sdkKey)
			if err != nil {
				return fmt.Errorf("解出 SDK 补全桩: %w", err)
			}
			if err := unzipTo(data, dest); err != nil {
				return err
			}
		} else if err := copyTree(stub, dest); err != nil {
			return err
		}
		module, err := requiredSDKPath(*dir)
		if err != nil {
			return err
		}
		if err := rewriteModule(dest, module); err != nil {
			return err
		}
		if err := rewriteImports(dest, "gomaton.dev/sdk", module); err != nil {
			return err
		}
	}
	fmt.Printf("已生成项目: %s（%d 个文件）\n", abs(*dir), n)
	fmt.Println("下一步: agov build -project", *dir)
	return nil
}

// ---------- build ----------

type abiInfo struct {
	goarch string
	arch   string // NDK 包装脚本前缀：aarch64 / x86_64 / i686
}

var abis = map[string]abiInfo{
	"arm64-v8a": {"arm64", "aarch64"},
	"x86_64":    {"amd64", "x86_64"},
	"x86":       {"386", "i686"},
}

// findClang 在 NDK bin 里找目标架构的 clang 包装脚本。
// 裁剪版 NDK 只保留某个 API 级别（例如 android24），所以按通配符找、取最小 API。
func findClang(tc, arch string, plus bool) (string, error) {
	suffix := "-clang"
	if plus {
		suffix = "-clang++"
	}
	if runtime.GOOS == "windows" {
		suffix += ".cmd"
	}
	pattern := filepath.Join(tc, arch+"-linux-android*"+suffix)
	matches, _ := filepath.Glob(pattern)
	if len(matches) == 0 {
		return "", fmt.Errorf("NDK 里找不到 %s 的 clang（查找 %s）", arch, pattern)
	}
	sort.Slice(matches, func(i, j int) bool { return apiOf(matches[i]) < apiOf(matches[j]) })
	return matches[0], nil
}

// clangCommand keeps the NDK target and supports installation paths with spaces.
func clangCommand(wrapper string, plus bool) string {
	suffix, name := "-clang", "clang"
	if plus {
		suffix, name = "-clang++", "clang++"
	}
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	target := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(wrapper), ".cmd"), suffix)
	direct := filepath.Join(filepath.Dir(wrapper), name)
	if _, err := os.Stat(direct); err == nil {
		return strconv.Quote(filepath.ToSlash(direct)) + " --target=" + target
	}
	return strconv.Quote(filepath.ToSlash(wrapper))
}

// apiOf 从文件名里取 API 级别（aarch64-linux-android24-clang.cmd → 24）。
func apiOf(p string) int {
	base := filepath.Base(p)
	i := strings.Index(base, "-linux-android")
	if i < 0 {
		return 1 << 30
	}
	n := 0
	for _, r := range base[i+len("-linux-android"):] {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	if n == 0 {
		return 1 << 30
	}
	return n
}

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	project := fs.String("project", ".", "项目目录")
	abi := fs.String("abi", "arm64-v8a", "目标 ABI: arm64-v8a / x86_64 / x86")
	out := fs.String("out", "", "输出文件（默认 bin/app-<abi>）")
	real := fs.String("real", "", "真身 SDK 目录（默认 <exe>/../toolchains/agov/real）")
	ndk := fs.String("ndk", "", "NDK 目录（默认 <exe>/../toolchains/android/ndk）")
	tAlias := fs.String("t", "", "目标 ABI（同 -abi，兼容 IDE 的 -t）")
	debugBuild := fs.Bool("debug", false, "调试构建（保留符号，-N -l）")
	pkg := fs.String("pkg", ".", "要构建的包（默认当前目录，如 ./tests/e2e）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *tAlias != "" {
		*abi = *tAlias
	}

	ai, ok := abis[*abi]
	if !ok {
		return fmt.Errorf("不支持的 ABI %q", *abi)
	}
	proj := abs(*project)
	if _, err := os.Stat(filepath.Join(proj, "go.mod")); err != nil {
		return fmt.Errorf("%s 里没有 go.mod", proj)
	}

	// 真身 SDK：优先 -real，其次内嵌（agov.exe 里），最后 toolchains/agov/real 目录。
	var err error
	var sdk string
	if *real != "" {
		sdk, err = resolveToolchain(*real, "toolchains/agov/real")
		if err != nil {
			return fmt.Errorf("找不到真身 SDK: %w", err)
		}
	} else if embedded, cleanup, e := unpackEmbeddedSDK(); e != nil {
		return fmt.Errorf("解出内嵌 SDK 失败: %w", e)
	} else if embedded != "" {
		defer cleanup()
		sdk = embedded
		fmt.Println("使用内嵌 SDK（不落盘到安装目录）")
	} else {
		sdk, err = resolveToolchain("", "toolchains/agov/real")
		if err != nil {
			return fmt.Errorf("找不到真身 SDK（也没有内嵌）: %w", err)
		}
	}
	ndkDir, err := resolveToolchain(*ndk, "toolchains/android/ndk")
	if err != nil {
		return fmt.Errorf("找不到 NDK: %w", err)
	}
	tc := filepath.Join(ndkDir, "toolchains", "llvm", "prebuilt", "windows-x86_64", "bin")
	cc, err := findClang(tc, ai.arch, false)
	if err != nil {
		return err
	}
	cxx, err := findClang(tc, ai.arch, true)
	if err != nil {
		return err
	}

	// 1) 真身复制到临时目录，并把 module 行改成项目 require 的路径
	stage, err := os.MkdirTemp("", "agov-real-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	realCopy := filepath.Join(stage, "sdk")
	if err := copyTree(sdk, realCopy); err != nil {
		return fmt.Errorf("复制真身失败: %w", err)
	}
	reqPath, err := requiredSDKPath(proj)
	if err != nil {
		return err
	}
	if err := rewriteModule(realCopy, reqPath); err != nil {
		return err
	}
	if err := rewriteImports(realCopy, "gomaton.dev/sdk", reqPath); err != nil {
		return err
	}

	// 2) 生成临时 modfile（不动用户项目）
	modPath := filepath.Join(proj, "agov.build.mod")
	sumPath := filepath.Join(proj, "agov.build.sum")
	if err := os.WriteFile(modPath, buildModFile(filepath.Join(proj, "go.mod"), reqPath, realCopy), 0o644); err != nil {
		return err
	}
	if b, err := os.ReadFile(filepath.Join(proj, "go.sum")); err == nil {
		_ = os.WriteFile(sumPath, b, 0o644)
	}
	defer os.Remove(modPath)
	defer os.Remove(sumPath)

	// 3) 输出路径
	bin := *out
	if bin == "" {
		bin = filepath.Join(proj, "bin", "app-"+*abi)
	}
	if !filepath.IsAbs(bin) {
		bin = filepath.Join(proj, bin)
	}
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return err
	}

	// 4) 原生库目录
	libDir := filepath.Join(proj, "resources", "libs", *abi)

	goArgs := []string{"build", "-modfile=" + modPath, "-mod=mod", "-trimpath"}
	if *debugBuild {
		goArgs = append(goArgs, "-gcflags", "all=-N -l", "-ldflags", "-checklinkname=0 -w")
	} else {
		goArgs = append(goArgs, "-ldflags", "-s -w -checklinkname=0")
	}
	goArgs = append(goArgs, "-o", bin, *pkg)
	cmd := exec.Command(goBin(), goArgs...)
	cmd.Dir = proj
	// GOROOT 交给 go.exe 自己推断：启动器把它设成 junction（…\toolchains\go）时，
	// go 会在 GOROOT 内部用 \\?\ 形式当工作目录（cmd 报 UNC），或换成 Program Files
	// 真实路径后带空格（cgo 的 .cmd 包装器报 "path not found"）。两种都会挂，索性不传。
	env := []string{}
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GOROOT=") {
			continue
		}
		if strings.Contains(kv, `\\?\`) {
			continue
		}
		env = append(env, kv)
	}
	cmd.Env = append(env,
		"CGO_ENABLED=1",
		"GOOS=android",
		"GOARCH="+ai.goarch,
		"CC="+clangCommand(cc, false),
		"CXX="+clangCommand(cxx, true),
		"CGO_CFLAGS=",
		"CGO_LDFLAGS="+strconv.Quote("-L"+filepath.ToSlash(libDir))+" -llog",
		"GOFLAGS=",
	)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	fmt.Printf("构建 %s（%s）…\n", filepath.Base(bin), *abi)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build 失败: %w", err)
	}
	st, _ := os.Stat(bin)
	if st != nil {
		fmt.Printf("完成: %s（%.1f MB）\n", bin, float64(st.Size())/1048576)
	}
	return nil
}

// goBin 优先用内置 Go，其次系统 Go。
func goBin() string {
	name := "go"
	if runtime.GOOS == "windows" {
		name = "go.exe"
	}
	for _, p := range []string{
		filepath.Join(exeDir(), "..", "..", "toolchains", "go", "bin", name),
		filepath.Join(exeDir(), "toolchains", "go", "bin", name),
	} {
		if _, err := os.Stat(p); err == nil {
			a, _ := filepath.Abs(p)
			return a
		}
	}
	return "go"
}

// requiredSDKPath 从项目 go.mod 里找 require 的 SDK 路径。
func requiredSDKPath(proj string) (string, error) {
	b, err := os.ReadFile(filepath.Join(proj, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		for _, f := range strings.Fields(strings.TrimSpace(line)) {
			if f == sdkModule || f == "gomaton.dev/sdk" || strings.HasSuffix(f, "/agov-sdk") {
				return f, nil
			}
		}
	}
	return "", fmt.Errorf("go.mod 里没有 require %s", sdkModule)
}

// rewriteModule 把真身 go.mod 的 module 行改成目标路径。
func rewriteModule(dir, module string) error {
	p := filepath.Join(dir, "go.mod")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	done := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "module ") {
			lines[i] = "module " + module
			done = true
			break
		}
	}
	if !done {
		lines = append([]string{"module " + module + "", ""}, lines...)
	}
	return os.WriteFile(p, []byte(strings.Join(lines, "\n")), 0o644)
}

// rewriteImports 把真身里的内部 import 前缀改成目标模块路径。
// 真身内部用 gomaton.dev/sdk/internal/...，公开壳路径不同，必须一起改。
func rewriteImports(dir, from, to string) error {
	return filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		if !strings.Contains(s, from+"/") {
			return nil
		}
		s = strings.ReplaceAll(s, `"`+from+"/", `"`+to+"/")
		return os.WriteFile(p, []byte(s), 0o644)
	})
}

// buildModFile 生成临时 modfile：用户 go.mod + replace 到真身。
func buildModFile(userMod, reqPath, realDir string) []byte {
	b, err := os.ReadFile(userMod)
	if err != nil {
		return []byte("module app\n\ngo 1.22\n")
	}
	txt := string(b)
	realSlash := filepath.ToSlash(realDir)
	lines := strings.Split(txt, "\n")
	var kept []string
	for _, line := range lines {
		if strings.Contains(line, "replace") && strings.Contains(line, reqPath) {
			continue
		}
		kept = append(kept, line)
	}
	return []byte(strings.Join(kept, "\n") + "\n\nreplace " + reqPath + " => " + realSlash + "\n")
}

// ---------- devices ----------

func cmdDevices(args []string) error {
	adb, err := resolveToolchain("", "toolchains/android/platform-tools")
	if err != nil {
		return err
	}
	adbExe := filepath.Join(adb, "adb.exe")
	if runtime.GOOS != "windows" {
		adbExe = filepath.Join(adb, "adb")
	}
	out, err := exec.Command(adbExe, "devices").Output()
	if err != nil {
		return fmt.Errorf("adb devices: %w", err)
	}
	lines := strings.Split(string(out), "\n")
	n := 0
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) >= 2 && f[1] == "device" {
			fmt.Println(f[0])
			n++
		}
	}
	if n == 0 {
		fmt.Println("（没有在线设备）")
	}
	return nil
}

// ---------- run ----------

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	serial := fs.String("serial", "", "设备序列号（空=唯一在线设备）")
	fs.StringVar(serial, "s", "", "设备序列号（同 -serial）")
	bin := fs.String("bin", "", "本地可执行文件（空=先构建）")
	project := fs.String("project", ".", "项目目录（用于找 resources/libs/<abi>）")
	abi := fs.String("abi", "arm64-v8a", "目标 ABI（决定推哪套 .so）")
	tAlias := fs.String("t", "", "目标 ABI（同 -abi，兼容 IDE 的 -t）")
	pkg := fs.String("pkg", ".", "要构建的包（默认当前目录，如 ./tests/e2e）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *tAlias != "" {
		*abi = *tAlias
	}
	// IDE 的「构建到设备（自动 ABI）」会直接调 `agov run`：没给 -bin 就先构建。
	if *bin == "" {
		if err := cmdBuild([]string{"-project", *project, "-abi", *abi, "-pkg", *pkg}); err != nil {
			return err
		}
		*bin = filepath.Join(abs(*project), "bin", "app-"+*abi)
	}
	p, err := filepath.Abs(*bin)
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); err != nil {
		return fmt.Errorf("找不到 %s", p)
	}
	adb, err := resolveToolchain("", "toolchains/android/platform-tools")
	if err != nil {
		return err
	}
	adbExe := filepath.Join(adb, "adb.exe")
	if runtime.GOOS != "windows" {
		adbExe = filepath.Join(adb, "adb")
	}
	args2 := func(extra ...string) []string {
		base := []string{}
		if *serial != "" {
			base = append(base, "-s", *serial)
		}
		return append(base, extra...)
	}
	remote := "/data/local/tmp/agov-app"
	remoteLibs := "/data/local/tmp/agov-app-libs"

	// 1) 推二进制
	if err := adbRunRetry(adbExe, args2("push", p, remote)); err != nil {
		return err
	}
	if err := adbRun(adbExe, args2("shell", "chmod", "755", remote)); err != nil {
		return err
	}

	// 2) 推原生库（cgo 产物依赖 libc++_shared / libagovkit 等）
	libDir := filepath.Join(abs(*project), "resources", "libs", *abi)
	if st, err := os.Stat(libDir); err == nil && st.IsDir() {
		if err := adbRun(adbExe, args2("shell", "mkdir", "-p", remoteLibs)); err != nil {
			return err
		}
		n, err := pushLibs(adbExe, args2, libDir, remoteLibs)
		if err != nil {
			return err
		}
		fmt.Printf("已推送 %d 个 .so → %s\n", n, remoteLibs)
	} else {
		fmt.Println("提示：没找到", libDir, "，跳过 .so 推送（cgo 产物可能起不来）")
	}

	// 3) 同步全量资源（resources/ 里除 libs 外的所有东西：assets、ui、META-INF、models…）
	remoteRes := "/data/local/tmp/agov-app-res"
	if err := syncResources(adbExe, args2, filepath.Join(abs(*project), "resources"), remoteRes); err != nil {
		return err
	}

	// 4) 带 LD_LIBRARY_PATH + AGOV_RES 执行
	return adbRun(adbExe, args2("shell", "LD_LIBRARY_PATH="+remoteLibs, "AGOV_RES="+remoteRes, remote))
}

// syncResources 把项目 resources/ 同步到设备（跳过 libs/：.so 由 run 按 ABI 单独推送）。
func syncResources(adbExe string, args2 func(...string) []string, resDir, remoteRes string) error {
	st, err := os.Stat(resDir)
	if err != nil || !st.IsDir() {
		fmt.Println("提示：没有 resources/，跳过资源同步")
		return nil
	}
	entries, err := os.ReadDir(resDir)
	if err != nil {
		return err
	}
	// 清空旧目录，避免删掉的文件在设备上残留
	if err := adbRun(adbExe, args2("shell", "rm", "-rf", remoteRes)); err != nil {
		return err
	}
	if err := adbRun(adbExe, args2("shell", "mkdir", "-p", remoteRes)); err != nil {
		return err
	}
	n := 0
	for _, e := range entries {
		if e.Name() == "libs" {
			continue
		}
		local := filepath.Join(resDir, e.Name())
		remote := remoteRes + "/" + e.Name()
		if e.IsDir() {
			if err := adbRun(adbExe, args2("shell", "mkdir", "-p", remote)); err != nil {
				return err
			}
			if err := adbRunRetry(adbExe, args2("push", local+string(os.PathSeparator)+".", remote+"/")); err != nil {
				return err
			}
		} else {
			if err := adbRunRetry(adbExe, args2("push", local, remote)); err != nil {
				return err
			}
		}
		n++
	}
	fmt.Printf("已同步资源 %d 项 → %s（AGOV_RES）\n", n, remoteRes)
	return nil
}

// adbRunRetry 跑 adb 推送这类幂等操作：失败最多重试 3 次（USB 抖动/大文件很常见）。
func adbRunRetry(adbExe string, argv []string) error {
	var err error
	for i, wait := range []time.Duration{0, 400 * time.Millisecond, 1200 * time.Millisecond} {
		if wait > 0 {
			time.Sleep(wait)
		}
		if err = adbRun(adbExe, argv); err == nil {
			return nil
		}
		if i < 2 {
			fmt.Fprintf(os.Stderr, "推送失败，重试（%d/3）: %v\n", i+1, err)
		}
	}
	return err
}

// remoteSize 返回设备上文件大小（不存在返回 -1）。
func remoteSize(adbExe string, args2 func(...string) []string, path string) int64 {
	out, err := exec.Command(adbExe, args2("shell", "stat", "-c", "%s", path)...).Output()
	if err != nil {
		return -1
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return -1
	}
	return n
}

// adbRun 跑一条 adb 命令，输出直通。
func adbRun(adbExe string, argv []string) error {
	c := exec.Command(adbExe, argv...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("adb %v: %w", argv, err)
	}
	return nil
}

// ---------- 工具 ----------

func abs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(p, target)
	})
}

// cmdDeploy 只同步资源与 .so（不推二进制、不启动），用于改了资源想快速生效。
func cmdDeploy(args []string) error {
	fs := flag.NewFlagSet("deploy", flag.ContinueOnError)
	serial := fs.String("serial", "", "设备序列号（空=唯一在线设备）")
	project := fs.String("project", ".", "项目目录")
	abi := fs.String("abi", "arm64-v8a", "目标 ABI（决定推哪套 .so）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	adb, err := resolveToolchain("", "toolchains/android/platform-tools")
	if err != nil {
		return err
	}
	adbExe := filepath.Join(adb, "adb.exe")
	if runtime.GOOS != "windows" {
		adbExe = filepath.Join(adb, "adb")
	}
	args2 := func(extra ...string) []string {
		base := []string{}
		if *serial != "" {
			base = append(base, "-s", *serial)
		}
		return append(base, extra...)
	}
	remoteLibs := "/data/local/tmp/agov-app-libs"
	libDir := filepath.Join(abs(*project), "resources", "libs", *abi)
	if st, err := os.Stat(libDir); err == nil && st.IsDir() {
		if err := adbRun(adbExe, args2("shell", "mkdir", "-p", remoteLibs)); err != nil {
			return err
		}
		n, err := pushLibs(adbExe, args2, libDir, remoteLibs)
		if err != nil {
			return err
		}
		fmt.Printf("已推送 %d 个 .so → %s\n", n, remoteLibs)
	}
	return syncResources(adbExe, args2, filepath.Join(abs(*project), "resources"), "/data/local/tmp/agov-app-res")
}

// cmdDebug 编译带符号的调试产物并部署运行；设备端 dlv 存在时启动调试服务。
func cmdDebug(args []string) error {
	fs := flag.NewFlagSet("debug", flag.ContinueOnError)
	serial := fs.String("serial", "", "设备序列号（空=唯一在线设备）")
	serialShort := fs.String("s", "", "设备序列号（同 -serial）")
	abi := fs.String("abi", "arm64-v8a", "目标 ABI")
	abiShort := fs.String("t", "", "目标 ABI（同 -abi）")
	project := fs.String("project", ".", "项目目录")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *serialShort != "" {
		*serial = *serialShort
	}
	if *abiShort != "" {
		*abi = *abiShort
	}
	binPath := filepath.Join(abs(*project), "bin", "app-debug-"+*abi)
	fmt.Println("调试构建（-N -l，保留符号）…")
	if err := cmdBuild([]string{"-project", *project, "-abi", *abi, "-out", binPath, "-debug"}); err != nil {
		return err
	}
	fmt.Println("提示：设备端 Delve 需放到 toolchains/agov/debug/<abi>/dlv；未安装时只部署运行。")
	return cmdRun([]string{"-project", *project, "-abi", *abi, "-bin", binPath, "-serial", *serial})
}

// pushLibs 把某个 ABI 的 .so 推到设备；已存在且大小相同就跳过，失败自动重试。
func pushLibs(adbExe string, args2 func(...string) []string, libDir, remoteLibs string) (int, error) {
	entries, _ := os.ReadDir(libDir)
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".so") {
			continue
		}
		local := filepath.Join(libDir, e.Name())
		if st, err := os.Stat(local); err == nil {
			if remoteSize(adbExe, args2, remoteLibs+"/"+e.Name()) == st.Size() {
				continue
			}
		}
		if err := adbRunRetry(adbExe, args2("push", local, remoteLibs+"/"+e.Name())); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
