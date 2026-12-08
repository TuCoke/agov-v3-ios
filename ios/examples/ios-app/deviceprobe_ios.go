//go:build ios && sdkprobe

package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing/fstest"
	"time"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/internal/stream"
	"gomaton.dev/sdk/internal/vdisplayhost"
	"gomaton.dev/sdk/resource"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"gomaton.dev/sdk/webui"
)

func newProbeDisplay() *vdisplay.Vdisplay {
	v := vdisplay.Create(320, 480, 320)
	require(v != nil, "create video source display")
	if !v.LaunchApp(app.SelfPackage()) {
		v.Destroy()
		panic("launch video source page")
	}
	return v
}

// Diagnostic controllers must wait until the device listener exists before
// opening a USB-forwarded connection; a local TCP accept alone is not readiness.
var videoProbeReady func()

func liveProbe(result map[string]string, secondary bool) {
	display := 0
	if secondary {
		v := newProbeDisplay()
		defer v.Destroy()
		display = v.GetDisplayId()
		result["displayId"] = fmt.Sprint(display)
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 48657})
	require(err == nil, "USB listen: %v", err)
	defer listener.Close()
	listener.SetDeadline(time.Now().Add(25 * time.Second))
	if videoProbeReady != nil {
		videoProbeReady()
	}
	conn, err := listener.Accept()
	require(err == nil, "USB receiver: %v", err)
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(4 * time.Second))
	reader := bufio.NewReaderSize(conn, 1024)
	token, err := reader.ReadSlice('\n')
	require(err == nil && strings.TrimSpace(string(token)) == os.Getenv("AGOV_DEVICE_RUN"), "USB session mismatch")
	var mu sync.Mutex
	frames := 0
	var sendErr error
	core.H264StreamSetCallback(func(p []byte) {
		if len(p) < 6 || p[0] != 0 || !bytes.HasPrefix(p[1:], []byte{0, 0, 0, 1}) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if sendErr != nil {
			return
		}
		conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(p)-1))
		if _, sendErr = conn.Write(size[:]); sendErr == nil {
			_, sendErr = conn.Write(p[1:])
		}
		if sendErr == nil {
			frames++
		}
	})
	defer core.H264StreamSetCallback(nil)
	if display == 0 {
		core.SetEncoderParams(720, 1500000, 15)
		core.StartEncoding()
		if os.Getenv("AGOV_INTERACTIVE") == "1" {
			readControls(conn, reader, display)
		} else {
			time.Sleep(15 * time.Second)
		}
		core.StopEncoding()
	} else {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			err := stream.Capture(ctx, stream.Config{DisplayID: display, FPS: 15, Bitrate: 1500000})
			if err != nil && ctx.Err() == nil {
				conn.Close()
			}
			done <- err
		}()
		if os.Getenv("AGOV_INTERACTIVE") == "1" {
			readControls(conn, reader, display)
		} else {
			select {
			case err := <-done:
				require(false, "encoder stopped: %v", err)
			case <-time.After(15 * time.Second):
			}
		}
		cancel()
		err = <-done
		require(errors.Is(err, context.Canceled), "video capture: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	require(frames >= 2 && sendErr == nil, "frames=%d USB error=%v", frames, sendErr)
	result["sentFrames"] = fmt.Sprint(frames)
}

func readControls(conn net.Conn, reader *bufio.Reader, display int) {
	pressed := false
	x, y := 0, 0
	defer func() {
		if pressed {
			core.MotionTouchUp(x, y, 0, display)
		}
	}()
	for {
		conn.SetReadDeadline(time.Now().Add(6 * time.Second))
		line, err := reader.ReadSlice('\n')
		if err != nil {
			return
		}
		var event struct {
			Phase         string
			X, Y          float64
			Width, Height int
		}
		if json.Unmarshal(line, &event) != nil {
			return
		}
		switch event.Phase {
		case "stop":
			return
		case "ping":
			continue
		}
		if event.X < 0 || event.X > 1 || event.Y < 0 || event.Y > 1 {
			return
		}
		w, h, _, _ := core.DeviceGetDisplayInfo(display)
		if w <= 0 || h <= 0 || event.Width <= 0 || event.Height <= 0 || (event.Width > event.Height) != (w > h) {
			return
		}
		x, y = int(event.X*float64(w-1)), int(event.Y*float64(h-1))
		switch event.Phase {
		case "down":
			if pressed {
				return
			}
			pressed = true
			core.MotionTouchDown(x, y, 0, display)
		case "move":
			if !pressed {
				return
			}
			core.MotionTouchMove(x, y, 0, display)
		case "up":
			if !pressed {
				return
			}
			core.MotionTouchUp(x, y, 0, display)
			pressed = false
		default:
			return
		}
	}
}

func previewTouch(result map[string]string) {
	v := vdisplay.Create(320, 480, 320)
	require(v != nil, "create")
	defer v.Destroy()
	require(v.LaunchApp(app.SelfPackage()), "launch host")
	events := make(chan [4]int, 256)
	v.SetTouchCallback(func(x, y, action, id int) {
		select {
		case events <- [4]int{x, y, action, id}:
		default:
		}
	})
	v.SetTitle("请在预览内容内按住并滑动后松手")
	v.SetPreviewWindowSize(65)
	v.ShowPreviewWindow()
	timer := time.NewTimer(35 * time.Second)
	defer timer.Stop()
	down, moved := false, false
	var origin [4]int
	for {
		select {
		case e := <-events:
			require(e[3] == v.GetDisplayId(), "wrong display %d", e[3])
			switch e[2] {
			case vdisplay.ActionDown:
				down, moved = true, false
				origin = e
			case vdisplay.ActionMove:
				if down && (e[0] != origin[0] || e[1] != origin[1]) {
					moved = true
				}
			case vdisplay.ActionCancel:
				down, moved = false, false
			case vdisplay.ActionUp:
				if down && moved {
					result["gesture"] = fmt.Sprintf("%v -> %v", origin, e)
					return
				}
				down = false
			}
		case <-timer.C:
			result["status"] = "INCONCLUSIVE"
			result["error"] = "未观察到目标副屏完整的按下、移动、抬起回调"
			return
		}
	}
}

func crossApp(result map[string]string, target, process, marker, dir string) {
	if target == "" || process == "" || marker == "" {
		result["status"] = "SKIP"
		result["error"] = "请预先打开授权测试 App，提供 Bundle ID、进程名和当前页面特有的文字"
		return
	}
	require(target != app.SelfPackage(), "target is the host")
	before := system.GetPid(process)
	result["target"] = target
	result["pidBefore"] = fmt.Sprint(before)
	// Real apps need normal phone geometry. The small 320px fixture display
	// can be under UIKit's minimum logical width once divided by screen scale.
	v := vdisplay.Create(1080, 1920, 320)
	require(v != nil, "create")
	defer v.Destroy()
	result["displayId"] = fmt.Sprint(v.GetDisplayId())
	launched := v.LaunchApp(target)
	result["launchAccepted"] = fmt.Sprint(launched)
	require(launched, "目标未被副屏宿主接管：%s", target)
	after := system.GetPid(process)
	result["pidAfter"] = fmt.Sprint(after)
	if before > 0 && after > 0 {
		require(after == before, "target process restarted")
	}
	source, ready := vdisplayhost.LookupNodeSource(v.GetDisplayId())
	encoded, _ := json.Marshal(source)
	result["sourceBeforePreview"] = string(encoded)
	result["sourceReadyBeforePreview"] = fmt.Sprint(ready)
	v.SetTitle("外部 App 副屏诊断")
	v.SetPreviewWindowSize(60)
	v.ShowPreviewWindow()
	for attempt := 0; attempt < 6; attempt++ {
		time.Sleep(500 * time.Millisecond)
		source, ready = vdisplayhost.LookupNodeSource(v.GetDisplayId())
		if ready {
			break
		}
	}
	encoded, _ = json.Marshal(source)
	result["sourceAfterPreview"] = string(encoded)
	result["sourceReadyAfterPreview"] = fmt.Sprint(ready)
	// Save capture evidence before page-marker assertions. A missing marker is
	// not evidence that the surface is black or that the app lacks a context.
	img := images.CaptureScreen(0, 0, 0, 0, v.GetDisplayId())
	if img != nil && !img.Bounds().Empty() {
		if file, err := os.Create(filepath.Join(dir, "external-display.png")); err == nil {
			png.Encode(file, img)
			file.Close()
		}
		visible, total := 0, 0
		for y := 0; y < img.Rect.Dy(); y += 4 {
			for x := 0; x < img.Rect.Dx(); x += 4 {
				c := img.NRGBAAt(x, y)
				total++
				if c.R > 24 || c.G > 24 || c.B > 24 {
					visible++
				}
			}
		}
		result["visibleSamples"] = fmt.Sprintf("%d/%d", visible, total)
		result["frameVisible"] = fmt.Sprint(visible > 4 && visible*100 > total)
	} else {
		result["frameVisible"] = "false"
		result["captureError"] = "no external app pixels"
	}
	_, status, hasContext, captureErr := vdisplayhost.DirectCapture(v.GetDisplayId())
	result["directCaptureStatus"] = fmt.Sprint(status)
	result["hasRenderContext"] = fmt.Sprint(hasContext)
	if captureErr != nil {
		result["directCaptureError"] = captureErr.Error()
	}
	require(ready, "外部 App 场景已请求，但尚无有效渲染 context：%s", result["sourceAfterPreview"])
	require(result["frameVisible"] == "true", "外部 App 副屏未取得可见画面")
	u := uiacc.New(v.GetDisplayId())
	require(u != nil, "selector")
	defer u.Release()
	require(u.PackageName(target).Text(marker).WaitFor(3000) != nil, "原页面标记未在目标 App 的副屏节点中出现")
	if before <= 0 || after <= 0 {
		result["status"] = "INCONCLUSIVE"
		result["error"] = "已取得目标页面节点和画面，无法确认是否沿用原进程"
	}
}

func resourceProbe() {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, e := w.Create("probe.txt")
	require(e == nil, "zip: %v", e)
	_, e = f.Write([]byte("ios-probe"))
	require(e == nil, "write text")
	f, e = w.Create("images/sample.png")
	require(e == nil, "image member")
	_, e = f.Write(ocrFixture)
	require(e == nil && w.Close() == nil, "write zip")
	require(resource.UseArchive(b.Bytes()), "open resource archive")
	img := images.ReadFromResource("sample")
	require(img != nil && len(img.Pix) > 0, "read resource image")
	original := img.Pix[0]
	img.Pix[0] ^= 255
	again := images.ReadFromResource("images/sample.png")
	require(again != nil && again.Pix[0] == original, "resource image copy aliased")
	s, ok := resource.Text("probe")
	require(ok && s == "ios-probe", "text resource round trip")
}

func webProbe() {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	var loaded, hidden bool
	err := webui.RunContext(ctx, fstest.MapFS{"ui.html": {Data: []byte("sdk-probe-web")}}, func(*webui.Page) {}, func(url string) error {
		client := http.Client{Timeout: 3 * time.Second}
		r, e := client.Get(url)
		if e != nil {
			return e
		}
		defer r.Body.Close()
		body, e := io.ReadAll(r.Body)
		loaded = e == nil && r.StatusCode == 200 && bytes.Contains(body, []byte("sdk-probe-web"))
		cancel()
		return e
	}, func() { hidden = true })
	require(loaded && hidden && (err == nil || err == context.Canceled), "web UI lifecycle loaded=%t hidden=%t error=%v", loaded, hidden, err)
}
