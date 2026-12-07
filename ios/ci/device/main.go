//go:build ios && sdkprobe

package main

/*
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
static char *acceptanceBundlePath(void) {
    CFBundleRef bundle=CFBundleGetMainBundle();
    if (!bundle) return NULL;
    CFURLRef url=CFBundleCopyBundleURL(bundle);
    if (!url) return NULL;
    char *path=malloc(8192);
    if (path && !CFURLGetFileSystemRepresentation(url,true,(UInt8 *)path,8192)) {free(path);path=NULL;}
    CFRelease(url);
    return path;
}
*/
import "C"

import (
	"archive/zip"
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/device"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
)

type acceptanceConfig struct{ Case, Token, Target, Process, Marker string }

func main() {
	bundle := C.acceptanceBundlePath()
	if bundle == nil {
		panic("acceptance bundle path unavailable")
	}
	path := C.GoString(bundle)
	C.free(unsafe.Pointer(bundle))
	raw, err := os.ReadFile(filepath.Join(path, "resources", "acceptance.json"))
	if err != nil {
		panic(err)
	}
	var config acceptanceConfig
	if json.Unmarshal(raw, &config) != nil || len(config.Token) != 32 || config.Case == "" {
		panic("invalid acceptance configuration")
	}
	os.Setenv("AGOV_DEVICE_RUN", config.Token)
	os.Setenv("AGOV_TARGET_APP", config.Target)
	os.Setenv("AGOV_TARGET_PROCESS", config.Process)
	os.Setenv("AGOV_TARGET_TEXT", config.Marker)
	if strings.HasPrefix(config.Case, "live-") {
		os.Setenv("AGOV_INTERACTIVE", "1")
	}
	dir, err := os.MkdirTemp("", "agov-device-accept-")
	if err != nil {
		panic(err)
	}
	var mu sync.Mutex
	phase := "ready"
	var result map[string]string
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"case": config.Case, "phase": phase, "result": result})
	})
	mux.HandleFunc("/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		mu.Lock()
		if phase != "ready" {
			mu.Unlock()
			w.WriteHeader(409)
			return
		}
		phase = "running"
		mu.Unlock()
		go func() {
			if config.Case == "main-images" {
				f := images.CaptureScreen(0, 0, 0, 0)
				row := map[string]string{"case": config.Case, "status": "FAIL", "error": "SDK main-screen capture returned no pixels"}
				if f != nil && !f.Bounds().Empty() {
					row["status"] = "PASS"
					row["dimensions"] = fmt.Sprint(f.Bounds())
					delete(row, "error")
				}
				x, _ := json.Marshal(row)
				os.WriteFile(filepath.Join(dir, "sdk-"+config.Case+".json"), x, 0600)
			} else if config.Case == "plugin" || config.Case == "rhino" {
				x, _ := json.Marshal(map[string]string{"case": config.Case, "status": "SKIP", "error": "Public documentation declares this Android-only; iOS JavaScript is tested through apkctl"})
				os.WriteFile(filepath.Join(dir, "sdk-"+config.Case+".json"), x, 0600)
			} else {
				probeCase(dir, config.Case, "", false, config.Target, config.Process, config.Marker)
			}
			x, e := os.ReadFile(filepath.Join(dir, "sdk-"+config.Case+".json"))
			row := map[string]string{}
			if e != nil || json.Unmarshal(x, &row) != nil {
				row = map[string]string{"case": config.Case, "status": "FAIL", "error": "No result file"}
			}
			mu.Lock()
			result = row
			phase = "done"
			mu.Unlock()
		}()
		w.WriteHeader(202)
	})
	mux.HandleFunc("/fixture", func(w http.ResponseWriter, r *http.Request) {
		row := map[string]any{"apps": app.SelfPackage(), "screenOn": device.IsScreenOn()}
		for _, d := range vdisplay.GetList() {
			u := uiacc.New(d.DisplayId)
			if u == nil {
				continue
			}
			if n := u.Id("counter").FindOnce(); n != nil {
				row["counter"] = n.GetText()
				row["displayId"] = d.DisplayId
			}
			u.Release()
		}
		json.NewEncoder(w).Encode(row)
	})
	mux.HandleFunc("/artifacts", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		done := phase == "done"
		mu.Unlock()
		if !done {
			w.WriteHeader(409)
			return
		}
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		var total int64
		filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			total += info.Size()
			if total > 128<<20 {
				return fmt.Errorf("artifacts exceed limit")
			}
			rel, _ := filepath.Rel(dir, path)
			out, e := z.Create(filepath.ToSlash(rel))
			if e != nil {
				return e
			}
			f, e := os.Open(path)
			if e != nil {
				return e
			}
			_, e = io.Copy(out, f)
			f.Close()
			return e
		})
		z.Close()
		w.Write(b.Bytes())
	})
	listener, err := net.Listen("tcp4", "127.0.0.1:48659")
	if err != nil {
		panic(err)
	}
	server := http.Server{ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 45 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+config.Token)) != 1 {
			http.NotFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})}
	fmt.Printf("[acceptance] case=%s ready\n", config.Case)
	if err = server.Serve(listener); err != nil {
		panic(err)
	}
}
