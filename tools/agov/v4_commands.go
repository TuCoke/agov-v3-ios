package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ProjectConfig represents the unified v4 resources/META-INF/agov.toml schema.
type ProjectConfig struct {
	Platform        string `json:"platform"`
	AppName         string `json:"appName"`
	PackageName     string `json:"packageName"`
	VersionName     string `json:"versionName"`
	VersionCode     int    `json:"versionCode"`
	ABIs            string `json:"abis,omitempty"`
	BundleID        string `json:"bundleId,omitempty"`
	TeamID          string `json:"teamId,omitempty"`
	MinOSVersion    string `json:"minOsVersion,omitempty"`
	WebUI           bool   `json:"webui"`
	OnlyUsedSO      bool   `json:"onlyUsedSo"`
	Garble          bool   `json:"garble"`
	UpdateServerURL string `json:"updateServerUrl,omitempty"`
}

func defaultProjectConfig(platform, dir string) ProjectConfig {
	name := filepath.Base(dir)
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "app"
	}
	clean := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(strings.ToLower(name), "")
	if clean == "" {
		clean = "app"
	}
	cfg := ProjectConfig{
		Platform:    platform,
		AppName:     name,
		PackageName: "dev.agov." + clean,
		VersionName: "1.0.0",
		VersionCode: 1,
		OnlyUsedSO:  true,
	}
	if platform == "ios" {
		cfg.BundleID = "dev.agov." + clean
		cfg.MinOSVersion = "13.0"
	} else {
		cfg.Platform = "android"
		cfg.ABIs = "arm64-v8a"
	}
	return cfg
}

func configPathForProject(projDir string) string {
	p := filepath.Join(projDir, "resources", "META-INF", "agov.toml")
	if fileExists(p) {
		return p
	}
	legacy := filepath.Join(projDir, "resources", "META-INF", "AutoGo.toml")
	if fileExists(legacy) {
		return legacy
	}
	return p
}

func loadProjectConfig(projDir, platform string) (ProjectConfig, error) {
	cfg := defaultProjectConfig(platform, projDir)
	p := configPathForProject(projDir)
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		unq := strings.Trim(v, `"`)
		switch k {
		case "platform":
			if unq != "" {
				cfg.Platform = unq
			}
		case "appName", "app_name":
			cfg.AppName = unq
		case "packageName", "appPackage", "package_name":
			cfg.PackageName = unq
		case "versionName", "version_name":
			cfg.VersionName = unq
		case "versionCode", "version_code":
			if n, err := strconv.Atoi(unq); err == nil {
				cfg.VersionCode = n
			}
		case "abis":
			cfg.ABIs = unq
		case "bundleId", "bundle_id":
			cfg.BundleID = unq
		case "teamId", "team_id":
			cfg.TeamID = unq
		case "minOsVersion", "min_os_version":
			cfg.MinOSVersion = unq
		case "webui":
			cfg.WebUI = unq == "true"
		case "onlyUsedSo", "only_used_so":
			cfg.OnlyUsedSO = unq == "true"
		case "garble":
			cfg.Garble = unq == "true"
		case "updateServerUrl", "update_server_url":
			cfg.UpdateServerURL = unq
		}
	}
	if platform != "" {
		cfg.Platform = platform
	}
	return cfg, nil
}

func saveProjectConfig(projDir string, cfg ProjectConfig) error {
	p := filepath.Join(projDir, "resources", "META-INF", "agov.toml")
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# AutoGo / agov v4 project configuration\n")
	fmt.Fprintf(&b, "platform = %q\n", cfg.Platform)
	fmt.Fprintf(&b, "appName = %q\n", cfg.AppName)
	fmt.Fprintf(&b, "packageName = %q\n", cfg.PackageName)
	fmt.Fprintf(&b, "versionName = %q\n", cfg.VersionName)
	fmt.Fprintf(&b, "versionCode = %d\n", cfg.VersionCode)
	if cfg.ABIs != "" {
		fmt.Fprintf(&b, "abis = %q\n", cfg.ABIs)
	}
	if cfg.BundleID != "" {
		fmt.Fprintf(&b, "bundleId = %q\n", cfg.BundleID)
	}
	if cfg.TeamID != "" {
		fmt.Fprintf(&b, "teamId = %q\n", cfg.TeamID)
	}
	if cfg.MinOSVersion != "" {
		fmt.Fprintf(&b, "minOsVersion = %q\n", cfg.MinOSVersion)
	}
	fmt.Fprintf(&b, "webui = %t\n", cfg.WebUI)
	fmt.Fprintf(&b, "onlyUsedSo = %t\n", cfg.OnlyUsedSO)
	fmt.Fprintf(&b, "garble = %t\n", cfg.Garble)
	if cfg.UpdateServerURL != "" {
		fmt.Fprintf(&b, "updateServerUrl = %q\n", cfg.UpdateServerURL)
	}
	return os.WriteFile(p, []byte(b.String()), 0644)
}

func cmdConfigure(args []string) error {
	fs := flag.NewFlagSet("configure", flag.ContinueOnError)
	target := fs.String("t", "android", "target platform: android or ios")
	proj := fs.String("p", ".", "project directory")
	setJSON := fs.String("set", "", "JSON object with fields to update")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir, err := filepath.Abs(*proj)
	if err != nil {
		return err
	}
	cfg, err := loadProjectConfig(dir, *target)
	if err != nil {
		return err
	}
	if *setJSON != "" {
		if err := json.Unmarshal([]byte(*setJSON), &cfg); err != nil {
			return fmt.Errorf("invalid -set JSON: %w", err)
		}
		if *target != "" {
			cfg.Platform = *target
		}
		if err := saveProjectConfig(dir, cfg); err != nil {
			return err
		}
	}
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return nil
}

// DisplayEntry describes a physical or virtual Android display.
type DisplayEntry struct {
	DisplayID int    `json:"displayId"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	DPI       int    `json:"dpi"`
	Rotation  int    `json:"rotation"`
	SFID      string `json:"sfId,omitempty"`
	Name      string `json:"name,omitempty"`
}

var (
	reDisplayInfo = regexp.MustCompile(`DisplayInfo\{"([^"]*)",\s*displayId\s+(\d+).*?real\s+(\d+)\s+x\s+(\d+).*?rotation\s+(\d+).*?density\s+(\d+)`)
	reUniqueID    = regexp.MustCompile(`uniqueId\s+"([^"]+)"`)
	reIOSUDID     = regexp.MustCompile(`^(?:[0-9A-Fa-f]{8}-[0-9A-Fa-f]{16}|[0-9A-Fa-f]{40})$`)
)

func isIOSDeviceSerial(serial string) bool {
	s := strings.TrimSpace(serial)
	if s == "" {
		return false
	}
	if reIOSUDID.MatchString(s) {
		return true
	}
	if raw, err := os.ReadFile(".agov-ios-session.json"); err == nil {
		var sess nativeIOSSession
		if json.Unmarshal(raw, &sess) == nil && sess.UDID != "" && sess.UDID == s {
			return true
		}
	}
	if devs, err := mobileDevices(); err == nil {
		for _, d := range devs {
			if d.Serial == s {
				return d.Platform == "ios"
			}
		}
	}
	return false
}

func parseDumpsysDisplays(dump string) []DisplayEntry {
	seen := map[int]bool{}
	var out []DisplayEntry
	for _, line := range strings.Split(dump, "\n") {
		m := reDisplayInfo.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id, _ := strconv.Atoi(m[2])
		if seen[id] {
			continue
		}
		seen[id] = true
		w, _ := strconv.Atoi(m[3])
		h, _ := strconv.Atoi(m[4])
		rot, _ := strconv.Atoi(m[5])
		dpi, _ := strconv.Atoi(m[6])
		sfid := ""
		if um := reUniqueID.FindStringSubmatch(line); um != nil {
			sfid = strings.TrimPrefix(um[1], "local:")
		}
		out = append(out, DisplayEntry{
			DisplayID: id,
			Width:     w,
			Height:    h,
			DPI:       dpi,
			Rotation:  rot,
			SFID:      sfid,
			Name:      m[1],
		})
	}
	return out
}

func adbCommand(adb, serial string, args ...string) *exec.Cmd {
	full := make([]string, 0, len(args)+2)
	if serial != "" {
		full = append(full, "-s", serial)
	}
	full = append(full, args...)
	return exec.Command(adb, full...)
}

func cmdDisplays(e env, args []string) error {
	fs := flag.NewFlagSet("displays", flag.ContinueOnError)
	serial := fs.String("s", "", "device serial or iOS UDID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if isIOSDeviceSerial(*serial) {
		base, token, stop, err := mobileForward(mobileRequest{Action: "displays", Platform: "ios", Serial: *serial})
		if err != nil {
			return err
		}
		defer stop()
		body, _, err := mobileFetch(context.Background(), base, token, "GET", "/displays", nil)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(body)
		return err
	}
	raw, err := adbCommand(e.adb, *serial, "shell", "dumpsys", "display").CombinedOutput()
	if err != nil {
		return fmt.Errorf("dumpsys display failed: %w (%s)", err, strings.TrimSpace(string(raw)))
	}
	entries := parseDumpsysDisplays(string(raw))
	data, _ := json.MarshalIndent(entries, "", "  ")
	fmt.Println(string(data))
	return nil
}

func cmdScreenshot(e env, args []string) error {
	fs := flag.NewFlagSet("screenshot", flag.ContinueOnError)
	serial := fs.String("s", "", "device serial or iOS UDID")
	displayID := fs.Int("d", 0, "display id")
	outPath := fs.String("o", "", "output PNG path (default stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var png []byte
	var err error
	if isIOSDeviceSerial(*serial) {
		base, token, stop, fwdErr := mobileForward(mobileRequest{Action: "screenshot", Platform: "ios", Serial: *serial, DisplayID: *displayID})
		if fwdErr != nil {
			return fwdErr
		}
		defer stop()
		png, _, err = mobileFetch(context.Background(), base, token, "GET", fmt.Sprintf("/screenshot?displayId=%d", *displayID), nil)
		if err != nil {
			return fmt.Errorf("ios screenshot failed: %w", err)
		}
	} else {
		adbArgs := []string{"exec-out", "screencap", "-p"}
		if *displayID > 0 {
			dump, derr := adbCommand(e.adb, *serial, "shell", "dumpsys", "display").Output()
			if derr == nil {
				displays := parseDumpsysDisplays(string(dump))
				var matched *DisplayEntry
				for i := range displays {
					if displays[i].DisplayID == *displayID {
						matched = &displays[i]
						break
					}
				}
				if matched == nil {
					return fmt.Errorf("display %d not found on device (refusing to fall back to main display)", *displayID)
				}
				targetID := strconv.Itoa(*displayID)
				if matched.SFID != "" && !strings.HasPrefix(matched.SFID, "virtual:") {
					targetID = matched.SFID
				}
				adbArgs = []string{"exec-out", "screencap", "-d", targetID, "-p"}
			} else {
				adbArgs = []string{"exec-out", "screencap", "-d", strconv.Itoa(*displayID), "-p"}
			}
		}
		png, err = adbCommand(e.adb, *serial, adbArgs...).Output()
		if err != nil {
			return fmt.Errorf("screencap failed: %w", err)
		}
	}
	if *outPath == "" {
		_, err = os.Stdout.Write(png)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*outPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(*outPath, png, 0644)
}

type inspectPayload struct {
	Platform  string `json:"platform"`
	DisplayID int    `json:"displayId"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Rotation  int    `json:"rotation"`
	Truncated bool   `json:"truncated"`
	Nodes     any    `json:"nodes"`
}

func cmdInspect(e env, args []string) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	serial := fs.String("s", "", "device serial or iOS UDID")
	displayID := fs.Int("d", 0, "display id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if isIOSDeviceSerial(*serial) {
		base, token, stop, err := mobileForward(mobileRequest{Action: "inspect", Platform: "ios", Serial: *serial, DisplayID: *displayID})
		if err != nil {
			return err
		}
		defer stop()
		body, _, err := mobileFetch(context.Background(), base, token, "GET", fmt.Sprintf("/inspect?displayId=%d", *displayID), nil)
		if err != nil {
			return fmt.Errorf("ios inspect failed: %w", err)
		}
		_, err = os.Stdout.Write(body)
		return err
	}
	if base, token, stop, err := mobileForward(mobileRequest{Action: "inspect", Platform: "android", Serial: *serial, DisplayID: *displayID}); err == nil {
		defer stop()
		if body, _, ferr := mobileFetch(context.Background(), base, token, "GET", fmt.Sprintf("/inspect?displayId=%d", *displayID), nil); ferr == nil && len(body) > 0 {
			_, err = os.Stdout.Write(body)
			return err
		}
	}
	remote := fmt.Sprintf("/data/local/tmp/agov-inspect-%d.xml", *displayID)
	out, err := adbCommand(e.adb, *serial, "shell", "uiautomator", "dump", remote).CombinedOutput()
	if err != nil {
		return fmt.Errorf("uiautomator dump failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	xmlBytes, err := adbCommand(e.adb, *serial, "exec-out", "cat", remote).Output()
	_ = adbCommand(e.adb, *serial, "shell", "rm", "-f", remote).Run()
	if err != nil {
		return fmt.Errorf("read inspect dump failed: %w", err)
	}
	root, err := parseUIDump(xmlBytes)
	if err != nil {
		return fmt.Errorf("parse inspect xml failed: %w", err)
	}
	payload := inspectPayload{
		Platform:  "android",
		DisplayID: *displayID,
		Nodes:     []any{root},
	}
	if dump, derr := adbCommand(e.adb, *serial, "shell", "dumpsys", "display").Output(); derr == nil {
		for _, d := range parseDumpsysDisplays(string(dump)) {
			if d.DisplayID == *displayID {
				payload.Width = d.Width
				payload.Height = d.Height
				payload.Rotation = d.Rotation
				break
			}
		}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(data, '\n'))
	return err
}

func packProjectSourceZip(projDir, outZip string) error {
	f, err := os.Create(outZip)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	skipDirs := map[string]bool{
		".git": true, "build": true, "out": true, "sdk": true, "node_modules": true, ".openidea": true,
	}
	err = filepath.WalkDir(projDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(projDir, p)
		if err != nil || rel == "." {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.go") || strings.HasSuffix(d.Name(), ".exe") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(w, src)
		return err
	})
	if err != nil {
		_ = zw.Close()
		return err
	}
	return zw.Close()
}

func findGoevalBinary(e env, abi string) (string, error) {
	if abi == "" {
		abi = "arm64-v8a"
	}
	candidates := []string{
		filepath.Join(e.repo, "resources", "libs", abi, "libgoeval.so"),
		filepath.Join(e.sdkReal, "resources", "libs", abi, "libgoeval.so"),
		filepath.Join(e.home, "resources", "libs", abi, "libgoeval.so"),
	}
	for _, c := range candidates {
		if fileExists(c) {
			return c, nil
		}
	}
	return "", fmt.Errorf("libgoeval.so for %s not found in resources/libs", abi)
}

func runAdbChecked(adb string, args ...string) error {
	out, err := backgroundCommand(adb, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func prepareAndroidGoeval(e env, o buildOpts) (devDir, remoteZip string, cleanup func(), err error) {
	if err = ensureDevice(e, o.serial); err != nil {
		return "", "", func() {}, err
	}
	resolveSerial(e, &o)
	resolveAbi(e, &o)
	goevalBin, err := findGoevalBinary(e, o.abi)
	if err != nil {
		return "", "", func() {}, err
	}
	name := filepath.Base(o.proj)
	devDir = "/data/local/tmp/agov-eval-" + name
	tmpZip := filepath.Join(os.TempDir(), fmt.Sprintf("agov-src-%d.zip", time.Now().UnixNano()))
	if err = packProjectSourceZip(o.proj, tmpZip); err != nil {
		return "", "", func() {}, fmt.Errorf("pack source zip: %w", err)
	}
	defer os.Remove(tmpZip)

	remoteZip = devDir + "/src.zip"
	remoteBin := devDir + "/libgoeval.so"
	if err = runAdbChecked(e.adb, o.adbArgs("shell", "mkdir -p "+shellQuote(devDir+"/libs")+" "+shellQuote(devDir+"/resources"))...); err != nil {
		return "", "", func() {}, err
	}
	if err = runAdbChecked(e.adb, o.adbArgs("push", goevalBin, remoteBin)...); err != nil {
		return "", "", func() {}, fmt.Errorf("push libgoeval.so: %w", err)
	}
	_ = runAdbChecked(e.adb, o.adbArgs("shell", "chmod 755 "+shellQuote(remoteBin))...)
	if err = runAdbChecked(e.adb, o.adbArgs("push", tmpZip, remoteZip)...); err != nil {
		return "", "", func() {}, fmt.Errorf("push source zip: %w", err)
	}
	cleanup = func() {
		_ = runAdbChecked(e.adb, o.adbArgs("shell", "rm -f "+shellQuote(remoteZip))...)
	}
	return devDir, remoteZip, cleanup, nil
}

func cmdRunFast(e env, o buildOpts) error {
	devDir, remoteZip, cleanup, err := prepareAndroidGoeval(e, o)
	if err != nil {
		return err
	}
	defer cleanup()
	progress = os.Stdout
	line := "cd " + shellQuote(devDir) +
		" && LD_LIBRARY_PATH=" + shellQuote(devDir+"/libs") +
		" AGOV_RES=" + shellQuote(devDir+"/resources") +
		" exec ./libgoeval.so -run " + shellQuote(remoteZip)
	return runDeviceProcess(backgroundCommand(e.adb, o.adbArgs("shell", "-T", line)...))
}

func cmdDebugAdapter(e env, args []string) error {
	fs := flag.NewFlagSet("debug-adapter", flag.ContinueOnError)
	serial := fs.String("s", "", "device serial or iOS UDID")
	proj := fs.String("p", ".", "project directory")
	attach := fs.Bool("attach", false, "attach to existing device DAP TCP port instead of launching libgoeval")
	port := fs.Int("port", 23456, "local forwarded DAP TCP port (when -attach is set)")
	remotePort := fs.Int("remote-port", 23456, "device libgoeval DAP TCP port (when -attach is set)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if isIOSDeviceSerial(*serial) {
		return cmdIOSDAP("", "")
	}
	if !*attach {
		projAbs, _ := filepath.Abs(*proj)
		o := buildOpts{serial: *serial, proj: projAbs}
		devDir, remoteZip, cleanup, err := prepareAndroidGoeval(e, o)
		if err != nil {
			return err
		}
		defer cleanup()
		line := "cd " + shellQuote(devDir) +
			" && LD_LIBRARY_PATH=" + shellQuote(devDir+"/libs") +
			" AGOV_RES=" + shellQuote(devDir+"/resources") +
			" exec ./libgoeval.so -dap " + shellQuote(remoteZip)
		cmd := backgroundCommand(e.adb, o.adbArgs("shell", "-T", line)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	if out, err := adbCommand(e.adb, *serial, "forward", fmt.Sprintf("tcp:%d", *port), fmt.Sprintf("tcp:%d", *remotePort)).CombinedOutput(); err != nil {
		return fmt.Errorf("adb forward failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	defer func() {
		_ = adbCommand(e.adb, *serial, "forward", "--remove", fmt.Sprintf("tcp:%d", *port)).Run()
	}()

	var conn net.Conn
	var dialErr error
	for i := 0; i < 30; i++ {
		conn, dialErr = net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", *port), time.Second)
		if dialErr == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if dialErr != nil {
		return fmt.Errorf("connect to device DAP server on :%d failed: %w", *port, dialErr)
	}
	defer conn.Close()

	done := make(chan error, 2)
	go func() {
		_, err := io.Copy(conn, bufio.NewReader(os.Stdin))
		done <- err
	}()
	go func() {
		_, err := io.Copy(os.Stdout, conn)
		done <- err
	}()
	return <-done
}

// ToolchainsManifest records exact versions/paths bundled into a portable agov kit.
type ToolchainsManifest struct {
	SchemaVersion int               `json:"schemaVersion"`
	SDKVersion    string            `json:"sdkVersion"`
	GeneratedAt   string            `json:"generatedAt"`
	Tools         map[string]string `json:"tools"`
}

func writeToolchainsManifest(dir string, tools map[string]string) error {
	m := ToolchainsManifest{
		SchemaVersion: 1,
		SDKVersion:    version,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Tools:         tools,
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "toolchains.json"), append(data, '\n'), 0644)
}

func androidTargetSpec(abi string) (goarch, clangTarget string, err error) {
	switch strings.ToLower(strings.TrimSpace(abi)) {
	case "", "arm64", "arm64-v8a":
		return "arm64", "aarch64-linux-android25", nil
	case "amd64", "x86_64":
		return "amd64", "x86_64-linux-android25", nil
	case "386", "x86":
		return "386", "i686-linux-android25", nil
	default:
		return "", "", fmt.Errorf("unsupported Android ABI: %q (supported: arm64-v8a, x86_64, x86)", abi)
	}
}
