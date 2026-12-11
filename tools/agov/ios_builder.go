package main

import (
	"archive/zip"
	"crypto/sha256"
	"debug/macho"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"howett.net/plist"
)

type iosToolchain struct {
	clang, clangxx, ar, linker, sdk, triple, platform, version string
	simulator                                                  bool
}

func resolveIOSToolchain(chain string) (iosToolchain, error) {
	t := iosToolchain{triple: "arm64-apple-ios13.0", platform: "ios", version: "26.2", sdk: filepath.Join(chain, "ios", "sdk", "iPhoneOS.sdk"), simulator: os.Getenv("AGOV_IOS_SDK") == "iphonesimulator"}
	bin := filepath.Join(chain, "android", "ndk-r27c", "toolchains", "llvm", "prebuilt", nativeHostTag(), "bin")
	t.clang = filepath.Join(bin, "clang"+exeSuffix())
	t.clangxx = filepath.Join(bin, "clang++"+exeSuffix())
	t.ar = filepath.Join(bin, "llvm-ar"+exeSuffix())
	t.linker = filepath.Join(chain, "ios", "llvm", "bin", "ld64.lld"+exeSuffix())
	if runtime.GOOS == "darwin" {
		sdk := "iphoneos"
		if t.simulator {
			sdk = "iphonesimulator"
			t.platform = "ios-simulator"
			t.triple += "-simulator"
		}
		query := func(args ...string) (string, error) {
			b, e := buildOutput("", nil, "xcrun", append([]string{"--sdk", sdk}, args...)...)
			return strings.TrimSpace(string(b)), e
		}
		var err error
		if t.sdk, err = query("--show-sdk-path"); err != nil {
			return t, err
		}
		if t.version, err = query("--show-sdk-version"); err != nil {
			return t, err
		}
		if t.clang, err = query("-f", "clang"); err != nil {
			return t, err
		}
		if t.clangxx, err = query("-f", "clang++"); err != nil {
			return t, err
		}
		if t.ar, err = query("-f", "ar"); err != nil {
			return t, err
		}
		t.linker = t.clangxx
	} else if t.simulator {
		return t, fmt.Errorf("iOS simulator compilation requires macOS and Xcode")
	}
	if data, e := os.ReadFile(filepath.Join(t.sdk, "SDKSettings.json")); e == nil {
		var settings struct{ Version string }
		if json.Unmarshal(data, &settings) == nil && settings.Version != "" {
			t.version = settings.Version
		}
	}
	for _, file := range []string{t.clang, t.clangxx, t.ar, t.linker} {
		if !fileExists(file) {
			return t, fmt.Errorf("missing iOS compiler component: %s", file)
		}
	}
	if !dirExists(t.sdk) {
		return t, fmt.Errorf("missing iOS SDK: %s", t.sdk)
	}
	return t, nil
}

func readIOSPlist(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var value map[string]any
	_, err = plist.Unmarshal(data, &value)
	return value, err
}

func writeIOSPlist(path string, value map[string]any) error {
	data, err := plist.Marshal(value, plist.XMLFormat)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func nextIOSBuild(root string) (int, error) {
	policy, err := loadIOSVersionPolicy(root)
	if err != nil {
		return 0, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return 0, err
	}
	state := filepath.Join(home, ".agov", "ios-build-number")
	unlock, err := buildLock(state + ".lock")
	if err != nil {
		return 0, err
	}
	defer unlock()
	number := policy.BaselineBuild - 1
	if data, e := os.ReadFile(state); e == nil {
		if n, e := strconv.Atoi(strings.TrimSpace(string(data))); e == nil && n > number {
			number = n
		}
	}
	for _, folder := range []string{"device-probe", "supervised", ""} {
		if info, e := readIOSPlist(filepath.Join(root, "out", "ios", folder, "Payload", "AGScript.app", "Info.plist")); e == nil {
			if n, e := strconv.Atoi(fmt.Sprint(info["CFBundleVersion"])); e == nil && n > number {
				number = n
			}
		}
	}
	number++
	if override := os.Getenv("AGOV_IOS_BUILD_NUMBER"); override != "" {
		number, err = strconv.Atoi(override)
		if err != nil || number < policy.BaselineBuild {
			return 0, fmt.Errorf("invalid iOS build number")
		}
	}
	if err = os.WriteFile(state+".tmp", []byte(strconv.Itoa(number)), 0600); err != nil {
		return 0, err
	}
	return number, os.Rename(state+".tmp", state)
}

type iosHostOptions struct {
	Probe, FrontBoard, Supervise, ProjectResources bool
	RunOnly                                        bool
	Archive, AppGroup, Role, ProjectDir            string
}

func compileIOSProject(root, chain, project string, options *iosBuildOptions) error {
	return compileIOSNative(root, chain, project, options, iosHostOptions{FrontBoard: true, Probe: os.Getenv("AGOV_IOS_ACCEPTANCE") == "1"}, true)
}

func compileIOSNative(root, chain, project string, options *iosBuildOptions, host iosHostOptions, projectBuild bool) error {
	t, err := resolveIOSToolchain(chain)
	if err != nil {
		return err
	}
	if t.simulator && host.FrontBoard {
		return fmt.Errorf("standalone FrontBoard project requires an iPhoneOS target")
	}
	goBin := resolveEnv().goBin
	compiler := goBin
	if options != nil && options.Obfuscate {
		compiler, err = ensureGarble(resolveEnv())
		if err != nil {
			return err
		}
	}
	output := filepath.Join(project, "build", "ios")
	if !projectBuild {
		project = filepath.Join(root, "ios", "examples")
		output = filepath.Join(root, "out", "ios")
		if host.Probe {
			output = filepath.Join(output, "device-probe")
		} else if host.AppGroup != "" {
			output = filepath.Join(output, "group-"+host.Role)
		} else if host.Supervise {
			output = filepath.Join(output, "supervised")
		}
	}
	app := filepath.Join(output, "Payload", "AGScript.app")
	if err = os.MkdirAll(app, 0755); err != nil {
		return err
	}
	compilerFlags := func(compiler string) string {
		return strconv.Quote(filepath.ToSlash(compiler)) + " -target " + t.triple + " -isysroot " + strconv.Quote(filepath.ToSlash(t.sdk)) + " " + strconv.Quote("-F"+filepath.ToSlash(filepath.Join(t.sdk, "System/Library/SubFrameworks"))) + " " + strconv.Quote("-F"+filepath.ToSlash(filepath.Join(t.sdk, "System/Library/Frameworks/Accelerate.framework/Frameworks"))) + " -fblocks -Wno-deprecated-declarations"
	}
	path := filepath.Dir(goBin) + string(os.PathListSeparator) + filepath.Dir(t.ar) + string(os.PathListSeparator) + os.Getenv("PATH")
	environment := buildEnvironment(os.Environ(), map[string]string{"GOOS": "ios", "GOARCH": "arm64", "CGO_ENABLED": "1", "CC": compilerFlags(t.clang), "CXX": compilerFlags(t.clangxx), "PATH": path})
	if !projectBuild {
		environment = buildEnvironment(environment, map[string]string{"GOFLAGS": "", "GOWORK": "off"})
	}
	archive := filepath.Join(output, "app.a")
	if host.Archive != "" {
		archive = host.Archive
	} else {
		// The staging path is deliberately private and temporary. Strip it from
		// compiler action inputs so unchanged SDK/CGo packages can reuse Go's cache.
		args := []string{"build", "-trimpath", "-buildvcs=false"}
		if projectBuild {
			args = append(args, "-mod=mod")
		}
		if host.Probe || t.simulator {
			args = append(args, "-tags=sdkprobe", "-cover", "-covermode=atomic", "-coverpkg=gomaton.dev/sdk/...")
		}
		entry := "."
		if !projectBuild {
			entry = "./ios-app"
		}
		args = append(args, "-ldflags=-extar="+filepath.Base(t.ar), "-buildmode=c-archive", "-o", archive, entry)
		if options != nil && options.Obfuscate {
			module, e := os.ReadFile(filepath.Join(project, "go.mod"))
			if e != nil {
				return e
			}
			name := ""
			for _, line := range strings.Split(string(module), "\n") {
				fields := strings.Fields(line)
				if len(fields) == 2 && fields[0] == "module" {
					name = strings.Trim(fields[1], "\"")
					break
				}
			}
			if name == "" {
				return fmt.Errorf("project module is required for obfuscation")
			}
			environment = buildEnvironment(environment, map[string]string{"GOGARBLE": name})
			args = append([]string{"-literals"}, args...)
		}
		if _, err = buildOutput(project, environment, compiler, args...); err != nil {
			return err
		}
	}
	source := filepath.Join(root, "ios", "runtime", "app")
	var objects []string
	units := []string{"main", "jetsam_guard", "input_panel", "host_ui", "display_host", "frontboard_scene", "application_support", "text_input", "keyboard_panel", "frontboard_bootstrap", "virtual_digitizer", "system_overlay", "overlay_runner", "session", "uikit_bridge", "frame_pipe", "control_pipe", "group_host", "group_client", "worker"}
	if !projectBuild {
		units = append(units, "script_service")
	}
	for _, unit := range units {
		object := filepath.Join(output, "script-app-"+unit+".o")
		flags := []string{}
		if !projectBuild {
			flags = append(flags, "-DAGOV_SOURCE_PUSH")
		}
		if host.Probe || t.simulator {
			flags = append(flags, "-DAGOV_SIM_FIXTURES")
		}
		if host.Probe {
			flags = append(flags, "-DAGOV_DEVICE_PROBE")
		}
		if host.ProjectResources {
			flags = append(flags, "-DAGOV_PROJECT_RESOURCES")
		}
		flags = append(flags, "-target", t.triple, "-isysroot", t.sdk, "-F"+filepath.Join(t.sdk, "System/Library/SubFrameworks"), "-I"+filepath.Join(root, "ios/sdk/internal/vdisplayhost"), "-fblocks", "-fobjc-arc", "-c", filepath.Join(source, unit+".m"), "-o", object)
		if err = compileIOSObject(root, t, flags, object); err != nil {
			return err
		}
		objects = append(objects, object)
	}
	if host.Probe || t.simulator {
		object := filepath.Join(output, "simulator-console.o")
		if err = compileIOSObject(root, t, []string{"-target", t.triple, "-isysroot", t.sdk, "-F" + filepath.Join(t.sdk, "System/Library/SubFrameworks"), "-I" + filepath.Join(root, "ios/sdk/internal/vdisplayhost"), "-fblocks", "-fobjc-arc", "-c", filepath.Join(root, "ios/ci/simulator/console.m"), "-o", object}, object); err != nil {
			return err
		}
		objects = append(objects, object)
	}
	var flags []string
	if runtime.GOOS == "darwin" {
		flags = []string{"-target", t.triple, "-isysroot", t.sdk, "-Wl,-export_dynamic"}
	} else {
		flags = []string{"-export_dynamic", "-arch", "arm64", "-platform_version", t.platform, "13.0", t.version, "-syslibroot", t.sdk}
	}
	executable := filepath.Join(app, "AGScript")
	flags = append(flags, "-o", executable)
	flags = append(flags, objects...)
	flags = append(flags, archive)
	for _, name := range []string{"libagov_ppocr.a", "libagov_yolo.a", "libncnn.a", "libagov_opencv.a"} {
		if lib := filepath.Join(root, "out", "ios", "vision", name); fileExists(lib) {
			flags = append(flags, lib)
		}
	}
	if lib := filepath.Join(root, "out", "ios", "imgui", "libagov_imgui.a"); fileExists(lib) {
		flags = append(flags, lib, "-framework", "Metal", "-framework", "MetalKit")
	}
	if runtime.GOOS != "darwin" {
		libraries, _ := filepath.Glob(filepath.Join(chain, "ios/llvm/lib/clang/*/lib/darwin/libclang_rt.ios.a"))
		sort.Strings(libraries)
		if len(libraries) > 0 {
			flags = append(flags, libraries[len(libraries)-1])
		}
	}
	flags = append(flags, "-lc++", "-lSystem", "-lobjc")
	for _, framework := range []string{"JavaScriptCore", "ImageIO", "Foundation", "UIKit", "CoreFoundation", "CoreGraphics", "QuartzCore", "IOKit", "Security", "VideoToolbox", "CoreVideo", "CoreMedia", "Accelerate", "IOSurface", "NetworkExtension", "UserNotifications", "Photos", "MobileCoreServices", "AVFoundation", "AudioToolbox"} {
		flags = append(flags, "-framework", framework)
	}
	flags = append(flags, "-lresolv")
	info, err := readIOSPlist(filepath.Join(source, "Info.plist"))
	if err != nil {
		return err
	}
	// Increase installable package versions, not every interactive script run.
	// Stable metadata also avoids needless binary changes for unchanged scripts.
	if !host.RunOnly {
		number, e := nextIOSBuild(root)
		if e != nil {
			return e
		}
		info["CFBundleShortVersionString"] = fmt.Sprintf("%d.%d", number/10, number%10)
		info["CFBundleVersion"] = strconv.Itoa(number)
	}
	info["AGFrontBoardHost"] = host.FrontBoard
	if projectBuild {
		info["CFBundleIdentifier"] = "dev.gomaton.ideproject"
		info["CFBundleDisplayName"] = "AutoAgent Script"
	}
	if t.simulator {
		info["CFBundleSupportedPlatforms"] = []string{"iPhoneSimulator"}
	}
	if host.AppGroup != "" {
		info["AGDisplayGroup"] = host.AppGroup
		info["AGDisplayRole"] = host.Role
		if host.Role == "client" {
			info["CFBundleIdentifier"] = fmt.Sprint(info["CFBundleIdentifier"]) + ".client"
		}
	}
	if host.Supervise {
		info["AGSuperviseScript"] = true
	}
	delete(info, "AGExperimentalSystemOverlay")
	delete(info, "UIApplicationSceneManifest")
	if options != nil {
		info["CFBundleIdentifier"] = options.AppPackage
		info["CFBundleDisplayName"] = options.AppName
		info["AGAutoRun"] = options.AutoRun
	}
	if options != nil && options.Icon != "" {
		icons := filepath.Join(project, ".agov-ios-icons")
		if err = prepareIOSIcons(options.Icon, icons); err != nil {
			return err
		}
		for _, name := range []string{"AppIcon60x60@2x.png", "AppIcon60x60@3x.png", "AppIcon76x76@2x.png", "AppIcon83.5x83.5@2x.png"} {
			if err = copyBuildFile(filepath.Join(icons, name), filepath.Join(app, name)); err != nil {
				return err
			}
		}
		info["CFBundleIcons"] = map[string]any{"CFBundlePrimaryIcon": map[string]any{"CFBundleIconFiles": []string{"AppIcon60x60"}}}
		info["CFBundleIcons~ipad"] = map[string]any{"CFBundlePrimaryIcon": map[string]any{"CFBundleIconFiles": []string{"AppIcon76x76", "AppIcon83.5x83.5"}}}
	}
	if projectBuild && dirExists(filepath.Join(project, "resources")) {
		if err = copyTree(filepath.Join(project, "resources"), filepath.Join(app, "resources"), nil); err != nil {
			return err
		}
	}
	for _, folder := range []string{"ocr", "ocr-v2"} {
		for _, name := range []string{"det.param", "det.bin", "rec.param", "rec.bin"} {
			if err = copyBuildFile(filepath.Join(root, "ios/resources/models", folder, name), filepath.Join(app, "models", folder, name)); err != nil {
				return err
			}
		}
		if folder == "ocr-v2" {
			if err = copyBuildFile(filepath.Join(root, "ios/resources/models", folder, "ppocr_keys_v1.txt"), filepath.Join(app, "models", folder, "ppocr_keys_v1.txt")); err != nil {
				return err
			}
		}
	}
	infoPath := filepath.Join(app, "Info.plist")
	if err = writeIOSPlist(infoPath, info); err != nil {
		return err
	}
	// A script can be launched outside an installed application registration.
	// Embed the same identity that is shipped beside it for Foundation/UIKit.
	flags = append(flags, "-sectcreate", "__TEXT", "__info_plist", infoPath)
	if _, err = buildOutput("", nil, t.linker, flags...); err != nil {
		return err
	}
	if host.ProjectResources {
		if err = copyBuildFile(filepath.Join(output, "project.rc"), filepath.Join(app, "project.rc")); err != nil {
			return err
		}
	}
	if !host.FrontBoard {
		return zipIOSApp(app, filepath.Join(output, "AGScript-unsigned.ipa"))
	}
	entitlements, err := readIOSPlist(filepath.Join(source, "frontboard.entitlements"))
	if err != nil {
		return err
	}
	entitlements["application-identifier"] = info["CFBundleIdentifier"]
	if host.AppGroup != "" {
		entitlements["com.apple.security.application-groups"] = []any{host.AppGroup}
	}
	entitlementPath := filepath.Join(output, "frontboard.entitlements")
	if err = writeIOSPlist(entitlementPath, entitlements); err != nil {
		return err
	}
	self, _ := os.Executable()
	signer := filepath.Join(filepath.Dir(self), "ios-sign"+exeSuffix())
	if !fileExists(signer) {
		signer = filepath.Join(root, "out", "ios", "hosttools", "ios-sign"+exeSuffix())
		if err = os.MkdirAll(filepath.Dir(signer), 0755); err != nil {
			return err
		}
		hostEnvironment := buildEnvironment(os.Environ(), map[string]string{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH, "CGO_ENABLED": "0", "GOWORK": "off", "GOFLAGS": ""})
		if _, err = buildOutput(filepath.Join(root, "tools", "ios-sign"), hostEnvironment, goBin, "build", "-o", signer, "."); err != nil {
			return err
		}
	}
	if _, err = buildOutput("", nil, signer, executable, entitlementPath, infoPath, fmt.Sprint(info["CFBundleIdentifier"])); err != nil {
		return err
	}
	if err = verifyIOSCodeSignature(executable, infoPath, entitlements); err != nil {
		return err
	}
	if host.RunOnly {
		return nil
	}
	if err = zipIOSApp(app, filepath.Join(output, "AGScript-unsigned.ipa")); err != nil {
		return err
	}
	return copyBuildFile(filepath.Join(output, "AGScript-unsigned.ipa"), filepath.Join(output, "AGScript-trollstore.ipa"))
}

func zipIOSApp(app, target string) error {
	file, err := os.CreateTemp(filepath.Dir(target), "ipa-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	z := zip.NewWriter(file)
	err = filepath.WalkDir(app, func(path string, entry os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("app symlink unsupported: %s", path)
		}
		rel, e := filepath.Rel(app, path)
		if e != nil {
			return e
		}
		header := &zip.FileHeader{Name: "Payload/AGScript.app/" + filepath.ToSlash(rel), Method: zip.Deflate}
		header.SetMode(0644)
		switch rel {
		case "AGScript", "agoverlayd", "floatball", "libgoeval.dylib":
			header.SetMode(0755)
		}
		output, e := z.CreateHeader(header)
		if e != nil {
			return e
		}
		input, e := os.Open(path)
		if e != nil {
			return e
		}
		defer input.Close()
		_, e = io.Copy(output, input)
		return e
	})
	closeZip := z.Close()
	closeFile := file.Close()
	if err != nil {
		return err
	}
	if closeZip != nil {
		return closeZip
	}
	if closeFile != nil {
		return closeFile
	}
	return os.Rename(name, target)
}

func verifyIOSCodeSignature(path, infoPath string, entitlements map[string]any) error {
	f, err := macho.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if f.Cpu != macho.CpuArm64 || f.Type != macho.TypeExec {
		return fmt.Errorf("expected ARM64 iOS executable")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var signature []byte
	for _, load := range f.Loads {
		raw := load.Raw()
		if len(raw) >= 16 && binary.LittleEndian.Uint32(raw) == 0x1d {
			offset := uint64(binary.LittleEndian.Uint32(raw[8:]))
			length := uint64(binary.LittleEndian.Uint32(raw[12:]))
			if offset+length > uint64(len(data)) {
				return fmt.Errorf("invalid code signature bounds")
			}
			signature = data[offset : offset+length]
		}
	}
	if len(signature) < 12 || binary.BigEndian.Uint32(signature) != 0xfade0cc0 {
		return fmt.Errorf("missing iOS signature SuperBlob")
	}
	count := binary.BigEndian.Uint32(signature[8:])
	if uint64(count)*8+12 > uint64(len(signature)) {
		return fmt.Errorf("invalid signature index")
	}
	blobs := map[uint32][]byte{}
	for i := uint32(0); i < count; i++ {
		entry := signature[12+i*8:]
		slot, offset := binary.BigEndian.Uint32(entry), binary.BigEndian.Uint32(entry[4:])
		if uint64(offset)+8 > uint64(len(signature)) {
			return fmt.Errorf("invalid signature slot")
		}
		length := binary.BigEndian.Uint32(signature[offset+4:])
		if uint64(offset)+uint64(length) > uint64(len(signature)) {
			return fmt.Errorf("invalid signature blob")
		}
		blobs[slot] = signature[offset : offset+length]
	}
	cd := blobs[0]
	if len(cd) < 40 || len(blobs[5]) < 8 {
		return fmt.Errorf("missing code directory or entitlements")
	}
	hashOffset, specialCount, codeCount, codeLimit := binary.BigEndian.Uint32(cd[16:]), binary.BigEndian.Uint32(cd[24:]), binary.BigEndian.Uint32(cd[28:]), binary.BigEndian.Uint32(cd[32:])
	if cd[36] != 32 || cd[37] != 2 || cd[39] > 20 || uint64(codeLimit) > uint64(len(data)) {
		return fmt.Errorf("invalid code directory hashes")
	}
	pageSize := uint32(1) << cd[39]
	if codeCount != (codeLimit+pageSize-1)/pageSize {
		return fmt.Errorf("signature page count mismatch")
	}
	checkHash := func(offset int64, payload []byte) bool {
		if offset < 0 || offset+32 > int64(len(cd)) {
			return false
		}
		sum := sha256.Sum256(payload)
		return string(cd[offset:offset+32]) == string(sum[:])
	}
	for i := uint32(0); i < codeCount; i++ {
		end := (i + 1) * pageSize
		if end > codeLimit {
			end = codeLimit
		}
		if !checkHash(int64(hashOffset)+int64(i)*32, data[i*pageSize:end]) {
			return fmt.Errorf("signature page hash mismatch: %d", i)
		}
	}
	info, err := os.ReadFile(infoPath)
	if err != nil {
		return err
	}
	if specialCount < 5 || !checkHash(int64(hashOffset)-32, info) || !checkHash(int64(hashOffset)-5*32, blobs[5]) {
		return fmt.Errorf("signature metadata hash mismatch")
	}
	var decoded map[string]any
	if _, err = plist.Unmarshal(blobs[5][8:], &decoded); err != nil {
		return err
	}
	if !reflect.DeepEqual(decoded, entitlements) {
		return fmt.Errorf("signed entitlements mismatch")
	}
	return nil
}
