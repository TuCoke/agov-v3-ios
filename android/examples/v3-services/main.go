package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"
	"time"

	"gomaton.dev/sdk/console"
	"gomaton.dev/sdk/dotocr"
	"gomaton.dev/sdk/files"
	"gomaton.dev/sdk/https"
	"gomaton.dev/sdk/ime"
	"gomaton.dev/sdk/js"
	"gomaton.dev/sdk/media"
	"gomaton.dev/sdk/plugin"
	"gomaton.dev/sdk/resource"
	"gomaton.dev/sdk/rhino"
	"gomaton.dev/sdk/storages"
	"gomaton.dev/sdk/system"
	"gomaton.dev/sdk/utils"
	"gomaton.dev/sdk/webui"
)

func main() {
	failures := 0
	check := func(name string, ok bool) {
		if ok {
			console.New().Println("PASS", name)
		} else {
			console.New().Println("FAIL", name)
			failures++
		}
	}
	dir, e := os.MkdirTemp("/data/local/tmp", "agov-services-")
	if e != nil {
		panic(e)
	}
	path := filepath.Join(dir, "source")
	files.Write(path, "abc")
	files.Append(path, "def")
	cp := filepath.Join(dir, "copy")
	moved := filepath.Join(dir, "moved")
	check("file write/append/copy/move/read/hash", files.Copy(path, cp) && files.Move(cp, moved) && !files.Exists(cp) && files.Read(moved) == "abcdef" && files.GetMd5(moved) == "e80b5017098950fc58aad83c8c14978e")
	check("file cleanup", files.Remove(dir) && !files.Exists(dir))
	table := filepath.Base(dir)
	storages.Put(table, "label", "杭州")
	check("KV put/get/list", storages.Contains(table, "label") && storages.Get(table, "label") == "杭州" && storages.GetAll(table)["label"] == "杭州")
	storages.Remove(table, "label")
	check("KV removal", !storages.Contains(table, "label") && storages.ClearWithError(table) == nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			fmt.Fprint(w, "ready")
			return
		}
		var body io.Reader = r.Body
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			f, h, e := r.FormFile("file")
			if e != nil || h.Filename != "probe.txt" {
				w.WriteHeader(400)
				return
			}
			defer f.Close()
			body = f
		}
		io.Copy(w, body)
	}))
	code, data := https.Get(server.URL, 3000)
	check("HTTP GET", code == 200 && string(data) == "ready")
	code, data = https.Post(server.URL, []byte("posted"), nil, 3000)
	check("HTTP POST", code == 200 && string(data) == "posted")
	code, data = https.PostMultipart(server.URL, "probe.txt", []byte("uploaded"), 3000)
	check("HTTP multipart", code == 200 && string(data) == "uploaded")
	server.Close()
	out, e := system.ShellTimeout("printf probe", 2000)
	check("shell and process memory", out == "probe" && e == nil && system.MemKB(os.Getpid()) > 0)
	check("current input method listed", ime.GetCurrentIME() != "" && len(ime.GetIMEList()) > 0)
	n, ok := js.EvalInt("6*7")
	check("JS integer result", ok && n == 42)
	a := rhino.Eval("probeA", "var testValue=20;testValue+2")
	b := rhino.Eval("probeB", "typeof testValue")
	check("Rhino scoped state", a == "22" && b == "undefined")
	rhino.Close("probeA")
	rhino.Close("probeB")
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	f, e := z.Create("fonts.txt")
	if e != nil {
		panic(e)
	}
	fmt.Fprint(f, "A$ff$1$0.0.8$4")
	if e = z.Close(); e != nil {
		panic(e)
	}
	check("RC ZIP", resource.UseArchive(archive.Bytes()))
	dict, ok := resource.Text("fonts")
	check("RC dictionary entry", ok && strings.HasPrefix(dict, "A$"))
	im := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	for y := 5; y < 7; y++ {
		for x := 4; x < 8; x++ {
			im.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	x, y := dotocr.FindStrFromImage(im, "A", "ffffff-000000", 1, dotocr.SetDict(dict))
	check("dotocr glyph position", x == 4 && y == 5)
	crop := im.SubImage(image.Rect(2, 3, 14, 15)).(*image.NRGBA)
	x, y = dotocr.FindStrFromImage(crop, "A", "ffffff-000000", 1, dotocr.SetDictFromResource(""))
	check("embedded RC cropped image stride", x == 2 && y == 2)
	check("packed glyph OCR", dotocr.OcrFromImage(im, "ffffff-000000", 1, false, dotocr.SetDict(dict)) == "A")
	check("invalid font rejection", dotocr.SetDict("invalid") < 0)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	hidden, served := false, false
	e = webui.RunContext(ctx, fstest.MapFS{"ui.html": &fstest.MapFile{Data: []byte("webui-probe")}}, func(*webui.Page) {}, func(url string) error {
		code, b := https.Get(url, 2000)
		served = code == 200 && string(b) == "webui-probe"
		cancel()
		return nil
	}, func() { hidden = true })
	cancel()
	check("WebUI local asset and close", served && hidden && errors.Is(e, context.Canceled))
	stream, e := media.OpenScreenVideo(media.VideoOptions{FPS: 4, JPEGQuality: 65})
	if e == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		first, e1 := stream.Next(ctx)
		second, e2 := stream.Next(ctx)
		config, ej := jpeg.DecodeConfig(bytes.NewReader(second.JPEG))
		check("MJPEG consecutive frames", e1 == nil && e2 == nil && second.Sequence > first.Sequence && ej == nil && config.Width == second.Width && config.Height == second.Height)
		cancel()
		stream.Close()
	} else {
		check("MJPEG open", false)
	}
	hostErr := checkHost()
	if hostErr != nil {
		fmt.Println(hostErr)
	}
	check("APK session and HUD wire round trip", hostErr == nil)
	start := time.Now()
	utils.Sleep(10)
	check("utils sleep and range", time.Since(start) >= 10*time.Millisecond && utils.Random(7, 7) == 7)
	_, e = plugin.LoadAPK("missing.apk")
	check("missing plugin APK rejected", errors.Is(e, os.ErrNotExist))
	if failures > 0 {
		os.Exit(1)
	}
}
