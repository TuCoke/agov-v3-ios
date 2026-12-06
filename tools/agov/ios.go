package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed ios_run.toml
var iosRunConfig []byte

type iosConfig struct{ SDKRoot, ResourceRoot, CLI string }

func iosExec(bin string, args ...string) error {
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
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

func packageIOS(cli, payload string) error {
	var opts iosBuildOptions
	if err := json.Unmarshal([]byte(payload), &opts); err != nil {
		return err
	}
	switch opts.Target {
	case "ios", "ipa", "deb":
	default:
		return fmt.Errorf("invalid iOS build target %q", opts.Target)
	}
	if strings.TrimSpace(opts.AppName) == "" || strings.TrimSpace(opts.AppPackage) == "" {
		return fmt.Errorf("missing app name or identifier")
	}
	var icon []byte
	if opts.Icon != "" {
		var err error
		icon, err = os.ReadFile(opts.Icon)
		if err != nil {
			return err
		}
		if _, err = png.DecodeConfig(bytes.NewReader(icon)); err != nil {
			return fmt.Errorf("invalid PNG icon: %w", err)
		}
	}
	command := exec.Command(cli, "configure")
	command.Stderr = os.Stderr
	current, err := command.Output()
	if err != nil {
		return err
	}
	var settings map[string]any
	if err = json.Unmarshal(current, &settings); err != nil {
		return err
	}
	build, ok := settings["build"].(map[string]any)
	if !ok {
		return fmt.Errorf("missing build configuration")
	}
	settings["appName"], settings["appPackage"], settings["autoRun"] = opts.AppName, opts.AppPackage, opts.AutoRun
	build["target"], build["outputType"], build["obfuscate"] = opts.Target, opts.Target, opts.Obfuscate
	encoded, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	if err = iosExec(cli, "configure", "-set", string(encoded)); err != nil {
		return err
	}
	if icon != nil {
		if err = os.WriteFile("resources/META-INF/appicon.png", icon, 0644); err != nil {
			return err
		}
	}
	args := []string{"build", "-t", opts.Target}
	if opts.Obfuscate {
		args = append(args, "-g")
	}
	return iosExec(cli, args...)
}

// Use a private modfile for the backend compiler. The project's go.mod stays
// pointed at the public declarations, including while gopls is indexing it.
func iosCompilerModule(root string) (func(), error) {
	runtimeSDK, err := filepath.Abs(filepath.Join(root, "ios", "sdk"))
	if err != nil {
		return nil, err
	}
	if !fileExists(filepath.Join(runtimeSDK, "go.mod")) {
		return nil, fmt.Errorf("missing iOS runtime SDK: %s", runtimeSDK)
	}
	stage, err := os.MkdirTemp("", "agov-ios-mod-")
	if err != nil {
		return nil, err
	}
	cleanup := func() { os.RemoveAll(stage) }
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

func cmdIOS(args []string) error {
	if len(args) == 0 || len(args) > 2 {
		return fmt.Errorf("usage: agov ios init|sdk|build|ipa|connect|deploy|run|source|prepare|start|stop|dap|usb [host:port]")
	}
	mode := args[0]
	if mode == "sync-sdk" && len(args) == 2 {
		return iosSyncSDK(args[1], true)
	}
	if mode == "usb" {
		a := []string{"-l", "-s", "127.0.0.1"}
		if id := os.Getenv("AGOV_IOS_UDID"); id != "" {
			a = append(a, "-u", id)
		}
		return iosExec("iproxy", append(a, "18820:8820")...)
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
	lookup, _ := exec.LookPath("autogo.exe")
	cli := iosValue(os.Getenv("AUTOGO_CLI"), cfg.CLI)
	chain := iosValue(os.Getenv("AUTOGO_RESOURCE_ROOT"), cfg.ResourceRoot, os.Getenv("AGOV_IOS_TOOLCHAIN_ROOT"))
	if chain == "" {
		for _, p := range []string{filepath.Join(kit, "toolchains", "iphone"), filepath.Join(kit, "toolchains"), filepath.Join(filepath.Dir(cli), "../.."), filepath.Join(os.Getenv("ProgramFiles"), "OpenIDEA"), "D:/Program Files/OpenIDEA"} {
			if dirExists(filepath.Join(p, "ios/sdk/iPhoneOS.sdk")) {
				chain = p
				break
			}
		}
	}
	if chain == "" {
		return fmt.Errorf("set AGOV_IOS_TOOLCHAIN_ROOT to the iOS toolchain directory")
	}
	if cli == "" {
		cli = filepath.Join(chain, "autogo/bin/autogo.exe")
		if !fileExists(cli) && lookup != "" {
			cli = lookup
		}
	}
	if err := os.Setenv("AUTOGO_RESOURCE_ROOT", chain); err != nil {
		return err
	}
	root := iosValue(os.Getenv("AGOV_V3_ROOT"), cfg.SDKRoot, filepath.Join(kit, "platform"))
	switch mode {
	case "build", "ipa", "package", "run", "source", "prepare", "dap":
		cleanup, e := iosCompilerModule(root)
		if e != nil {
			return e
		}
		defer cleanup()
	}
	if mode == "package" && len(args) == 2 {
		return packageIOS(cli, args[1])
	}
	if mode == "init" || mode == "sdk" {
		if !fileExists(filepath.Join(root, "ios/sdk/go.mod")) {
			return fmt.Errorf("missing v3 ios/sdk in %s; configure AGOV_V3_ROOT", root)
		}
		if mode == "init" {
			if fileExists("go.mod") || dirExists("AutoGo") {
				return fmt.Errorf("project already exists")
			}
			if err := iosExec(cli, "init", "-t", "ios"); err != nil {
				return err
			}
			// This directory was emitted by the init command immediately above.
			// Never remove an existing user's directory during an SDK update.
			if err := os.RemoveAll("AutoGo"); err != nil {
				return err
			}
			data, err := os.ReadFile("main.go")
			if err != nil {
				return err
			}
			if err = os.WriteFile("main.go", []byte(strings.ReplaceAll(string(data), "github.com/Dasongzi1366/AutoGo/", "gomaton.dev/sdk/")), 0644); err != nil {
				return err
			}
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
			settings := "[languages.go.buildTags]\nos = \"ios\"\narch = \"arm64\"\ncgo = \"1\"\n[languages.go.modules.env]\n"
			sys := filepath.ToSlash(filepath.Join(chain, "ios/sdk/iPhoneOS.sdk"))
			for _, item := range [][2]string{{"CC", "clang.exe"}, {"CXX", "clang++.exe"}} {
				cc := filepath.ToSlash(filepath.Join(chain, "android/ndk-r27c/toolchains/llvm/prebuilt/windows-x86_64/bin", item[1]))
				flags := fmt.Sprintf("\"%s\" -target arm64-apple-ios13.0 -isysroot \"%s\" \"-F%s/System/Library/SubFrameworks\" \"-F%s/System/Library/Frameworks/Accelerate.framework/Frameworks\" -fblocks", cc, sys, sys, sys)
				settings += item[0] + " = " + strconv.Quote(flags) + "\n"
			}
			if err := os.WriteFile(".openidea/settings.toml", []byte(settings), 0644); err != nil {
				return err
			}
		}
		if mode == "init" || !fileExists(".openidea/run.toml") {
			return os.WriteFile(".openidea/run.toml", iosRunConfig, 0644)
		}
		return nil
	}
	if mode == "build" || mode == "ipa" {
		if !fileExists("sdk/go.mod") {
			return fmt.Errorf("run agov ios sdk first")
		}
		target := "ios"
		if mode == "ipa" {
			target = "ipa"
		}
		return iosExec(cli, "build", "-t", target)
	}
	actions := map[string]string{"connect": "connect", "run": "run", "source": "run", "dap": "debug-adapter", "prepare": "prepare-run", "start": "start", "stop": "stop", "deploy": "deploy"}
	action, ok := actions[mode]
	if !ok {
		return fmt.Errorf("unknown iOS action %q", mode)
	}
	saved, err := os.ReadFile("device.local.txt")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	addr := iosValue(os.Getenv("AUTOGO_IOS_DEVICE"), strings.TrimSpace(string(saved)))
	if len(args) == 2 {
		addr = args[1]
	}
	host, port, err := net.SplitHostPort(addr)
	n, _ := strconv.Atoi(port)
	if err != nil || host == "" || strings.HasPrefix(host, "-") || n < 1 || n > 65535 {
		return fmt.Errorf("connect an iPhone first with agov ios connect host:port")
	}
	if mode == "connect" {
		if err := iosExec(cli, action, addr); err != nil {
			return err
		}
		return os.WriteFile("device.local.txt", []byte(addr), 0600)
	}
	a := []string{action}
	if mode == "source" {
		a = append(a, "-d")
	}
	return iosExec(cli, append(a, "-s", addr)...)
}
