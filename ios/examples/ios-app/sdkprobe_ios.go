//go:build ios && sdkprobe

package main

/*
extern int AGToggleOverlayPreview(const char *bundle);
*/
import "C"
import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"gomaton.dev/sdk/core"
	"gomaton.dev/sdk/internal/stream"
	"image"
	"image/color"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime/coverage"
	"strings"
	"sync"
	"time"

	"gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/console"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/dotocr"
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/https"
	"gomaton.dev/sdk/hud"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/imgui"
	"gomaton.dev/sdk/media"
	"gomaton.dev/sdk/motion"
	"gomaton.dev/sdk/opencv"
	"gomaton.dev/sdk/ppocr"
	"gomaton.dev/sdk/storages"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/utils"
	"gomaton.dev/sdk/vdisplay"
	"gomaton.dev/sdk/yolo"
)

//go:embed ocr-fixture.png
var ocrFixture []byte

func require(ok bool, message string, args ...any) {
	if !ok {
		panic(fmt.Sprintf(message, args...))
	}
}

func eventually(f func() bool) bool {
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if f() {
			return true
		}
	}
	return false
}

//export AGSDKProbe
func AGSDKProbe(directory *C.char) {
	probeCase(C.GoString(directory), os.Getenv("AGOV_SDK_CASE"), os.Getenv("AGOV_DEVICE_RUN"), false, "", "", "")
}

// The local console serializes these calls on a background queue.
var localPreview *vdisplay.Vdisplay
var localPreviewLock sync.Mutex

//export AGSDKToggleLocalPreview
func AGSDKToggleLocalPreview() C.int {
	return togglePreviewBundle(app.SelfPackage())
}

//export AGSDKTogglePreviewBundle
func AGSDKTogglePreviewBundle(bundle *C.char) C.int {
	if os.Getenv("AGOV_OVERLAY_HOST") == "" && C.GoString(bundle) != app.SelfPackage() {
		return C.int(C.AGToggleOverlayPreview(bundle))
	}
	return togglePreviewBundle(C.GoString(bundle))
}

func togglePreviewBundle(bundle string) C.int {
	localPreviewLock.Lock()
	defer localPreviewLock.Unlock()
	if localPreview != nil {
		localPreview.Destroy()
		localPreview = nil
		return 0
	}
	width, height := 320, 480
	if bundle != app.SelfPackage() {
		width, height = 1080, 1920
	}
	v := vdisplay.Create(width, height, 320)
	if v == nil {
		return -1
	}
	if !v.LaunchApp(bundle) {
		v.Destroy()
		return -1
	}
	v.SetTitle(bundle)
	v.SetPreviewWindowSize(60)
	v.ShowPreviewWindow()
	localPreview = v
	return 1
}

//export AGSDKLocalProbe
func AGSDKLocalProbe(directory, name, run, target, process, marker *C.char) {
	probeCase(C.GoString(directory), C.GoString(name), C.GoString(run), true, C.GoString(target), C.GoString(process), C.GoString(marker))
}

func probeCase(dir, name, run string, local bool, target, process, marker string) {
	if run != "" && !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(run) {
		return
	}
	fmt.Printf("[SDK] start %s\n", name)
	result := map[string]string{"case": name, "status": "PASS"}
	defer func() {
		if err := recover(); err != nil {
			result["status"] = "FAIL"
			result["error"] = fmt.Sprint(err)
		}
		dest := filepath.Join(dir, "sdk-coverage")
		if run != "" {
			dest += "-" + run
		}
		if !local {
			if err := os.MkdirAll(dest, 0700); err == nil {
				if err = coverage.WriteMetaDir(dest); err == nil {
					err = coverage.WriteCountersDir(dest)
				}
				if err != nil {
					result["coverageError"] = err.Error()
				}
			}
		}
		fmt.Printf("[SDK] result %v\n", result)
		raw, _ := json.Marshal(result)
		if run != "" {
			name = run
		}
		path := filepath.Join(dir, "sdk-"+name+".json")
		if err := os.WriteFile(path+".tmp", raw, 0600); err == nil {
			_ = os.Rename(path+".tmp", path)
		}
	}()
	if run != "" && !local {
		require(startEvidence(dir) == nil, "USB evidence listener unavailable")
	}
	switch name {
	case "frontboard-preview":
		bundle := os.Getenv("AGOV_TARGET_APP")
		require(bundle != "", "AGOV_TARGET_APP is required")
		require(togglePreviewBundle(bundle) > 0, "open external preview: %s", bundle)
		result["target"] = bundle
		result["displayId"] = fmt.Sprint(localPreview.GetDisplayId())
		result["status"] = "PREVIEW_OPEN"
	case "live-h264", "live-vdisplay":
		if local {
			result["status"] = "SKIP"
			result["error"] = "电脑接收和解码需要另一端。手机本地编码请运行 h264。"
		} else {
			liveProbe(result, name == "live-vdisplay")
		}
	case "preview-touch":
		previewTouch(result)
	case "cross-app":
		if !local {
			target, process, marker = os.Getenv("AGOV_TARGET_APP"), os.Getenv("AGOV_TARGET_PROCESS"), os.Getenv("AGOV_TARGET_TEXT")
		}
		crossApp(result, target, process, marker, dir)
	case "resource":
		resourceProbe()
	case "webui":
		webProbe()
	case "core":
		w, h, scale, _ := core.DeviceGetDisplayInfo(0)
		require(w > 0 && h > 0 && scale > 0, "primary display")
		result["display"] = fmt.Sprintf("%dx%d", w, h)
	case "h264", "h264-vdisplay":
		recording := run
		if recording == "" {
			recording = name
		}
		var mu sync.Mutex
		var encoded bytes.Buffer
		var frames int
		core.H264StreamSetCallback(func(packet []byte) {
			if len(packet) < 6 || packet[0] != 0 || !bytes.HasPrefix(packet[1:], []byte{0, 0, 0, 1}) {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if encoded.Len()+len(packet)-1 <= 12<<20 {
				encoded.Write(packet[1:])
				frames++
			}
		})
		defer core.H264StreamSetCallback(nil)
		if name == "h264-vdisplay" {
			v := newProbeDisplay()
			defer v.Destroy()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := stream.Capture(ctx, stream.Config{DisplayID: v.GetDisplayId(), FPS: 15, Bitrate: 1500000})
			require(errors.Is(err, context.DeadlineExceeded), "secondary encoder: %v", err)
			result["displayId"] = fmt.Sprint(v.GetDisplayId())
		} else {
			core.SetEncoderParams(720, 1500000, 15)
			core.StartEncoding()
			time.Sleep(5 * time.Second)
			core.StopEncoding()
		}
		mu.Lock()
		defer mu.Unlock()
		require(frames >= 2, "only %d video packets", frames)
		require(os.WriteFile(filepath.Join(dir, "sdk-"+recording+".h264"), encoded.Bytes(), 0600) == nil, "write H.264")
		result["packets"] = fmt.Sprint(frames)
	case "apkctl":
		require(apkctl.Eval("sdk-ci", "var counter=1; ++counter") == "2", "first evaluation")
		require(apkctl.Eval("sdk-ci", "++counter") == "3", "context persistence")
		bridge := apkctl.Eval("sdk-ci", `(function(){
			var V=objc.class("UIView"), view=objc.call(objc.call(V,"alloc"),"init"), calls=0;
			objc.call(V,"performWithoutAnimation:",function(){
				calls++;
				objc.call(view,"setTransform:",{a:1,b:0,c:0,d:1,tx:17,ty:23});
			});
			var t=objc.call(view,"transform");
			var a=objc.call(objc.call(objc.class("NSAttributedString"),"alloc"),"initWithString:","sdk");
			return calls+":"+t.tx+":"+t.ty+":"+objc.call(a,"length");
		})()`)
		require(bridge == "1:17:23:3", "UIKit bridge: %q", bridge)
	case "app":
		bundle := app.SelfPackage()
		require(bundle != "", "host bundle ID unavailable")
		result["bundle"] = bundle
	case "console":
		c := console.New()
		defer c.Destroy()
		c.SetWindowSize(200, 100).SetWindowPosition(2, 2).SetWindowColor("112233").SetTextColor("FFFFFF").SetTextSize(14)
		c.Println("SDK test")
		c.Clear()
		c.Hide()
		require(eventually(func() bool { return !c.IsVisible() }), "hide")
		c.Show()
		require(eventually(c.IsVisible), "show")
	case "device":
		w, h, scale, rotation := device.GetDisplayInfo()
		require(w > 0 && h > 0 && scale > 0, "display %dx%d density=%d", w, h, scale)
		a, b, c, d := core.DeviceGetDisplayInfo(0)
		require(a == w && b == h && int(math.Round(c)) == scale && d == rotation, "default display differs")
	case "dotocr":
		id := dotocr.SetDict("X$ff$1$1$4")
		require(id > 0, "dictionary handle %d", id)
		img := image.NewNRGBA(image.Rect(0, 0, 20, 14))
		for y := 4; y < 6; y++ {
			for x := 3; x < 7; x++ {
				img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
			}
		}
		x, y := dotocr.FindStrFromImage(img, "X", "ffffff-000000", 1, id)
		require(x == 3 && y == 4, "expected (3,4), got (%d,%d)", x, y)
		require(strings.Contains(dotocr.OcrFromImage(img, "ffffff-000000", 1, false, id), "X"), "glyph decoding")
	case "files":
		p := filepath.Join(dir, "sdk-files", "test.txt")
		q := p + ".copy"
		r := p + ".moved"
		require(files.EnsureDir(p) && files.Create(p), "create")
		files.Write(p, "ab")
		files.AppendBytes(p, []byte("c"))
		require(files.Read(p) == "abc" && files.GetMd5(p) == "900150983cd24fb0d6963f7d28e17f72", "read/hash")
		require(files.Copy(p, q) && files.Move(q, r) && files.Exists(r) && files.IsFile(r), "copy/move")
		require(files.GetName(p) == "test.txt" && files.GetExtension(p) == "txt" && files.GetNameWithoutExtension(p) == "test", "path helpers")
		require(files.Remove(p) && files.Remove(r) && files.IsEmptyDir(filepath.Dir(p)), "cleanup")
	case "https":
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "GET" {
				fmt.Fprint(w, "get")
				return
			}
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
				f, _, e := r.FormFile("file")
				if e != nil {
					w.WriteHeader(400)
					return
				}
				defer f.Close()
				io.Copy(w, f)
				return
			}
			io.Copy(w, r.Body)
		}))
		defer srv.Close()
		code, b := https.Get(srv.URL, 3000)
		require(code == 200 && string(b) == "get", "GET %d %q", code, b)
		code, b = https.Post(srv.URL, []byte("post"), nil, 3000)
		require(code == 200 && string(b) == "post", "POST")
		code, b = https.PostMultipart(srv.URL, "test.txt", []byte("file"), 3000)
		require(code == 200 && string(b) == "file", "multipart")
	case "hud":
		h := hud.New()
		defer h.Destroy()
		h.SetPosition(1, 1, 200, 60).SetBackgroundColor("112233").SetTextSize(16).SetText([]hud.TextItem{{Text: "sdk", TextColor: "FFFFFF"}})
		h.Hide()
		require(eventually(func() bool { return !h.IsVisible() }), "hide")
		h.Show()
		require(eventually(h.IsVisible), "show")
	case "imgui":
		require(imgui.Version() != "", "native ImGui version")
		err := imgui.Init()
		require(err == nil, "init: %v", err)
		defer imgui.Close()
		rendered := make(chan bool, 1)
		imgui.Run(func() {
			visible := imgui.Begin("SDK render test")
			ok := false
			if visible {
				textSize := imgui.CalcTextSize("SDK")
				start := imgui.CursorPos()
				imgui.Text("SDK")
				imgui.Button("Test button")
				imgui.ProgressBar(0.5)
				imgui.Dummy(imgui.NewVec2(8, 12))
				ok = textSize.X > 0 && textSize.Y > 0 && imgui.CursorPos().Y > start.Y
			}
			imgui.End()
			if !visible {
				return
			}
			select {
			case rendered <- ok:
			default:
			}
		})
		select {
		case ok := <-rendered:
			require(ok, "invalid text or widget layout")
		case <-time.After(4 * time.Second):
			panic("no Metal render callback")
		}
	case "opencv":
		mat, e := opencv.NewMatFromBytes(2, 2, opencv.MatTypeCV8UC1, []byte{1, 2, 3, 4})
		require(e == nil, "create: %v", e)
		defer mat.Close()
		copy := mat.Clone()
		defer copy.Close()
		require(!copy.Empty() && copy.Rows() == 2 && copy.Cols() == 2 && copy.GetUCharAt(1, 0) == 3 && bytes.Equal(copy.ToBytes(), []byte{1, 2, 3, 4}), "matrix clone/pixels")
		out := opencv.NewMat()
		defer out.Close()
		require(mat.Channels() == 1 && mat.Total() == 4, "matrix geometry")
		opencv.Flip(mat, &out, 1)
		require(bytes.Equal(out.ToBytes(), []byte{2, 1, 4, 3}), "horizontal flip")
		opencv.Threshold(mat, &out, 2, 255, opencv.ThresholdBinary)
		require(opencv.CountNonZero(out) == 2 && bytes.Equal(out.ToBytes(), []byte{0, 0, 255, 255}), "threshold mask")
		opencv.BitwiseNot(mat, &out)
		require(bytes.Equal(out.ToBytes(), []byte{254, 253, 252, 251}), "invert")
		opencv.Resize(mat, &out, image.Pt(4, 4), 0, 0, opencv.InterpolationNearestNeighbor)
		require(out.Rows() == 4 && out.Cols() == 4 && out.GetUCharAt(3, 3) == 4, "resize")
	case "ppocr-v2", "ppocr-v5":
		model := ppocr.New(strings.TrimPrefix(name, "ppocr-"))
		require(model != nil, "model load")
		defer model.Close()
		rows := model.OcrFromImage(images.ReadFromBytes(ocrFixture), "")
		var labels string
		for _, row := range rows {
			labels += row.Label
		}
		require(strings.Contains(strings.ToUpper(strings.ReplaceAll(labels, " ", "")), "HELLO123"), "recognized %q", labels)
	case "storages":
		table := "sdkci_" + os.Getenv("AGOV_DEVICE_RUN")
		storages.Put(table, "key", "v")
		require(storages.Contains(table, "key") && storages.Get(table, "key") == "v", "put/get")
		storages.Put(table, "key", "w")
		require(storages.GetAll(table)["key"] == "w", "update")
		storages.Remove(table, "key")
		require(!storages.Contains(table, "key"), "remove")
		storages.Clear(table)
	case "system":
		pid := system.GetPid("")
		require(pid == os.Getpid(), "PID %d", pid)
		require(system.GetMemoryUsage(pid) > 0, "own process memory")
	case "utils":
		require(utils.S2i(utils.I2s(-19)) == -19 && utils.S2f(utils.F2s(1.25)) == 1.25 && utils.S2b(utils.B2s(true)) && !utils.S2b(utils.B2s(false)), "conversions")
		n := utils.Random(2, 8)
		require(n >= 2 && n <= 8, "random bounds")
		t := time.Now()
		utils.Sleep(5)
		require(time.Since(t) >= 5*time.Millisecond, "sleep")
	case "yolo":
		// The sink consumes the input image. A constant NCNN head supplies one known detection.
		p := filepath.Join(dir, "ci.param")
		b := filepath.Join(dir, "ci.bin")
		l := filepath.Join(dir, "ci.labels")
		files.Write(p, "7767517\n3 2\nInput images 0 1 images\nSplit consume 1 0 images\nMemoryData expected 0 1 output 0=65 1=8400\n")
		weights := make([]byte, 8400*65*4)
		for row := 0; row < 8400; row++ {
			score := float32(-16)
			if row == 3200 {
				score = 16
			}
			binary.LittleEndian.PutUint32(weights[(row*65+64)*4:], math.Float32bits(score))
		}
		files.WriteBytes(b, weights)
		files.Write(l, "fixture\n")
		m := yolo.New("v8", 1, p, b, l)
		require(m != nil, "fixture model load")
		defer m.Close()
		rows := m.DetectFromImage(image.NewNRGBA(image.Rect(0, 0, 64, 64)))
		require(len(rows) == 1 && rows[0].Label == "fixture" && rows[0].Score > .9, "decoded results: %+v", rows)
	case "media":
		require(media.PlayMP3(filepath.Join(dir, "missing-audio.mp3")) != nil, "missing audio accepted")
	case "motion", "uiacc", "ime", "images", "vdisplay":
		exerciseDisplay(name)
	default:
		panic("unknown suite " + name)
	}
}

func exerciseDisplay(name string) {
	v := vdisplay.Create(320, 480, 320)
	require(v != nil, "create")
	defer v.Destroy()
	id := v.GetDisplayId()
	require(id > 0, "invalid virtual display ID: %d", id)
	bundle := app.SelfPackage()
	require(bundle != "", "display %d: host bundle ID unavailable", id)
	require(v.LaunchApp(bundle), "display %d: unable to launch %q", id, bundle)
	switch name {
	case "vdisplay":
		found := func() bool {
			for _, row := range vdisplay.GetList() {
				if row.DisplayId == id {
					return true
				}
			}
			return false
		}
		require(found(), "missing active display")
		v.SetTitle("CI")
		v.SetPreviewWindowSize(50)
		v.SetPreviewWindowPos(5, 5)
		v.ShowPreviewWindow()
		v.HidePreviewWindow()
		v.Destroy()
		require(!found(), "destroyed screen remains")
	case "images":
		crop := images.CaptureScreen(4, 4, 12, 12, id)
		require(crop != nil && crop.Bounds().Dx() == 8 && crop.Bounds().Dy() == 8, "crop dimensions")
		require(crop.NRGBAAt(1, 1) == (color.NRGBA{255, 0, 0, 255}), "pixel: %v", crop.NRGBAAt(1, 1))
		require(strings.EqualFold(images.Pixel(5, 5, id), "FF0000") && images.CmpColor(5, 5, "FF0000", 1, id), "screen color")
		x, y := images.FindColor(0, 0, 10, 10, "FF0000", 1, 0, id)
		require(x >= 0 && y >= 0, "find red")
		data := images.EncodeToBytes(crop, "png", 100)
		decoded := images.ReadFromBytes(data)
		require(decoded != nil && bytes.Equal(crop.Pix, decoded.Pix), "PNG round trip")
	case "motion", "uiacc", "ime":
		u := uiacc.New(id)
		require(u != nil, "selector")
		defer u.Release()
		counter := u.Id("counter").WaitFor(2000)
		require(counter != nil, "counter missing")
		switch name {
		case "uiacc":
			selection := u.TextContains("er").TextStartsWith("ze").TextEndsWith("ro").TextMatches("^zero$").
				IdContains("ount").IdStartsWith("cou").IdEndsWith("ter").IdMatches("^counter$").
				ClassName(counter.GetClassName()).ClassNameContains("Button").PackageName(app.SelfPackage()).
				Clickable(true).Enabled(true).Selected(false).Checked(false).Password(false)
			found := selection.Find()
			require(len(found) == 1 && found[0].GetText() == "zero", "selector chain matched %d nodes; counter: %s", len(found), counter.ToString())
			require(counter.GetEnabled() && !counter.GetSelected() && !counter.GetChecked() && !counter.GetPassword() && counter.GetPackageName() == app.SelfPackage() && counter.GetBoundsInParent().Width > 0, "node attributes")
			parent := counter.GetParent()
			require(counter.IsValid() && parent != nil && parent.GetChild(counter.GetIndex()).GetId() == "counter", "node parent/child")
			require(len(parent.GetChildren()) >= 3 && len(counter.GetSiblings()) >= 2, "node siblings")
			field := u.Id("input").FindOnce()
			require(field != nil && field.SetText("source209") && field.SetSelection(0, 6), "set text/selection")
			require(!field.SetSelection(0, 1000), "out of range selection accepted")
			require(counter.GetId() == "counter" && counter.GetClickable() && counter.Click(), "node click")
			require(u.Text("one").WaitFor(2000) != nil, "click callback")
			require(v.LaunchApp(app.SelfPackage()) && !counter.Click(), "stale node accepted")
			require(u.Text("one").WaitFor(2000) != nil, "reopening the same display reset its counter")
		case "motion":
			rect := counter.GetBounds()
			motion.Click(rect.CenterX, rect.CenterY, 0, id)
			require(u.Text("one").WaitFor(2000) != nil, "coordinate tap")
			mark := u.Id("scrollmark").WaitFor(2000)
			require(mark != nil, "scroll marker")
			old := mark.GetBounds().Top
			motion.Swipe(80, 255, 80, 215, 220, 0, id)
			require(eventually(func() bool { n := u.Id("scrollmark").FindOnce(); return n != nil && n.GetBounds().Top < old }), "scroll position unchanged")
		case "ime":
			originalClipboard := ime.GetClipText()
			defer ime.SetClipText(originalClipboard)
			require(ime.SetClipText("sdk-ci") && ime.GetClipText() == "sdk-ci", "clipboard round trip")
			field := u.Id("input").WaitFor(2000)
			require(field != nil && field.Click(), "focus")
			ime.InputText("test123", id)
			require(eventually(func() bool { n := u.Id("input").FindOnce(); return n != nil && n.GetDesc() == "test123" }), "text not visible in field")
		}
	}
}
