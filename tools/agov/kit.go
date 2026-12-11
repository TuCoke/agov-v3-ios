package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func copyKitTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == ".git" || entry.Name() == "__pycache__" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, rel)
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("toolchain symlink unsupported: %s", path)
		}
		if entry.IsDir() {
			return os.MkdirAll(destination, 0755)
		}
		return copyBuildFile(path, destination)
	})
}

func buildKitPayload(root, stage, goBin, ndk, jdk, androidJar, d8 string) error {
	if _, err := os.Stat(stage); err == nil {
		return fmt.Errorf("payload destination already exists: %s", stage)
	}
	runtimeRoot := filepath.Join(stage, "v3")
	for _, name := range []string{"sdk", "java", "native", "Release", "deps"} {
		if err := copyKitTree(filepath.Join(root, "android", name), filepath.Join(runtimeRoot, "android", name)); err != nil {
			return err
		}
	}
	if err := copyBuildFile(filepath.Join(root, "android", "export_.go"), filepath.Join(runtimeRoot, "android", "export_.go")); err != nil {
		return err
	}
	if err := copyKitTree(jdk, filepath.Join(runtimeRoot, "jdk")); err != nil {
		return err
	}
	for name, path := range map[string]string{"android.jar": androidJar, "d8.jar": d8} {
		if err := copyBuildFile(path, filepath.Join(runtimeRoot, "jars", name)); err != nil {
			return err
		}
	}
	if err := copyKitTree(filepath.Join(root, "android", "ide-sdk"), filepath.Join(runtimeRoot, "stub")); err != nil {
		return err
	}
	compiler := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", nativeHostTag(), "bin")
	androidEnv := buildEnvironment(os.Environ(), map[string]string{"GOOS": "android", "GOARCH": "arm64", "CGO_ENABLED": "1", "GOWORK": "off", "GOFLAGS": "", "CC": `"` + filepath.ToSlash(filepath.Join(compiler, "clang"+exeSuffix())) + `" --target=aarch64-linux-android28`, "CXX": `"` + filepath.ToSlash(filepath.Join(compiler, "clang++"+exeSuffix())) + `" --target=aarch64-linux-android28`})
	if _, err := buildOutput(filepath.Join(runtimeRoot, "android", "sdk"), androidEnv, goBin, "build", "./..."); err != nil {
		return err
	}
	hostEnv := buildEnvironment(os.Environ(), map[string]string{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0", "GOWORK": "off", "GOFLAGS": ""})
	if _, err := buildOutput(filepath.Join(runtimeRoot, "stub"), hostEnv, goBin, "build", "./..."); err != nil {
		return err
	}
	if _, err := buildOutput(filepath.Join(root, "tools", "agov"), hostEnv, goBin, "build", "-trimpath", "-o", filepath.Join(stage, "agov"+exeSuffix()), "."); err != nil {
		return err
	}
	if _, err := buildOutput(filepath.Join(root, "tools", "ios-sign"), hostEnv, goBin, "build", "-trimpath", "-o", filepath.Join(stage, "ios-sign"+exeSuffix()), "."); err != nil {
		return err
	}
	return writeToolchainsManifest(stage, map[string]string{
		"go":          goBin,
		"ndk":         ndk,
		"jdk":         "v3/jdk",
		"android.jar": "v3/jars/android.jar",
		"d8.jar":      "v3/jars/d8.jar",
		"agov":        "agov" + exeSuffix(),
		"ios-sign":    "ios-sign" + exeSuffix(),
	})
}

type kitConfig struct {
	SDKRoot, ToolchainSeed, OutputRoot, RustRoot, PnpmPath, NativeLibs, Models, JDKRoot, AndroidJar, D8Jar, IOSToolchainRoot, IOSDeviceTool string
	SDKArtifacts                                                                                                                            []string
}

func cmdKit(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: agov kit payload|package [flags]")
	}
	flags := flag.NewFlagSet("kit "+args[0], flag.ContinueOnError)
	if args[0] == "payload" {
		root := flags.String("root", "", "v3 source repository")
		stage := flags.String("stage", "", "new payload directory")
		goBin := flags.String("go", "go", "Go compiler")
		ndk := flags.String("ndk", "", "NDK")
		jdk := flags.String("jdk", "", "JDK")
		jar := flags.String("android-jar", "", "Android framework jar")
		d8 := flags.String("d8", "", "D8 jar")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		return buildKitPayload(*root, *stage, *goBin, *ndk, *jdk, *jar, *d8)
	}
	if args[0] != "package" {
		return fmt.Errorf("unknown kit action %q", args[0])
	}
	config := flags.String("config", "", "package config JSON")
	ide := flags.String("ide-root", "", "IDE repository")
	check := flags.Bool("check-only", false, "validate dependencies")
	release := flags.Bool("release", false, "release build")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	data, err := os.ReadFile(*config)
	if err != nil {
		return err
	}
	var cfg kitConfig
	if err = json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	return packageNativeKit(*ide, cfg, *check, *release)
}

func kitEnvironment(cfg kitConfig) ([]string, error) {
	values := map[string]string{"CARGO_PROFILE_DEV_DEBUG": "0", "CARGO_PROFILE_DEV_INCREMENTAL": "false", "CARGO_BUILD_JOBS": "10"}
	path := os.Getenv("PATH")
	if cfg.RustRoot != "" {
		values["RUSTUP_HOME"] = filepath.Join(cfg.RustRoot, "rustup")
		values["CARGO_HOME"] = filepath.Join(cfg.RustRoot, "cargo")
		path = filepath.Join(cfg.RustRoot, "cargo", "bin") + string(os.PathListSeparator) + path
	}
	values["PATH"] = path
	base := buildEnvironment(os.Environ(), values)
	if runtime.GOOS != "windows" {
		return base, nil
	}
	vswhere := filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft Visual Studio", "Installer", "vswhere.exe")
	installation, err := buildOutput("", base, vswhere, "-latest", "-products", "*", "-requires", "Microsoft.VisualStudio.Component.VC.Tools.x86.x64", "-property", "installationPath")
	if err != nil {
		return nil, err
	}
	vcvars := filepath.Join(strings.TrimSpace(string(installation)), "VC/Auxiliary/Build/vcvars64.bat")
	command := buildShellCommand(`call "` + vcvars + `" >nul && set`)
	command.Env = base
	variables, err := command.CombinedOutput()
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(variables), "\n") {
		name, value, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "=")
		if ok && name != "" {
			values[name] = value
		}
	}
	return buildEnvironment(base, values), nil
}

func kitRun(dir string, environment []string, program string, args ...string) error {
	cmd := backgroundCommand(program, args...)
	if runtime.GOOS == "windows" && (strings.HasSuffix(strings.ToLower(program), ".cmd") || strings.HasSuffix(strings.ToLower(program), ".bat")) {
		line := `call "` + program + `"`
		for _, arg := range args {
			line += " " + strconv.Quote(arg)
		}
		cmd = buildShellCommand(line)
	}
	cmd.Dir = dir
	cmd.Env = environment
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func packageNativeKit(ide string, cfg kitConfig, check, release bool) error {
	if ide == "" || cfg.SDKRoot == "" || cfg.ToolchainSeed == "" || cfg.OutputRoot == "" {
		return fmt.Errorf("IDE, SDK, toolchain seed and output directory are required")
	}
	tools := filepath.Join(cfg.ToolchainSeed, "toolchains")
	goBin := filepath.Join(tools, "go/bin/go"+exeSuffix())
	ndks, _ := filepath.Glob(filepath.Join(tools, "android", "android-ndk-*"))
	ndk := ""
	for _, candidate := range ndks {
		if fileExists(filepath.Join(candidate, "toolchains/llvm/prebuilt", nativeHostTag(), "bin/clang"+exeSuffix())) {
			ndk = candidate
			break
		}
	}
	if ndk == "" {
		return fmt.Errorf("Android NDK missing in toolchain seed")
	}
	for _, path := range []string{goBin, cfg.IOSDeviceTool, cfg.AndroidJar, cfg.D8Jar, filepath.Join(cfg.JDKRoot, "bin/javac"+exeSuffix()), filepath.Join(cfg.SDKRoot, "tools/agov/go.mod")} {
		if !fileExists(path) {
			return fmt.Errorf("missing package dependency: %s", path)
		}
	}
	if _, err := resolveIOSToolchain(cfg.IOSToolchainRoot); err != nil {
		return err
	}
	environment, err := kitEnvironment(cfg)
	if err != nil {
		return err
	}
	if check {
		fmt.Println("Environment check passed (Go CLI).")
		return nil
	}
	pnpm := cfg.PnpmPath
	if pnpm == "" {
		pnpm = "pnpm"
	}
	fmt.Println("[1/4] Build IDE frontend and desktop executable")
	if err = generateSDKDocs(cfg.SDKRoot, filepath.Join(ide, "src/features/sdk-docs/data.json")); err != nil {
		return err
	}
	if err = kitRun(ide, environment, pnpm, "install", "--frozen-lockfile"); err != nil {
		return err
	}
	if err = kitRun(ide, environment, pnpm, "build"); err != nil {
		return err
	}
	cargo := "cargo"
	if cfg.RustRoot != "" {
		cargo = filepath.Join(cfg.RustRoot, "cargo/bin/cargo"+exeSuffix())
	}
	cargoArgs := []string{"build", "--locked", "-p", "openidea", "--bin", "openidea", "--features", "portable"}
	profile := "debug"
	if release {
		cargoArgs = append(cargoArgs, "--release")
		profile = "release"
	}
	if err = kitRun(ide, environment, cargo, cargoArgs...); err != nil {
		return err
	}
	target := os.Getenv("CARGO_TARGET_DIR")
	if target == "" {
		target = filepath.Join(ide, "target")
	}
	name := "AutoAgentIDE-portable-" + time.Now().Format("20060102-150405")
	stage := filepath.Join(cfg.OutputRoot, name+".building")
	final := filepath.Join(cfg.OutputRoot, name)
	if _, err = os.Stat(stage); err == nil {
		return fmt.Errorf("package staging already exists: %s", stage)
	}
	if err = os.MkdirAll(stage, 0755); err != nil {
		return err
	}
	fmt.Println("[2/4] Assemble Go CLI, toolchains and current SDK")
	packageTools := filepath.Join(stage, "toolchains")
	agovRoot := filepath.Join(packageTools, "agov")
	entries, err := os.ReadDir(tools)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "agov" && entry.Name() != "iphone" && entry.Name() != "powershell" && entry.Name() != "python" {
			if err = copyKitTree(filepath.Join(tools, entry.Name()), filepath.Join(packageTools, entry.Name())); err != nil {
				return err
			}
		}
	}
	for _, path := range []string{"ios", "go", "java", "android/ndk-r27c", "android/platform-tools", "android/bin", "android/apktool"} {
		if err = copyKitTree(filepath.Join(cfg.IOSToolchainRoot, path), filepath.Join(packageTools, "iphone", path)); err != nil {
			return err
		}
	}
	libs := cfg.NativeLibs
	if libs == "" {
		libs = filepath.Join(tools, "agov/libs")
	}
	models := cfg.Models
	if models == "" {
		models = filepath.Join(tools, "agov/models")
	}
	for target, source := range map[string]string{"debug": filepath.Join(tools, "agov/debug"), "libs": libs, "models": models} {
		if err = copyKitTree(source, filepath.Join(agovRoot, target)); err != nil {
			return err
		}
	}
	for _, artifact := range cfg.SDKArtifacts {
		for _, kind := range []string{"libs", "models"} {
			if source := filepath.Join(artifact, "resources", kind); dirExists(source) {
				if err = copyKitTree(source, filepath.Join(agovRoot, kind)); err != nil {
					return err
				}
			}
		}
	}
	if err = copyBuildFile(filepath.Join(target, profile, "openidea"+exeSuffix()), filepath.Join(stage, "AutoAgentIDE"+exeSuffix())); err != nil {
		return err
	}
	for _, file := range []string{"Start-Mobile.ps1", "README.md", "LICENSE", "NOTICE", "THIRD_PARTY_LICENSES.md"} {
		if fileExists(filepath.Join(ide, file)) {
			if err = copyBuildFile(filepath.Join(ide, file), filepath.Join(stage, file)); err != nil {
				return err
			}
		}
	}
	for _, file := range []string{"agov-ios.toml", "agov-ios-device.toml"} {
		if err = copyBuildFile(filepath.Join(ide, "generators", file), filepath.Join(stage, "generators", file)); err != nil {
			return err
		}
	}
	for _, component := range []string{"sdk", "ide-sdk", "runtime", "resources", "imgui", "native", "examples", "ci"} {
		if err = copyKitTree(filepath.Join(cfg.SDKRoot, "ios", component), filepath.Join(stage, "platform/ios", component)); err != nil {
			return err
		}
	}
	if err = copyBuildFile(filepath.Join(cfg.SDKRoot, "ios/build-version.json"), filepath.Join(stage, "platform/ios/build-version.json")); err != nil {
		return err
	}
	for _, component := range []string{"trollspeed"} {
		if err = copyKitTree(filepath.Join(cfg.SDKRoot, "third_party", component), filepath.Join(stage, "platform/third_party", component)); err != nil {
			return err
		}
	}
	if err = copyKitTree(filepath.Join(cfg.SDKRoot, "tools/ios-sign"), filepath.Join(stage, "platform/tools/ios-sign")); err != nil {
		return err
	}
	for _, component := range []string{"vision", "imgui"} {
		if source := filepath.Join(cfg.SDKRoot, "out/ios", component); dirExists(source) {
			if err = copyKitTree(source, filepath.Join(stage, "platform/out/ios", component)); err != nil {
				return err
			}
		}
	}
	if err = copyBuildFile(cfg.IOSDeviceTool, filepath.Join(agovRoot, "ios"+exeSuffix())); err != nil {
		return err
	}
	if host := filepath.Join(cfg.SDKRoot, "out/ios/device-probe/AGScript-trollstore.ipa"); fileExists(host) {
		if err = copyBuildFile(host, filepath.Join(stage, "iOS-host/AGScript-trollstore.ipa")); err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(stage, "portable"), nil, 0644); err != nil {
		return err
	}
	fmt.Println("[3/4] Build and validate native Go CLI payload")
	payload := filepath.Join(stage, "payload-work")
	if err = buildKitPayload(cfg.SDKRoot, payload, goBin, ndk, cfg.JDKRoot, cfg.AndroidJar, cfg.D8Jar); err != nil {
		return err
	}
	if err = os.Rename(filepath.Join(payload, "v3"), filepath.Join(agovRoot, "v3")); err != nil {
		return err
	}
	for _, file := range []string{"agov" + exeSuffix(), "ios-sign" + exeSuffix()} {
		if err = os.Rename(filepath.Join(payload, file), filepath.Join(agovRoot, file)); err != nil {
			return err
		}
	}
	if err = os.Remove(payload); err != nil {
		return err
	}
	fmt.Println("[4/4] Compile fresh Android ARM64 and iOS projects with packaged tools")
	smoke, err := os.MkdirTemp(cfg.OutputRoot, "agov-kit-smoke-*")
	if err != nil {
		return err
	}
	cli := filepath.Join(agovRoot, "agov"+exeSuffix())
	smokeEnv := buildEnvironment(environment, map[string]string{"AGOV_HOME": agovRoot, "AGOV_GO": filepath.Join(packageTools, "go/bin/go"+exeSuffix()), "AGOV_NDK": filepath.Join(packageTools, "android", filepath.Base(ndk)), "AGOV_V3_ROOT": filepath.Join(stage, "platform"), "AGOV_IOS_TOOLCHAIN_ROOT": filepath.Join(packageTools, "iphone"), "GOROOT": "", "GOWORK": "off", "GOFLAGS": "", "GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0"})
	android := filepath.Join(smoke, "android-check")
	if err = kitRun(smoke, smokeEnv, cli, "init", android); err != nil {
		return err
	}
	if err = kitRun(android, smokeEnv, cli, "build", "-t", "arm64-v8a"); err != nil {
		return err
	}
	ios := filepath.Join(smoke, "ios-check")
	if err = os.MkdirAll(ios, 0755); err != nil {
		return err
	}
	if err = kitRun(ios, smokeEnv, cli, "ios", "init"); err != nil {
		return err
	}
	if err = kitRun(ios, smokeEnv, cli, "ios", "ipa"); err != nil {
		return err
	}
	if !fileExists(filepath.Join(ios, "build/app-release.ipa")) {
		return fmt.Errorf("iOS smoke IPA missing")
	}
	var revisions []string
	for _, root := range []string{ide, cfg.SDKRoot} {
		commit, e := buildOutput("", nil, "git", "-C", root, "rev-parse", "HEAD")
		if e != nil {
			return e
		}
		changes, e := buildOutput("", nil, "git", "-C", root, "status", "--porcelain")
		if e != nil {
			return e
		}
		revisions = append(revisions, fmt.Sprintf("%s %s localChanges=%v", root, strings.TrimSpace(string(commit)), len(changes) > 0))
	}
	revisions = append(revisions, "Build, resources, deployment and launch: native Go CLI", "Android ARM64 build: PASS", "iOS IPA build: PASS", "Build evidence: "+smoke)
	if err = os.WriteFile(filepath.Join(stage, "BUILD-REVISIONS.txt"), []byte(strings.Join(revisions, "\n")+"\n"), 0644); err != nil {
		return err
	}
	var sums []string
	for _, name := range []string{"AutoAgentIDE" + exeSuffix(), "toolchains/agov/agov" + exeSuffix(), "toolchains/agov/ios" + exeSuffix(), "toolchains/agov/ios-sign" + exeSuffix()} {
		f, e := os.Open(filepath.Join(stage, name))
		if e != nil {
			return e
		}
		hash := sha256.New()
		_, e = io.Copy(hash, f)
		f.Close()
		if e != nil {
			return e
		}
		sums = append(sums, fmt.Sprintf("%x  %s", hash.Sum(nil), name))
	}
	if err = os.WriteFile(filepath.Join(stage, "SHA256SUMS.txt"), []byte(strings.Join(sums, "\n")+"\n"), 0644); err != nil {
		return err
	}
	if err = os.Rename(stage, final); err != nil {
		return err
	}
	fmt.Println("Compress and verify portable archive")
	if err = zipNativeKit(final, final+".zip"); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(cfg.OutputRoot, "latest.txt"), []byte(final+".zip\n"), 0644); err != nil {
		return err
	}
	fmt.Println("Portable ZIP:", final+".zip")
	fmt.Println("Portable folder:", final)
	return nil
}

func zipNativeKit(root, target string) error {
	f, err := os.Create(target + ".building")
	if err != nil {
		return err
	}
	w := zip.NewWriter(f)
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("package symlink unsupported: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		header.Method = zip.Deflate
		out, err := w.CreateHeader(header)
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(out, in)
		return err
	})
	closeZip := w.Close()
	closeFile := f.Close()
	if err != nil {
		return err
	}
	if closeZip != nil {
		return closeZip
	}
	if closeFile != nil {
		return closeFile
	}
	archive, err := zip.OpenReader(target + ".building")
	if err != nil {
		return err
	}
	for _, file := range archive.File {
		stream, e := file.Open()
		if e != nil {
			archive.Close()
			return e
		}
		_, e = io.Copy(io.Discard, stream)
		stream.Close()
		if e != nil {
			archive.Close()
			return e
		}
	}
	archive.Close()
	return os.Rename(target+".building", target)
}
