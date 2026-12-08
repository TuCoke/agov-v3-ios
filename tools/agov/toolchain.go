package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// 新电脑零依赖:缺 NDK/Go 时自动下载到 ~/.autogov(照 AutoGo 的 ag 下 NDK 的路子)。
// GoLand 一般已配 Go,所以主要缺的是 NDK;两者都能自动补。

const (
	ndkVer = "android-ndk-r27c"
	goVer  = "go1.25.1"
	// garble 版本要与 goVer 对上:v0.16.0+ 要求 go>=1.26.2,故 go1.25.1 钉 v0.15.0。升 go 时同步升它。
	garbleVer = "v0.15.0"
)

func autogovDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".autogov")
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// ndkHost NDK 预编译工具链的宿主目录名。
func ndkHost() string {
	switch runtime.GOOS {
	case "windows":
		return "windows-x86_64"
	case "darwin":
		return "darwin-x86_64"
	default:
		return "linux-x86_64"
	}
}

type ndkCompiler struct {
	cc, cxx, target string
}

func (c ndkCompiler) cgoCommand(compiler string) string {
	return strconv.Quote(filepath.ToSlash(compiler)) + " --target=" + c.target
}

// Probe the same drivers and target cgo will use, including the target linker and sysroot.
func probeNDK(ndk, abi string) (ndkCompiler, error) {
	_, triple, err := triple(abi)
	if err != nil {
		return ndkCompiler{}, err
	}
	dir := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", ndkHost(), "bin")
	cc := filepath.Join(dir, "clang"+exeSuffix())
	cxx := filepath.Join(dir, "clang++"+exeSuffix())
	if ndk == "" || !fileExists(cc) || !fileExists(cxx) {
		return ndkCompiler{}, fmt.Errorf("找不到 NDK clang 和 clang++: %s", dir)
	}
	tmp, err := os.MkdirTemp("", "agov-ndk-probe-")
	if err != nil {
		return ndkCompiler{}, err
	}
	defer os.RemoveAll(tmp)
	var failures []string
	for _, target := range []string{triple, strings.TrimSuffix(triple, "21") + "24"} {
		c := ndkCompiler{cc: cc, cxx: cxx, target: target}
		err = nil
		for _, driver := range []struct{ path, language string }{{cc, "c"}, {cxx, "c++"}} {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			cmd := backgroundCommandContext(ctx, driver.path, "--target="+target, "-x", driver.language, "-", "-o", filepath.Join(tmp, "probe"))
			cmd.Stdin = strings.NewReader("int main(void) { return 0; }\n")
			output, probeErr := cmd.CombinedOutput()
			cancel()
			if probeErr != nil {
				err = fmt.Errorf("%s: %w: %s", driver.language, probeErr, strings.TrimSpace(string(output)))
				break
			}
		}
		if err == nil {
			return c, nil
		}
		failures = append(failures, target+": "+err.Error())
	}
	return ndkCompiler{}, fmt.Errorf("NDK 编译/链接探测失败: %s", strings.Join(failures, "; "))
}

func ndkURL() string {
	switch runtime.GOOS {
	case "windows":
		return "https://dl.google.com/android/repository/" + ndkVer + "-windows.zip"
	case "linux":
		return "https://dl.google.com/android/repository/" + ndkVer + "-linux.zip"
	}
	return "" // darwin 是 dmg,自动下载暂不支持
}

func ensureNDK(e *env) error {
	_, err := ensureNDKFor(e, "arm64-v8a")
	return err
}

func ensureNDKFor(e *env, abi string) (ndkCompiler, error) {
	c, configuredErr := probeNDK(e.ndk, abi)
	if configuredErr == nil {
		return c, nil
	}
	if os.Getenv("AGOV_NDK") != "" {
		return ndkCompiler{}, fmt.Errorf("AGOV_NDK=%s: %w", e.ndk, configuredErr)
	}
	dst := filepath.Join(autogovDir(), "ndk", ndkVer)
	if c, err := probeNDK(dst, abi); err == nil {
		e.ndk = dst
		return c, nil
	}
	url := ndkURL()
	if url == "" {
		return ndkCompiler{}, fmt.Errorf("本平台需手动安装 %s 并设 AGOV_NDK: %w", ndkVer, configuredErr)
	}
	fmt.Fprintf(progress, "== 未找到可用 NDK,自动下载 %s(约 700MB,仅首次)…\n", ndkVer)
	zipPath := filepath.Join(autogovDir(), "ndk", ndkVer+".zip")
	if err := download(url, zipPath); err != nil {
		return ndkCompiler{}, fmt.Errorf("下载 NDK 失败: %w", err)
	}
	fmt.Fprintln(progress, "== 解压 NDK(几分钟)…")
	if err := unzip(zipPath, filepath.Join(autogovDir(), "ndk")); err != nil {
		return ndkCompiler{}, fmt.Errorf("解压 NDK 失败: %w", err)
	}
	_ = os.Remove(zipPath)
	c, err := probeNDK(dst, abi)
	if err != nil {
		return ndkCompiler{}, fmt.Errorf("NDK 解压后仍不可用: %w", err)
	}
	e.ndk = dst
	fmt.Fprintln(progress, "== NDK 就绪:", dst)
	return c, nil
}

func goURL() string {
	switch runtime.GOOS {
	case "windows":
		return "https://go.dev/dl/" + goVer + ".windows-amd64.zip"
	case "linux":
		return "https://go.dev/dl/" + goVer + ".linux-amd64.tar.gz" // 注:tar.gz,当前 unzip 不解;linux 建议自带 go
	}
	return ""
}

// ensureGo 保证有可用 go:已在 PATH/常见位置则用;否则用 ~/.autogov/go;再否则(仅 windows)自动下载。
func ensureGo(e *env) error {
	if isExecResolvable(e.goBin) {
		return nil
	}
	dst := filepath.Join(autogovDir(), "go", "go", "bin", "go"+exeSuffix())
	if fileExists(dst) {
		e.goBin = dst
		return nil
	}
	if runtime.GOOS != "windows" {
		return fmt.Errorf("未找到 Go,请安装 Go 或设 AGOV_GO(GoLand 一般已配 Go)")
	}
	fmt.Fprintf(progress, "== 未找到 Go,自动下载 %s(约 150MB,仅首次)…\n", goVer)
	zipPath := filepath.Join(autogovDir(), "go", goVer+".zip")
	if err := download(goURL(), zipPath); err != nil {
		return fmt.Errorf("下载 Go 失败: %w", err)
	}
	fmt.Fprintln(progress, "== 解压 Go …")
	if err := unzip(zipPath, filepath.Join(autogovDir(), "go")); err != nil {
		return fmt.Errorf("解压 Go 失败: %w", err)
	}
	_ = os.Remove(zipPath)
	if !fileExists(dst) {
		return fmt.Errorf("Go 解压后仍不可用: %s", dst)
	}
	e.goBin = dst
	fmt.Fprintln(progress, "== Go 就绪:", dst)
	return nil
}

func adbURL() string {
	switch runtime.GOOS {
	case "windows":
		return "https://dl.google.com/android/repository/platform-tools-latest-windows.zip"
	case "linux":
		return "https://dl.google.com/android/repository/platform-tools-latest-linux.zip"
	case "darwin":
		return "https://dl.google.com/android/repository/platform-tools-latest-darwin.zip"
	}
	return ""
}

// ensureADB 保证有可用 adb:已找到则用;否则下载 Google platform-tools 解压到 ~/.autogov/platform-tools。
// deploy/run 要 adb,新电脑往往没装 Android SDK,这里自动补上(全平台 platform-tools 都是 zip)。
func ensureADB(e *env) error {
	if isExecResolvable(e.adb) {
		return nil
	}
	dst := filepath.Join(autogovDir(), "platform-tools", "platform-tools", "adb"+exeSuffix())
	if fileExists(dst) {
		e.adb = dst
		return nil
	}
	url := adbURL()
	if url == "" {
		return fmt.Errorf("本平台请手动安装 adb 并设 AGOV_ADB")
	}
	fmt.Fprintln(progress, "== 未找到 adb,自动下载 Android platform-tools(约 15MB,仅首次)…")
	zipPath := filepath.Join(autogovDir(), "platform-tools", "platform-tools.zip")
	if err := download(url, zipPath); err != nil {
		return fmt.Errorf("下载 platform-tools 失败: %w", err)
	}
	if err := unzip(zipPath, filepath.Join(autogovDir(), "platform-tools")); err != nil {
		return fmt.Errorf("解压 platform-tools 失败: %w", err)
	}
	_ = os.Remove(zipPath)
	if !fileExists(dst) {
		return fmt.Errorf("platform-tools 解压后仍找不到 adb: %s", dst)
	}
	e.adb = dst
	fmt.Fprintln(progress, "== adb 就绪:", dst)
	return nil
}

// ensureGarble 保证有可用 garble(代码混淆器):已在 ~/.autogov/bin 或 PATH 则用;
// 否则用已就位的 go 自动 `go install mvdan.cc/garble@latest` 到 ~/.autogov/bin(仅首次,需联网)。
func ensureGarble(e env) (string, error) {
	name := "garble" + exeSuffix()
	if explicit := os.Getenv("AGOV_GARBLE"); explicit != "" {
		if !fileExists(explicit) {
			return "", fmt.Errorf("configured garble does not exist")
		}
		return explicit, nil
	}
	exe, _ := os.Executable()
	if p := filepath.Join(filepath.Dir(exe), name); fileExists(p) {
		return p, nil
	}
	cand := filepath.Join(autogovDir(), "bin", name)
	if fileExists(cand) {
		return cand, nil
	}
	if p, err := exec.LookPath("garble"); err == nil {
		return p, nil
	}
	if !isExecResolvable(e.goBin) {
		return "", fmt.Errorf("需要 go 才能安装 garble")
	}
	fmt.Fprintln(progress, "== 未找到 garble,自动安装 mvdan.cc/garble@"+garbleVer+"(仅首次)…")
	binDir := filepath.Join(autogovDir(), "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", err
	}
	environment := buildEnvironment(os.Environ(), map[string]string{"GOBIN": binDir, "GOFLAGS": "", "GOWORK": "off", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0", "PATH": filepath.Dir(e.goBin) + string(os.PathListSeparator) + os.Getenv("PATH")})
	if _, err := buildOutput(os.TempDir(), environment, e.goBin, "install", "mvdan.cc/garble@"+garbleVer); err != nil {
		return "", fmt.Errorf("安装 garble 失败: %w", err)
	}
	if fileExists(cand) {
		return cand, nil
	}
	return "", fmt.Errorf("garble 安装后仍找不到: %s", cand)
}

// download HTTP 下载到 dst,带 MB 进度。
func download(url, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	total := resp.ContentLength
	buf := make([]byte, 1<<20)
	// 进度按 5MB 一档打印(控制台一行一档;总大小已知时带百分比)。
	// IDE 工具窗不是 TTY,\r 原地刷新不生效,故用逐行递增的方式显示进度。
	var done, lastTick int64
	const step = 5 << 20 // 5MB
	tick := func() {
		mb := done >> 20
		if total > 0 {
			fmt.Printf("   下载中 %3d%%  (%d / %d MB)\n", done*100/total, mb, total>>20)
		} else {
			fmt.Printf("   已下载 %d MB\n", mb)
		}
	}
	for {
		n, er := resp.Body.Read(buf)
		if n > 0 {
			if _, we := f.Write(buf[:n]); we != nil {
				return we
			}
			done += int64(n)
			if done-lastTick >= step {
				lastTick = done
				tick()
			}
		}
		if er == io.EOF {
			break
		}
		if er != nil {
			return er
		}
	}
	tick() // 收尾补一条(通常就是 100%)
	return nil
}

// unzip 解压 zip 到 destDir(保留可执行位)。
func unzip(src, destDir string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, zf := range r.File {
		p := filepath.Join(destDir, zf.Name)
		if zf.FileInfo().IsDir() {
			_ = os.MkdirAll(p, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, zf.Mode()|0o200)
		if err != nil {
			rc.Close()
			return err
		}
		_, cErr := io.Copy(out, rc)
		out.Close()
		rc.Close()
		if cErr != nil {
			return cErr
		}
	}
	return nil
}
