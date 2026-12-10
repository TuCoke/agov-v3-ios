package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

//go:embed ios_run.toml
var iosRunConfig []byte

func iosStopCommands(config []byte, cli string) []byte {
	line := "stop-command = " + strconv.Quote("\""+filepath.ToSlash(cli)+"\" ios stop") + " # agov-managed-ios-stop"
	lines := strings.Split(string(config), "\n")
	for i, old := range lines {
		trimmed := strings.TrimSpace(old)
		if trimmed == "stop-command = \"agov ios stop\"" || (strings.HasPrefix(trimmed, "stop-command =") && strings.Contains(trimmed, "# agov-managed-ios-stop")) {
			lines[i] = line
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

type iosConfig struct{ SDKRoot, ResourceRoot, CLI string }

func iosExec(bin string, args ...string) error {
	// Build helpers must not inherit the DAP input stream. Only the adapter
	// consumes it, and cancellation must also terminate an active helper.
	cmd := backgroundCommandContext(buildCommandContext, bin, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func iosValue(values ...string) string {
	for _, v := range values {
		if v != "" && v != "auto" {
			return v
		}
	}
	return ""
}

func iosSyncSDK(root string, standalone bool) error {
	source := filepath.Join(root, "ios", "ide-sdk")
	if !fileExists(filepath.Join(source, "go.mod")) {
		return fmt.Errorf("missing v3 iOS SDK in %s", source)
	}
	stage, err := os.MkdirTemp(".", ".ios-sdk-*")
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(stage)
		}
	}()
	next := filepath.Join(stage, "new")
	if err = copyTree(source, next, map[string]bool{".git": true}); err != nil {
		return err
	}
	if standalone {
		// The standalone IPA template embeds its own resource archive.
		if err = copyTree(filepath.Join(root, "ios", "standalone-ide", "resource"), filepath.Join(next, "resource"), nil); err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(next, ".agov-ios-sdk"), []byte(source), 0644); err != nil {
		return err
	}
	old := filepath.Join(stage, "old")
	if info, e := os.Lstat("sdk"); e == nil {
		if !info.IsDir() || !fileExists("sdk/.agov-ios-sdk") {
			return fmt.Errorf("existing sdk is unmanaged")
		}
		if err = os.Rename("sdk", old); err != nil {
			return err
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	if err = os.Rename(next, "sdk"); err != nil {
		if dirExists(old) {
			if restore := os.Rename(old, "sdk"); restore != nil {
				cleanup = false
				return fmt.Errorf("restore SDK: %w (previous SDK kept at %s)", restore, old)
			}
		}
		return err
	}
	return nil
}

type iosBuildOptions struct {
	Target     string
	AppName    string
	AppPackage string
	AutoRun    bool
	Obfuscate  bool
	Icon       string
}

// Use a private modfile for the backend compiler. The project's go.mod stays
// pointed at the public declarations, including while gopls is indexing it.
func iosCompilerModule(root string) (func(), error) {
	runtimeSDK, err := filepath.Abs(filepath.Join(root, "ios", "sdk"))
	if err != nil {
		return nil, err
	}
	if err := validateIOSRuntimeSDK(runtimeSDK); err != nil {
		return nil, err
	}
	stage, err := os.MkdirTemp("", "agov-ios-mod-")
	if err != nil {
		return nil, err
	}
	oldFlags, flagsPresent := os.LookupEnv("GOFLAGS")
	oldWork, workPresent := os.LookupEnv("GOWORK")
	cleanup := func() {
		os.RemoveAll(stage)
		if flagsPresent {
			os.Setenv("GOFLAGS", oldFlags)
		} else {
			os.Unsetenv("GOFLAGS")
		}
		if workPresent {
			os.Setenv("GOWORK", oldWork)
		} else {
			os.Unsetenv("GOWORK")
		}
	}
	mod := filepath.Join(stage, "script.mod")
	for _, ext := range []string{"mod", "sum"} {
		data, e := os.ReadFile("go." + ext)
		if ext == "sum" && os.IsNotExist(e) {
			continue
		}
		if e == nil {
			e = os.WriteFile(filepath.Join(stage, "script."+ext), data, 0600)
		}
		if e != nil {
			cleanup()
			return nil, e
		}
	}
	goBin := resolveEnv().goBin
	inspect := exec.Command(goBin, "mod", "edit", "-json", mod)
	raw, err := inspect.Output()
	if err != nil {
		cleanup()
		return nil, err
	}
	var m struct {
		Replace []struct {
			Old, New struct{ Path, Version string }
		}
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		cleanup()
		return nil, err
	}
	edits := []string{"mod", "edit", "-replace=gomaton.dev/sdk=" + runtimeSDK}
	for _, r := range m.Replace {
		if r.Old.Path == "gomaton.dev/sdk" || r.New.Version != "" || filepath.IsAbs(r.New.Path) {
			continue
		}
		path, e := filepath.Abs(r.New.Path)
		if e != nil {
			cleanup()
			return nil, e
		}
		key := r.Old.Path
		if r.Old.Version != "" {
			key += "@" + r.Old.Version
		}
		edits = append(edits, "-replace="+key+"="+path)
	}
	if err = iosExec(goBin, append(edits, mod)...); err != nil {
		cleanup()
		return nil, err
	}
	flag := "-modfile=" + filepath.ToSlash(mod)
	if strings.ContainsAny(flag, " \t") {
		flag = strconv.Quote(flag)
	}
	if err = os.Setenv("GOFLAGS", strings.TrimSpace(os.Getenv("GOFLAGS")+" "+flag)); err != nil {
		cleanup()
		return nil, err
	}
	if err = os.Setenv("GOWORK", "off"); err != nil {
		cleanup()
		return nil, err
	}
	return cleanup, nil
}

// The editor's public declarations are not the compiler runtime. In particular,
// the generated entry imports the root package to initialize private services.
// Reject a partially updated portable kit before creating a compiler modfile.
func validateIOSRuntimeSDK(root string) error {
	for _, relative := range []string{"go.mod", "runtime_ios.go", "internal/idehost/server.go"} {
		if !fileExists(filepath.Join(root, filepath.FromSlash(relative))) {
			return fmt.Errorf("iOS 运行 SDK 不完整，缺少 %s；请同步完整的 platform/ios/sdk 与配套 agov CLI（当前路径：%s）", relative, root)
		}
	}
	return nil
}

func cmdIOS(args []string) error {
	if len(args) == 1 && args[0] == "version" {
		return printIOSCIVersion()
	}
	if len(args) > 0 && args[0] == "push" {
		return cmdIOSPush(args[1:])
	}
	if len(args) == 0 || (len(args) > 2 && args[0] != "accept") {
		return fmt.Errorf("usage: agov ios init|sdk|build|ipa|connect|deploy|run|source|prepare|start|stop|dap|usb [usb|UDID]")
	}
	mode := args[0]
	if mode == "source" {
		mode = "run"
	}

	if mode == "sync-sdk" && len(args) == 2 {
		return iosSyncSDK(args[1], true)
	}
	if mode == "usb" {
		tool, err := deviceTool()
		if err != nil {
			return err
		}
		id, err := selectIOSDevice(tool, os.Getenv("AGOV_IOS_UDID"))
		if err != nil {
			return err
		}
		return iosExec(tool, "forward", "18820", "8820", "--udid="+id)
	}
	if mode == "connect" || mode == "start" || mode == "stop" || mode == "deploy" || mode == "prepare" || mode == "status" || mode == "logs" {
		return cmdNativeIOS(mode, "", "", args)
	}
	cfg := iosConfig{}
	if data, err := os.ReadFile("autogo.local.json"); err == nil {
		if err = json.Unmarshal([]byte(strings.TrimPrefix(string(data), "\uFEFF")), &cfg); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	exe, _ := os.Executable()
	kit := filepath.Clean(filepath.Join(filepath.Dir(exe), "../.."))
	chain := iosValue(os.Getenv("AGOV_IOS_TOOLCHAIN_ROOT"), cfg.ResourceRoot, os.Getenv("AUTOGO_RESOURCE_ROOT"))
	if chain == "" {
		for _, p := range []string{filepath.Join(kit, "toolchains", "iphone"), filepath.Join(kit, "toolchains"), filepath.Join(os.Getenv("ProgramFiles"), "OpenIDEA"), "D:/Program Files/OpenIDEA"} {
			if dirExists(filepath.Join(p, "ios/sdk/iPhoneOS.sdk")) {
				chain = p
				break
			}
		}
	}
	if chain == "" {
		if runtime.GOOS == "darwin" {
			chain = "xcode"
		}
	}
	if chain == "" {
		return fmt.Errorf("set AGOV_IOS_TOOLCHAIN_ROOT to the iOS toolchain directory")
	}
	root := iosValue(os.Getenv("AGOV_V3_ROOT"), cfg.SDKRoot, filepath.Join(kit, "platform"))
	if os.Getenv("AGOV_V3_ROOT") == "" && cfg.SDKRoot == "" {
		candidate := filepath.Clean(filepath.Join(filepath.Dir(exe), ".."))
		if fileExists(filepath.Join(candidate, "ios", "sdk", "go.mod")) {
			root = candidate
		}
	}
	if mode == "build" || mode == "ipa" {
		fmt.Println("正在编译 iOS…")
		return buildNativeIOS(root, chain)
	}
	if mode == "dap" {
		return cmdIOSDAP(root, chain)
	}
	if mode == "accept" {
		return cmdIOSAccept(root, chain, args[1:])
	}
	if mode == "report" && len(args) == 2 {
		return reportIOSAcceptance(root, args[1])
	}
	if mode == "native-imgui" {
		fmt.Println("正在从源码编译 iOS ImGui…")
		return buildIOSImGui(root, chain)
	}
	if mode == "host" {
		host := iosHostOptions{FrontBoard: true, Role: "host"}
		if len(args) == 2 {
			if err := json.Unmarshal([]byte(args[1]), &host); err != nil {
				return err
			}
		}
		if host.Role != "host" && host.Role != "client" {
			return fmt.Errorf("invalid display role")
		}
		if host.Role == "client" && host.AppGroup == "" {
			return fmt.Errorf("client requires an App Group")
		}
		fmt.Println("正在编译 iOS 宿主…")
		return compileIOSNative(root, chain, "", nil, host, false)
	}
	if mode == "package" && len(args) == 2 {
		var options iosBuildOptions
		if err := json.Unmarshal([]byte(args[1]), &options); err != nil {
			return err
		}
		if err := validateIOSBuildOptions(options); err != nil {
			return err
		}
		fmt.Println("正在编译 iOS…")
		return buildNativeIOSOptions(root, chain, &options)
	}
	if mode == "connect" || mode == "run" || mode == "start" || mode == "stop" || mode == "deploy" || mode == "prepare" || mode == "status" || mode == "logs" {
		return cmdNativeIOS(mode, root, chain, args)
	}
	if mode == "init" || mode == "sdk" {
		if !fileExists(filepath.Join(root, "ios/sdk/go.mod")) {
			return fmt.Errorf("missing v3 ios/sdk in %s; configure AGOV_V3_ROOT", root)
		}
		if mode == "init" {
			if fileExists("go.mod") || dirExists("AutoGo") {
				return fmt.Errorf("project already exists")
			}
			if err := initNativeIOS(); err != nil {
				return err
			}
			if len(args) == 2 {
				if err := iosExec(resolveEnv().goBin, "mod", "edit", "-module="+args[1]); err != nil {
					return err
				}
			}
		}
		if err := ensureIOSProjectMetadata(); err != nil {
			return err
		}
		if err := iosSyncSDK(root, false); err != nil {
			return err
		}
		edits := []string{"mod", "edit", "-require=gomaton.dev/sdk@v0.0.0", "-replace=gomaton.dev/sdk=./sdk"}
		if mode == "init" || !dirExists("AutoGo") {
			edits = append(edits, "-droprequire=github.com/Dasongzi1366/AutoGo", "-dropreplace=github.com/Dasongzi1366/AutoGo")
		}
		if err := iosExec(resolveEnv().goBin, edits...); err != nil {
			return err
		}
		if err := os.MkdirAll(".openidea", 0755); err != nil {
			return err
		}
		if !fileExists(".openidea/settings.toml") {
			toolchain, err := resolveIOSToolchain(chain)
			if err != nil {
				return err
			}
			settings := "[languages.go.buildTags]\nos = \"ios\"\narch = \"arm64\"\ncgo = \"1\"\n[languages.go.modules.env]\n"
			sys := filepath.ToSlash(toolchain.sdk)
			for _, item := range [][2]string{{"CC", toolchain.clang}, {"CXX", toolchain.clangxx}} {
				cc := filepath.ToSlash(item[1])
				flags := fmt.Sprintf("\"%s\" -target %s -isysroot \"%s\" \"-F%s/System/Library/SubFrameworks\" \"-F%s/System/Library/Frameworks/Accelerate.framework/Frameworks\" -fblocks", cc, toolchain.triple, sys, sys, sys)
				settings += item[0] + " = " + strconv.Quote(flags) + "\n"
			}
			if err := os.WriteFile(".openidea/settings.toml", []byte(settings), 0644); err != nil {
				return err
			}
		}
		if mode == "init" || !fileExists(".openidea/run.toml") {
			return os.WriteFile(".openidea/run.toml", iosStopCommands(iosRunConfig, exe), 0644)
		}
		if run, e := os.ReadFile(".openidea/run.toml"); e == nil {
			if !strings.Contains(string(run), "user:ios-debug") {
				addition := "\n[[configurations]]\nid = \"user:ios-debug\"\nname = \"iOS · 断点调试\"\ncommand = \"agov\"\nargs = [\"ios\",\"run\"]\ndebug-adapter = \"agov-ios\"\nstop-command = \"agov ios stop\"\n"
				run = append(run, []byte(addition)...)
			}
			return os.WriteFile(".openidea/run.toml", iosStopCommands(run, exe), 0644)
		}
		return nil
	}
	return fmt.Errorf("unknown own iOS action %q", mode)
}
