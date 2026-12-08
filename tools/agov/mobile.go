package main

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type mobileRequest struct {
	Action, Platform, Serial string
	DisplayID                int `json:"displayId"`
	X, Y                     int
	Phase                    string
}
type mobileDevice struct{ Serial, Platform, Model, State string }
type inspectorConfig struct {
	Token string
	Port  int
}

func ensureInspectorConfig(project string) (inspectorConfig, error) {
	path := filepath.Join(project, "build", ".agov-inspector.json")
	var c inspectorConfig
	if b, e := os.ReadFile(path); e == nil && json.Unmarshal(b, &c) == nil && len(c.Token) == 64 && c.Port >= 1024 && c.Port <= 65535 {
		return c, nil
	}
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return c, e
	}
	c = inspectorConfig{hex.EncodeToString(b), 20000 + int(binary.BigEndian.Uint16(b[:2]))%20000}
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return c, e
	}
	b, _ = json.Marshal(c)
	return c, os.WriteFile(path, b, 0600)
}

func cmdMobile(args []string) error {
	if len(args) != 1 {
		return errors.New("mobile requires one JSON request")
	}
	var q mobileRequest
	if e := json.Unmarshal([]byte(args[0]), &q); e != nil {
		return e
	}
	if q.DisplayID < 0 {
		return errors.New("invalid displayId")
	}
	if q.Action == "devices" {
		rows, e := mobileDevices()
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	if q.Platform != "ios" && q.Platform != "android" {
		return errors.New("choose Android or iOS")
	}
	if q.Action == "connect" && q.Platform == "ios" {
		return mobileConnectIOS(q)
	}
	base, token, stop, err := mobileForward(q)
	if err != nil {
		if q.Platform == "android" && q.DisplayID == 0 && q.Action != "studio" {
			return mobileAndroidFallback(q)
		}
		return err
	}
	defer stop()
	if q.Action == "studio" {
		return serveMobileStudio(q, base, token)
	}
	method, path, body, err := mobileRoute(q)
	if err != nil {
		return err
	}
	raw, content, err := mobileFetch(context.Background(), base, token, method, path, body)
	if err != nil && q.Platform == "android" && q.DisplayID == 0 {
		return mobileAndroidFallback(q)
	}
	if err != nil {
		return fmt.Errorf("IDE device service: %w; run this project with the updated SDK first", err)
	}
	if strings.HasPrefix(content, "image/") {
		return json.NewEncoder(os.Stdout).Encode(base64.StdEncoding.EncodeToString(raw))
	}
	if !json.Valid(raw) {
		return errors.New("invalid SDK inspector response")
	}
	_, err = os.Stdout.Write(raw)
	return err
}

func mobileDevices() ([]mobileDevice, error) {
	rows := []mobileDevice{}
	e := resolveEnv()
	if raw, err := backgroundCommand(e.adb, "devices", "-l").Output(); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			f := strings.Fields(line)
			if len(f) < 2 || f[0] == "List" {
				continue
			}
			d := mobileDevice{Serial: f[0], Platform: "android", State: f[1]}
			for _, s := range f[2:] {
				if strings.HasPrefix(s, "model:") {
					d.Model = strings.TrimPrefix(s, "model:")
				}
			}
			rows = append(rows, d)
		}
	}
	if tool, err := deviceTool(); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		raw, err := backgroundCommandContext(ctx, tool, "list").Output()
		if err == nil {
			var list struct{ DeviceList []string }
			if json.Unmarshal(raw, &list) == nil {
				for _, id := range list.DeviceList {
					rows = append(rows, mobileDevice{Serial: id, Platform: "ios", Model: "iPhone", State: "device"})
				}
			}
		}
	}
	return rows, nil
}
func mobileConnectIOS(q mobileRequest) error {
	if raw, e := os.ReadFile(".agov-ios-session.json"); e == nil {
		var s nativeIOSSession
		if json.Unmarshal(raw, &s) == nil && (q.Serial == "" || q.Serial == s.UDID) {
			base, stop, e := forwardIOS(s)
			if e == nil {
				defer stop()
				if _, e = nativeIOSRequest(base, s, "GET", "/v1/status", nil); e == nil {
					saveIOSSessionCache(s)
					return json.NewEncoder(os.Stdout).Encode(map[string]bool{"connected": true})
				}
			}
		}
	}
	original := os.Stdout
	os.Stdout = os.Stderr
	e := cmdNativeIOS("connect", "", "", []string{"connect", q.Serial})
	os.Stdout = original
	if e != nil {
		return e
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]bool{"connected": true})
}
func mobileForward(q mobileRequest) (string, string, func(), error) {
	raw, err := os.ReadFile(filepath.Join("build", ".agov-inspector.json"))
	var c inspectorConfig
	configured := err == nil && json.Unmarshal(raw, &c) == nil && len(c.Token) == 64 && c.Port >= 1024 && c.Port <= 65535
	if q.Platform == "ios" {
		raw, e := os.ReadFile(".agov-ios-session.json")
		if e != nil {
			return "", "", func() {}, errors.New("connect the iPhone in this project first")
		}
		var s nativeIOSSession
		if e = json.Unmarshal(raw, &s); e != nil {
			return "", "", func() {}, e
		}
		if q.Serial != "" && q.Serial != s.UDID {
			return "", "", func() {}, errors.New("selected iPhone differs from project session")
		}
		if configured {
			host, stop, e := forwardAcceptancePort(s, c.Port)
			if e == nil {
				base, token, cleanup, ready := readyMobileForward("http://"+host, c.Token, stop)
				if ready == nil {
					return base, token, cleanup, nil
				}
			}
		}
		if q.DisplayID != 0 {
			return "", "", func() {}, errors.New("secondary display service unavailable; keep its owning script running")
		}
		host, stop, e := forwardAcceptancePort(s, 8832)
		if e != nil {
			return "", "", func() {}, e
		}
		return readyMobileForward("http://"+host, s.Token, stop)
	}
	if !configured {
		return "", "", func() {}, errors.New("run the project once to enable its private IDE service")
	}
	e := resolveEnv()
	args := []string{}
	if q.Serial != "" {
		args = append(args, "-s", q.Serial)
	}
	args = append(args, "forward", "tcp:0", fmt.Sprintf("tcp:%d", c.Port))
	raw, err = backgroundCommand(e.adb, args...).Output()
	port := strings.TrimSpace(string(raw))
	if err != nil || !validDebugPort(port) {
		return "", "", func() {}, errors.New("cannot forward Android IDE service")
	}
	stop := func() {
		a := []string{}
		if q.Serial != "" {
			a = append(a, "-s", q.Serial)
		}
		_ = backgroundCommand(e.adb, append(a, "forward", "--remove", "tcp:"+port)...).Run()
	}
	return readyMobileForward("http://127.0.0.1:"+port, c.Token, stop)
}

func readyMobileForward(base, token string, stop func()) (string, string, func(), error) {
	var err error
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_, _, err = mobileFetch(ctx, base, token, "GET", "/status", nil)
		cancel()
		if err == nil {
			return base, token, stop, nil
		}
	}
	stop()
	return "", "", func() {}, fmt.Errorf("SDK inspector is not ready: %w", err)
}
func mobileRoute(q mobileRequest) (string, string, []byte, error) {
	path := "/" + q.Action + "?displayId=" + strconv.Itoa(q.DisplayID)
	switch q.Action {
	case "status", "displays", "screenshot", "inspect", "diagnostics":
		return "GET", path, nil, nil
	case "touch":
		if q.X < 0 || q.Y < 0 {
			return "", "", nil, errors.New("invalid coordinates")
		}
		if !map[string]bool{"down": true, "move": true, "up": true, "cancel": true, "click": true}[q.Phase] {
			return "", "", nil, errors.New("invalid touch phase")
		}
		b, _ := json.Marshal(map[string]any{"Action": q.Phase, "X": q.X, "Y": q.Y})
		return "POST", path, b, nil
	}
	return "", "", nil, errors.New("unknown mobile action")
}
func mobileFetch(ctx context.Context, base, token, method, path string, body []byte) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	r, _ := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+token)
	response, e := http.DefaultClient.Do(r)
	if e != nil {
		return nil, "", e
	}
	defer response.Body.Close()
	b, e := io.ReadAll(io.LimitReader(response.Body, 64<<20))
	if response.StatusCode != 200 {
		return nil, "", fmt.Errorf("HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(b)))
	}
	return b, response.Header.Get("Content-Type"), e
}
func mobileAndroidFallback(q mobileRequest) error {
	e := resolveEnv()
	var raw []byte
	var err error
	switch q.Action {
	case "screenshot":
		raw, err = adbBytes(e.adb, q.Serial, "exec-out", "screencap", "-p")
		if err == nil {
			return json.NewEncoder(os.Stdout).Encode(base64.StdEncoding.EncodeToString(raw))
		}
	case "inspect":
		const p = "/data/local/tmp/agov-ide-ui.xml"
		_, err = adbBytes(e.adb, q.Serial, "shell", "uiautomator", "dump", p)
		if err == nil {
			raw, err = adbBytes(e.adb, q.Serial, "exec-out", "cat", p)
		}
		if err == nil {
			rows := []map[string]any{}
			decoder := xml.NewDecoder(bytes.NewReader(raw))
			depth := -1
			for {
				t, e := decoder.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					return e
				}
				switch n := t.(type) {
				case xml.StartElement:
					if n.Name.Local != "node" {
						continue
					}
					depth++
					v := map[string]string{}
					for _, a := range n.Attr {
						v[a.Name.Local] = a.Value
					}
					var x1, y1, x2, y2 int
					_, _ = fmt.Sscanf(v["bounds"], "[%d,%d][%d,%d]", &x1, &y1, &x2, &y2)
					rows = append(rows, map[string]any{"depth": depth, "text": v["text"], "desc": v["content-desc"], "id": v["resource-id"], "cls": v["class"], "pkg": v["package"], "clickable": v["clickable"] == "true", "bounds": v["bounds"], "x1": x1, "y1": y1, "x2": x2, "y2": y2})
				case xml.EndElement:
					if n.Name.Local == "node" {
						depth--
					}
				}
			}
			return json.NewEncoder(os.Stdout).Encode(rows)
		}
	case "displays":
		raw, err = adbBytes(e.adb, q.Serial, "shell", "dumpsys", "display")
		if err == nil {
			rows := []map[string]any{}
			seen := map[string]bool{}
			for _, m := range regexp.MustCompile(`mDisplayId=(\d+)`).FindAllStringSubmatch(string(raw), -1) {
				if !seen[m[1]] {
					seen[m[1]] = true
					n, _ := strconv.Atoi(m[1])
					rows = append(rows, map[string]any{"displayId": n, "topPackage": ""})
				}
			}
			return json.NewEncoder(os.Stdout).Encode(rows)
		}
	case "touch":
		if q.Phase != "click" {
			return errors.New("continuous touch needs a running SDK inspector")
		}
		_, err = adbBytes(e.adb, q.Serial, "shell", "input", "-d", "0", "tap", strconv.Itoa(q.X), strconv.Itoa(q.Y))
		if err == nil {
			return json.NewEncoder(os.Stdout).Encode(map[string]bool{"submitted": true})
		}
	default:
		err = errors.New("run the project to enable the inspector")
	}
	return err
}

//go:embed mobile_studio.html
var mobileStudioHTML []byte

func serveMobileStudio(q mobileRequest, base, token string) error {
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	secret := make([]byte, 24)
	if _, e = rand.Read(secret); e != nil {
		listener.Close()
		return e
	}
	prefix := "/" + hex.EncodeToString(secret)
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+"/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+listener.Addr().String() {
			http.Error(w, "Origin rejected", 403)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, prefix)
		if path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(mobileStudioHTML)
			return
		}
		allowed := map[string]bool{"/status": true, "/displays": true, "/screenshot": true, "/inspect": true, "/touch": true, "/h264": true}
		if !allowed[path] {
			http.NotFound(w, r)
			return
		}
		id, e := strconv.Atoi(r.URL.Query().Get("displayId"))
		if e != nil || id < 0 {
			http.Error(w, "Invalid displayId", 400)
			return
		}
		body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		request, e := http.NewRequestWithContext(r.Context(), r.Method, base+path+"?displayId="+strconv.Itoa(id), bytes.NewReader(body))
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		request.Header.Set("Authorization", "Bearer "+token)
		transport := http.Client{Timeout: 15 * time.Second}
		if path == "/h264" {
			transport.Timeout = 0
		}
		response, e := transport.Do(request)
		if e != nil {
			http.Error(w, e.Error(), 502)
			return
		}
		defer response.Body.Close()
		w.Header().Set("Content-Type", response.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(response.StatusCode)
		if path == "/h264" {
			buffer := make([]byte, 32768)
			for {
				n, e := response.Body.Read(buffer)
				if n > 0 {
					if _, err := w.Write(buffer[:n]); err != nil {
						return
					}
					if f, ok := w.(http.Flusher); ok {
						f.Flush()
					}
				}
				if e != nil {
					return
				}
			}
		}
		_, _ = io.Copy(w, response.Body)
	})
	server := http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	go func() { _, _ = io.Copy(io.Discard, os.Stdin); _ = server.Close() }()
	json.NewEncoder(os.Stdout).Encode(map[string]string{"url": "http://" + listener.Addr().String() + prefix + "/?displayId=" + strconv.Itoa(q.DisplayID)})
	e = server.Serve(listener)
	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}
