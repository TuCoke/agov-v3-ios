package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type nativeIOSSession struct{ Token, UDID, Bundle, DeviceTool string }

func selectIOSDevice(tool, requested string) (string, error) {
	if requested != "" {
		return requested, nil
	}
	output, err := backgroundCommand(tool, "list").Output()
	if err != nil {
		return "", fmt.Errorf("list iPhones: %w", err)
	}
	var list struct{ DeviceList []string }
	if err = json.Unmarshal(output, &list); err != nil {
		return "", fmt.Errorf("invalid USB device list: %w", err)
	}
	if len(list.DeviceList) != 1 {
		return "", fmt.Errorf("found %d iPhones; select one with AGOV_IOS_UDID", len(list.DeviceList))
	}
	return list.DeviceList[0], nil
}

func deviceTool() (string, error) {
	exe, _ := os.Executable()
	if path := os.Getenv("AGOV_IOS_DEVICE_TOOL"); path != "" {
		if !fileExists(path) {
			return "", fmt.Errorf("configured native iOS USB tool does not exist: %s", path)
		}
		return path, nil
	}
	for _, path := range []string{filepath.Join(filepath.Dir(exe), "ios"+exeSuffix())} {
		if path != "" && fileExists(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("missing native USB tool: configure AGOV_IOS_DEVICE_TOOL (go-ios)")
}

func nativeIOSRequest(base string, s nativeIOSSession, method, path string, body []byte) ([]byte, error) {
	req, e := http.NewRequest(method, base+path, bytes.NewReader(body))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+s.Token)
	timeout := 120 * time.Second
	if path == "/v1/status" {
		timeout = 2 * time.Second
	}
	client := &http.Client{Timeout: timeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	response, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer response.Body.Close()
	value, e := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if e != nil {
		return nil, e
	}
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("iOS service %d: %s", response.StatusCode, strings.TrimSpace(string(value)))
	}
	return value, nil
}

func forwardIOS(s nativeIOSSession) (string, func(), error) {
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return "", nil, e
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	args := []string{"forward", strconv.Itoa(port), "8820"}
	if s.UDID != "" {
		args = append(args, "--udid="+s.UDID)
	}
	cmd := backgroundCommand(s.DeviceTool, args...)
	if e = cmd.Start(); e != nil {
		return "", nil, e
	}
	stop := func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(150 * time.Millisecond) {
		if _, e = nativeIOSRequest(base, s, "GET", "/v1/status", nil); e == nil {
			return base, stop, nil
		}
	}
	stop()
	return "", nil, fmt.Errorf("own iOS development service is not ready: %w", e)
}

func nativeIOSArchive() ([]byte, error) {
	var payload bytes.Buffer
	z := zip.NewWriter(&payload)
	add := func(path, name string) error {
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		w, e := z.Create(name)
		if e != nil {
			return e
		}
		_, e = io.Copy(w, f)
		return e
	}
	if e := add(filepath.Join("build", "ios", "script"), "Program.app/AGScript"); e != nil {
		return nil, e
	}
	if e := add(filepath.Join("build", "ios", "Payload", "AGScript.app", "Info.plist"), "Program.app/Info.plist"); e != nil {
		return nil, e
	}
	nativeBundle := filepath.Join("build", "ios", "Payload", "AGScript.app")
	if e := filepath.WalkDir(nativeBundle, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(nativeBundle, path)
		if e != nil {
			return e
		}
		if rel == "resources" && d.IsDir() {
			return filepath.SkipDir
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("native bundle symlink is unsupported: %s", path)
		}
		if d.IsDir() || rel == "AGScript" || rel == "Info.plist" {
			return nil
		}
		return add(path, "Program.app/"+filepath.ToSlash(rel))
	}); e != nil {
		return nil, e
	}
	if dirExists("resources") {
		e := filepath.WalkDir("resources", func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("resource symlink is unsupported: %s", path)
			}
			if d.IsDir() {
				return nil
			}
			return add(path, "Program.app/"+filepath.ToSlash(path))
		})
		if e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return payload.Bytes(), nil
}

func cmdNativeIOS(mode, root, chain string, args []string) error {
	path := ".agov-ios-session.json"
	s := nativeIOSSession{}
	if mode == "connect" {
		tool, e := deviceTool()
		if e != nil {
			return e
		}
		requested := os.Getenv("AGOV_IOS_UDID")
		if len(args) == 2 && args[1] != "usb" {
			requested = args[1]
		}
		if strings.Contains(requested, ":") {
			return fmt.Errorf("use USB or an iPhone UDID; wireless IDE transport is not configured")
		}
		id, e := selectIOSDevice(tool, requested)
		if e != nil {
			return e
		}
		key := make([]byte, 32)
		if _, e = rand.Read(key); e != nil {
			return e
		}
		s = nativeIOSSession{Token: hex.EncodeToString(key), UDID: id, Bundle: iosValue(os.Getenv("AGOV_IOS_BUNDLE"), "dev.gomaton.script"), DeviceTool: tool}
		a := []string{"launch", s.Bundle, "--kill-existing", "--env=AGOV_DEV_TOKEN=" + s.Token}
		if s.UDID != "" {
			a = append(a, "--udid="+s.UDID)
		}
		command := backgroundCommand(tool, a...)
		if output, e := command.CombinedOutput(); e != nil {
			return fmt.Errorf("launch own IPA: %w: %s", e, output)
		}
		_, close, e := forwardIOS(s)
		if e != nil {
			return e
		}
		close()
		data, _ := json.Marshal(s)
		if e = os.WriteFile(path, data, 0600); e != nil {
			return e
		}
		fmt.Println("已连接自有 iOS 宿主（USB）")
		return nil
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return fmt.Errorf("run agov ios connect first: %w", e)
	}
	if e = json.Unmarshal(data, &s); e != nil {
		return e
	}
	base, close, e := forwardIOS(s)
	if e != nil {
		return e
	}
	defer close()
	switch mode {
	case "deploy", "prepare", "run":
		if mode == "run" {
			fmt.Println("正在编译 iOS…")
			if e = buildNativeIOS(root, chain); e != nil {
				return e
			}
		}
		archive, e := nativeIOSArchive()
		if e != nil {
			return e
		}
		if _, e = nativeIOSRequest(base, s, "PUT", "/v1/program", archive); e != nil {
			return e
		}
		if mode != "run" {
			fmt.Println("程序和资源已同步")
			return nil
		}
		fallthrough
	case "start":
		if _, e = nativeIOSRequest(base, s, "POST", "/v1/start", nil); e != nil {
			return e
		}
		fmt.Println("程序已启动")
		length := 0
		for {
			log, e := nativeIOSRequest(base, s, "GET", "/v1/log", nil)
			if e != nil {
				return e
			}
			if len(log) < length {
				length = 0
			}
			if len(log) > length {
				os.Stdout.Write(log[length:])
				length = len(log)
			}
			state, e := nativeIOSRequest(base, s, "GET", "/v1/status", nil)
			if e != nil {
				return e
			}
			var status struct {
				Running  bool
				ExitCode int
			}
			if e = json.Unmarshal(state, &status); e != nil {
				return e
			}
			if !status.Running {
				if status.ExitCode != 0 {
					return fmt.Errorf("iOS script exited with code %d", status.ExitCode)
				}
				return nil
			}
			time.Sleep(300 * time.Millisecond)
		}
	case "stop":
		_, e = nativeIOSRequest(base, s, "POST", "/v1/stop", nil)
		return e
	case "status":
		data, e := nativeIOSRequest(base, s, "GET", "/v1/status", nil)
		if e == nil {
			fmt.Print(string(data))
		}
		return e
	case "logs":
		data, e := nativeIOSRequest(base, s, "GET", "/v1/log", nil)
		if e == nil {
			fmt.Print(string(data))
		}
		return e
	}
	return fmt.Errorf("unsupported own iOS operation %q", mode)
}
