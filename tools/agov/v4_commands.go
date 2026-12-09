package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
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

var reDisplayInfo = regexp.MustCompile(`DisplayInfo\{"([^"]*)",\s*displayId\s+(\d+).*?real\s+(\d+)\s+x\s+(\d+).*?rotation\s+(\d+).*?density\s+(\d+)`)

func parseDumpsysDisplays(dump string) []DisplayEntry {
	seen := map[int]bool{}
	var out []DisplayEntry
	for _, m := range reDisplayInfo.FindAllStringSubmatch(dump, -1) {
		id, _ := strconv.Atoi(m[2])
		if seen[id] {
			continue
		}
		seen[id] = true
		w, _ := strconv.Atoi(m[3])
		h, _ := strconv.Atoi(m[4])
		rot, _ := strconv.Atoi(m[5])
		dpi, _ := strconv.Atoi(m[6])
		out = append(out, DisplayEntry{
			DisplayID: id,
			Width:     w,
			Height:    h,
			DPI:       dpi,
			Rotation:  rot,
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
	serial := fs.String("s", "", "adb device serial")
	if err := fs.Parse(args); err != nil {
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
	serial := fs.String("s", "", "adb device serial")
	displayID := fs.Int("d", 0, "display id")
	outPath := fs.String("o", "", "output PNG path (default stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	adbArgs := []string{"exec-out", "screencap", "-p"}
	if *displayID > 0 {
		adbArgs = []string{"exec-out", "screencap", "-d", strconv.Itoa(*displayID), "-p"}
	}
	png, err := adbCommand(e.adb, *serial, adbArgs...).Output()
	if err != nil {
		return fmt.Errorf("screencap failed: %w", err)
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

func cmdInspect(e env, args []string) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	serial := fs.String("s", "", "adb device serial")
	displayID := fs.Int("d", 0, "display id")
	if err := fs.Parse(args); err != nil {
		return err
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
	_, err = os.Stdout.Write(xmlBytes)
	return err
}

func cmdDebugAdapter(e env, args []string) error {
	fs := flag.NewFlagSet("debug-adapter", flag.ContinueOnError)
	serial := fs.String("s", "", "adb device serial")
	port := fs.Int("port", 23456, "local forwarded DAP TCP port")
	remotePort := fs.Int("remote-port", 23456, "device libgoeval DAP TCP port")
	if err := fs.Parse(args); err != nil {
		return err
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
