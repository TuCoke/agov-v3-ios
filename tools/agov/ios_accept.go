package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const iosAcceptanceCases = "core,app,device,files,https,storages,system,utils,resource,dotocr,opencv,ppocr-v2,ppocr-v5,yolo,apkctl,console,hud,imgui,media,webui,vdisplay,images,uiacc,motion,ime,main-images,h264,h264-vdisplay,live-h264,live-vdisplay,frontboard-preview,cross-app,preview-touch,plugin,rhino"

type iosAcceptanceResult struct {
	Case    string            `json:"case"`
	Status  string            `json:"status"`
	Error   string            `json:"error,omitempty"`
	Device  map[string]string `json:"device,omitempty"`
	Video   *iosVideoResult   `json:"video,omitempty"`
	Warning string            `json:"warning,omitempty"`
}
type iosVideoResult struct {
	Packets, Bytes, DecodedFrames                      int
	DecoderError, Control, FixtureBefore, FixtureAfter string
}

func acceptanceRequest(base, token, method, path string, body []byte) ([]byte, error) {
	r, err := http.NewRequest(method, base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+token)
	c := http.Client{Timeout: 45 * time.Second}
	reply, err := c.Do(r)
	if err != nil {
		return nil, err
	}
	defer reply.Body.Close()
	b, err := io.ReadAll(io.LimitReader(reply.Body, 140<<20))
	if err != nil {
		return nil, err
	}
	if reply.StatusCode >= 300 {
		return nil, fmt.Errorf("acceptance HTTP %d: %s", reply.StatusCode, b)
	}
	return b, nil
}

func forwardAcceptancePort(s nativeIOSSession, remote int) (string, func(), error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	cmd := backgroundCommand(s.DeviceTool, "forward", fmt.Sprint(port), fmt.Sprint(remote), "--udid="+s.UDID)
	if err = cmd.Start(); err != nil {
		return "", nil, err
	}
	return fmt.Sprintf("127.0.0.1:%d", port), func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }, nil
}

func extractAcceptanceArtifacts(data []byte, dir string) error {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	var total uint64
	for _, f := range z.File {
		clean := filepath.Clean(filepath.FromSlash(f.Name))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) || strings.Contains(clean, ":") || strings.Contains(f.Name, "\\") || f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("unsafe artifact path %s", f.Name)
		}
		total += f.UncompressedSize64
		if total > 128<<20 {
			return fmt.Errorf("artifact size limit")
		}
		if f.FileInfo().IsDir() {
			continue
		}
		path := filepath.Join(dir, clean)
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		in, e := f.Open()
		if e != nil {
			return e
		}
		out, e := os.Create(path)
		if e != nil {
			in.Close()
			return e
		}
		_, e = io.Copy(out, io.LimitReader(in, int64(f.UncompressedSize64)+1))
		in.Close()
		closeErr := out.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func cmdIOSAccept(root, chain string, args []string) error {
	f := flag.NewFlagSet("ios accept", flag.ContinueOnError)
	cases := f.String("cases", iosAcceptanceCases, "comma separated suites")
	reuse := f.Bool("reuse-build", false, "reuse the existing diagnostic binary for controller-only retests")
	noWake := f.Bool("no-wake", false, "avoid repeated Instruments activation while testing offscreen SDK fixtures")
	wakeScreen := f.Bool("wake-screen", false, "wake the authorized test device and hold display idle assertion during each suite")
	foreground := f.String("foreground", "", "explicitly launch this installed main-screen test app before each suite")
	unlockSwipe := f.Bool("unlock-no-passcode", false, "send one main-screen bottom-up gesture during live-h264 on an authorized no-passcode phone")
	appendResults := f.Bool("append-results", false, "retain other suites and replace retested results")
	out := f.String("out", "", "evidence directory")
	target := f.String("target", "com.tencent.xin", "authorized external app")
	process := f.String("process", "WeChat", "external process name")
	marker := f.String("marker", "登录", "known visible page marker")
	if err := f.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		*out = filepath.Join(root, "out", "ios", "device-acceptance-"+time.Now().Format("20060102-150405"))
	}
	evidence, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(evidence, 0755); err != nil {
		return err
	}
	sessionRaw, err := os.ReadFile(".agov-ios-session.json")
	if err != nil {
		return fmt.Errorf("connect the iPhone in this project first: %w", err)
	}
	var session nativeIOSSession
	if err = json.Unmarshal(sessionRaw, &session); err != nil {
		return err
	}
	if !fileExists(session.DeviceTool) {
		return fmt.Errorf("session USB tool no longer exists")
	}
	central, stopCentral, err := forwardIOS(session)
	if err != nil {
		return err
	}
	defer stopCentral()
	project := filepath.Join(evidence, "project")
	if err = os.MkdirAll(filepath.Join(project, "resources"), 0755); err != nil {
		return err
	}
	for _, name := range []string{"sdkprobe_ios.go", "deviceprobe_ios.go", "evidence.go", "ocr-fixture.png"} {
		if err = copyBuildFile(filepath.Join(root, "ios/examples/ios-app", name), filepath.Join(project, name)); err != nil {
			return err
		}
	}
	if err = copyBuildFile(filepath.Join(root, "ios/ci/device/main.go"), filepath.Join(project, "main.go")); err != nil {
		return err
	}
	if err = copyBuildFile(filepath.Join(root, "ios/ci/device/diagnostics_ios.m"), filepath.Join(project, "diagnostics_ios.m")); err != nil {
		return err
	}
	module := "module gomaton.dev/sdk/examples/deviceacceptance\n\ngo 1.25.0\n\nrequire gomaton.dev/sdk v0.0.0\nreplace gomaton.dev/sdk => " + fmt.Sprintf("%q", filepath.ToSlash(filepath.Join(root, "ios/sdk"))) + "\n"
	if err = os.WriteFile(filepath.Join(project, "go.mod"), []byte(module), 0644); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(project, "resources/acceptance.json"), []byte(`{"Case":"core","Token":"00000000000000000000000000000000"}`), 0600); err != nil {
		return err
	}
	old, had := os.LookupEnv("AGOV_IOS_ACCEPTANCE")
	os.Setenv("AGOV_IOS_ACCEPTANCE", "1")
	defer func() {
		if had {
			os.Setenv("AGOV_IOS_ACCEPTANCE", old)
		} else {
			os.Unsetenv("AGOV_IOS_ACCEPTANCE")
		}
	}()
	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	if err = os.Chdir(project); err != nil {
		return err
	}
	fmt.Println("正在编译完整 iOS SDK 验收程序（只编译一次）…")
	if !*reuse {
		err = buildNativeIOS(root, chain)
	} else if !fileExists(filepath.Join(project, "build/ios/script")) {
		err = fmt.Errorf("no diagnostic binary to reuse")
	}
	if err != nil {
		return err
	}
	viewer, closeViewer, err := newIOSAcceptanceViewer(evidence)
	if err != nil {
		return err
	}
	defer closeViewer()
	fmt.Println("Windows 投屏与验收页面:", viewer.url)
	openBrowser(viewer.url)
	var results []iosAcceptanceResult
	if *appendResults {
		if data, e := os.ReadFile(filepath.Join(evidence, "results.json")); e == nil {
			if e = json.Unmarshal(data, &results); e != nil {
				return e
			}
		}
	}
	for _, name := range strings.Split(*cases, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if name != "native-diagnostics" && name != "wake" && !strings.Contains(","+iosAcceptanceCases+",", ","+name+",") {
			return fmt.Errorf("unknown suite %s", name)
		}
		fmt.Println("[验收]", name)
		viewer.setCase(name)
		caseDir := filepath.Join(evidence, name)
		if err = os.MkdirAll(caseDir, 0755); err != nil {
			return err
		}
		key := make([]byte, 16)
		if _, err = rand.Read(key); err != nil {
			return err
		}
		token := hex.EncodeToString(key)
		config, _ := json.Marshal(map[string]any{"Case": name, "Token": token, "Target": *target, "Process": *process, "Marker": *marker, "WakeScreen": *wakeScreen, "Foreground": *foreground})
		os.WriteFile(filepath.Join(project, "resources/acceptance.json"), config, 0600)
		row := iosAcceptanceResult{Case: name, Status: "ERROR"}
		func() {
			archive, e := nativeIOSArchive()
			if e != nil {
				row.Error = e.Error()
				return
			}
			if _, e = nativeIOSRequest(central, session, "PUT", "/v1/program", archive); e != nil {
				row.Error = e.Error()
				return
			}
			// Launching this already installed app wakes the password-free test device.
			if !*noWake {
				if _, e = acceptanceDeviceCommand(session.DeviceTool, "launch", session.Bundle, "--udid="+session.UDID); e != nil {
					row.Warning = "activation unavailable: " + e.Error()
				}
			}
			if _, e = nativeIOSRequest(central, session, "POST", "/v1/start", nil); e != nil {
				row.Error = e.Error()
				return
			}
			defer nativeIOSRequest(central, session, "POST", "/v1/stop", nil)
			address, stop, e := forwardAcceptancePort(session, 48659)
			if e != nil {
				row.Error = e.Error()
				return
			}
			defer stop()
			base := "http://" + address
			ready := false
			for end := time.Now().Add(12 * time.Second); time.Now().Before(end); time.Sleep(150 * time.Millisecond) {
				if _, e = acceptanceRequest(base, token, "GET", "/status", nil); e == nil {
					ready = true
					break
				}
			}
			if !ready {
				row.Error = "acceptance worker did not become ready: " + fmt.Sprint(e)
				return
			}
			var videoAddress string
			var stopVideo func()
			if strings.HasPrefix(name, "live-") {
				videoAddress, stopVideo, e = forwardAcceptancePort(session, 48657)
				if e != nil {
					row.Error = e.Error()
					return
				}
				defer stopVideo()
			}
			if _, e = acceptanceRequest(base, token, "POST", "/run", nil); e != nil {
				row.Error = e.Error()
				return
			}
			var videoDone chan iosVideoResult
			if videoAddress != "" {
				listenerReady := false
				for end := time.Now().Add(12 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
					b, e := acceptanceRequest(base, token, "GET", "/status", nil)
					var status struct {
						VideoReady bool
						Phase      string
					}
					if e == nil && json.Unmarshal(b, &status) == nil {
						if status.VideoReady {
							listenerReady = true
							break
						}
						if status.Phase == "done" {
							break
						}
					}
				}
				if !listenerReady {
					row.Error = "device video listener did not become ready"
					return
				}
				videoDone = make(chan iosVideoResult, 1)
				go func() {
					videoDone <- receiveIOSAcceptanceVideo(videoAddress, token, caseDir, viewer, base, *unlockSwipe)
				}()
			}
			keepAwake := time.Now()
			finished := false
			for end := time.Now().Add(95 * time.Second); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
				if !*noWake && time.Since(keepAwake) > 12*time.Second {
					_, _ = acceptanceDeviceCommand(session.DeviceTool, "launch", session.Bundle, "--udid="+session.UDID)
					keepAwake = time.Now()
				}
				data, e := acceptanceRequest(base, token, "GET", "/status", nil)
				if e != nil {
					row.Error = e.Error()
					break
				}
				var state struct {
					Phase  string
					Result map[string]string
				}
				if e = json.Unmarshal(data, &state); e != nil {
					row.Error = e.Error()
					break
				}
				if state.Phase == "done" {
					row.Device = state.Result
					row.Status = state.Result["status"]
					row.Error = state.Result["error"]
					finished = true
					break
				}
			}
			if !finished && row.Error == "" {
				row.Error = "suite exceeded 95 second deadline"
			}
			if finished {
				if data, e := acceptanceRequest(base, token, "GET", "/artifacts", nil); e == nil {
					if e = extractAcceptanceArtifacts(data, caseDir); e != nil {
						row.Error += "; artifacts: " + e.Error()
					}
				}
			}
			if videoDone != nil {
				select {
				case v := <-videoDone:
					row.Video = &v
				case <-time.After(3 * time.Second):
					row.Video = &iosVideoResult{DecoderError: "video receiver not finished"}
				}
				if row.Status == "PASS" && (row.Video.Packets < 2 || row.Video.DecodedFrames < 2 || row.Video.DecoderError != "") {
					row.Status = "FAIL"
					row.Error = "SDK stream did not produce verified visible decoded frames: " + row.Video.DecoderError
				}
			}
			if !*noWake {
				_, _ = acceptanceDeviceCommand(session.DeviceTool, "launch", session.Bundle, "--udid="+session.UDID)
			}
			_, _ = acceptanceDeviceCommand(session.DeviceTool, "screenshot", "--udid="+session.UDID, "--output="+filepath.Join(caseDir, "screen.png"))
		}()
		if log, e := nativeIOSRequest(central, session, "GET", "/v1/log", nil); e == nil {
			os.WriteFile(filepath.Join(caseDir, "device.log"), log, 0600)
		}
		replaced := false
		for i := range results {
			if results[i].Case == row.Case {
				results[i] = row
				replaced = true
				break
			}
		}
		if !replaced {
			results = append(results, row)
		}
		viewer.setResults(results)
		raw, _ := json.MarshalIndent(results, "", "  ")
		os.WriteFile(filepath.Join(evidence, "results.json"), raw, 0644)
		fmt.Printf("[%s] %s %s\n", row.Status, row.Case, row.Error)
	}
	var lines = []string{"# iOS SDK 真机验收", "", "每项为独立进程，PASS 仅表示本项断言通过，不代表整个包的所有导出方法均已验证。", "", "| Case | Status | Detail |", "|---|---|---|"}
	for _, r := range results {
		lines = append(lines, fmt.Sprintf("| %s | %s | %s |", r.Case, r.Status, strings.NewReplacer("|", "/", "\n", " ", "\r", " ").Replace(r.Error)))
	}
	lines = append(lines, "", "原始 H.264、解码截图、手机系统截图及日志位于各分项目录。系统截图不是 SDK 取帧通过的证据。")
	os.WriteFile(filepath.Join(evidence, "results.md"), []byte(strings.Join(lines, "\n")+"\n"), 0644)
	fmt.Println("验收记录:", evidence)
	return reportIOSAcceptance(root, evidence)
}

func acceptanceDeviceCommand(tool string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := backgroundCommand(tool, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return nil, err
	case <-ctx.Done():
		cmd.Process.Kill()
		<-done
		return nil, fmt.Errorf("native USB %s timed out", args[0])
	}
}

func receiveIOSAcceptanceVideo(address, token, dir string, viewer *iosAcceptanceViewer, base string, unlockSwipe bool) iosVideoResult {
	result := iosVideoResult{}
	var conn net.Conn
	var err error
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		conn, err = net.DialTimeout("tcp", address, 300*time.Millisecond)
		if err == nil {
			break
		}
	}
	if conn == nil {
		result.DecoderError = fmt.Sprint(err)
		return result
	}
	defer conn.Close()
	var writeMu sync.Mutex
	control := func(data []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		conn.SetWriteDeadline(time.Now().Add(time.Second))
		_, e := conn.Write(append(data, '\n'))
		return e
	}
	conn.Write([]byte(token + "\n"))
	viewer.setControl(control)
	defer viewer.setControl(nil)
	f, err := os.Create(filepath.Join(dir, "received.h264"))
	if err != nil {
		result.DecoderError = err.Error()
		return result
	}
	defer f.Close()
	go func() {
		for n := 0; n < 25; n++ {
			time.Sleep(time.Second)
			if control([]byte(`{"Phase":"ping"}`)) != nil {
				return
			}
		}
		control([]byte(`{"Phase":"stop"}`))
	}()
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); {
		conn.SetReadDeadline(time.Now().Add(8 * time.Second))
		var size [4]byte
		if _, err = io.ReadFull(conn, size[:]); err != nil {
			if err != io.EOF {
				result.DecoderError = err.Error()
			}
			break
		}
		n := binary.BigEndian.Uint32(size[:])
		if n == 0 || n > 8<<20 {
			result.DecoderError = "invalid H264 frame size"
			break
		}
		p := make([]byte, n)
		if _, err = io.ReadFull(conn, p); err != nil {
			result.DecoderError = err.Error()
			break
		}
		result.Packets++
		result.Bytes += len(p)
		f.Write(p)
		viewer.packet(p)
		if result.Packets == 3 {
			if b, e := acceptanceRequest(base, token, "GET", "/fixture", nil); e == nil {
				result.FixtureBefore = string(b)
			}
			// Only the known 320x480 diagnostic page is automatically touched.
			if strings.Contains(viewer.caseName(), "vdisplay") {
				control([]byte(`{"Phase":"down","X":0.1875,"Y":0.073,"Width":320,"Height":480}`))
				control([]byte(`{"Phase":"up","X":0.1875,"Y":0.073,"Width":320,"Height":480}`))
				result.Control = "diagnostic button down/up submitted"
			}
		}
		if result.Packets == 15 {
			if b, e := acceptanceRequest(base, token, "GET", "/fixture", nil); e == nil {
				result.FixtureAfter = string(b)
			}
		}
		if result.Packets == 30 && unlockSwipe && viewer.caseName() == "live-h264" {
			stats := viewer.decoderStats()
			cfg, e := png.DecodeConfig(bytes.NewReader(stats.PNG))
			if e == nil && cfg.Width > 0 && cfg.Height > 0 && cfg.Width < cfg.Height {
				os.WriteFile(filepath.Join(dir, "before-control.png"), stats.PNG, 0644)
				send := func(phase string, y float64) error {
					b, _ := json.Marshal(map[string]any{"Phase": phase, "X": 0.5, "Y": y, "Width": cfg.Width, "Height": cfg.Height})
					return control(b)
				}
				e = send("down", 0.98)
				for n := 1; n <= 12 && e == nil; n++ {
					time.Sleep(25 * time.Millisecond)
					e = send("move", 0.98-float64(n)*0.06)
				}
				if up := send("up", 0.26); e == nil {
					e = up
				}
				if e == nil {
					result.Control = "authorized no-passcode bottom-up gesture submitted"
				} else {
					result.Control = "main-screen gesture transport failed: " + e.Error()
				}
			}
		}
	}
	if b, e := acceptanceRequest(base, token, "GET", "/fixture", nil); e == nil && result.FixtureAfter == "" {
		result.FixtureAfter = string(b)
	}
	stats := viewer.decoderStats()
	result.DecodedFrames = stats.Frames
	if stats.Error != "" {
		result.DecoderError = stats.Error
	}
	if len(stats.PNG) > 0 {
		os.WriteFile(filepath.Join(dir, "decoded-frame.png"), stats.PNG, 0644)
	}
	if stats.Frames > 0 && !visibleAcceptanceFrame(stats.PNG) && result.DecoderError == "" {
		result.DecoderError = "decoded image is blank; screen content was not verified"
	}
	return result
}
