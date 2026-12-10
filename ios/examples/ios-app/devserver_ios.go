//go:build ios && cgo

package main

/*
#include <stdlib.h>
extern char *AGDevDocuments(void);
extern char *AGDevStart(const char *path);
extern char *AGDevStatus(void);
extern char *AGDevPreview(const char *bundle);
extern char *AGDevBuiltin(void);
extern void AGStopOverlayHost(void);
*/
import "C"

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"debug/macho"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/vdisplay"
)

//export AGHostPreview
func AGHostPreview(bundle *C.char) C.int {
	v := vdisplay.Create(1080, 1920, 320)
	if v == nil {
		return -1
	}
	if !v.LaunchApp(C.GoString(bundle)) {
		v.Destroy()
		return -1
	}
	v.SetTitle(app.GetName(C.GoString(bundle)))
	v.SetPreviewWindowSize(50)
	v.SetTouchCallback(func(x, y, action, id int) { fmt.Printf("[touch] displayId=%d action=%d x=%d y=%d\n", id, action, x, y) })
	v.ShowPreviewWindow()
	return 1
}

//export AGStartDevService
func AGStartDevService() C.int {
	key := os.Getenv("AGOV_DEV_TOKEN")
	if len(key) != 64 {
		return 0
	}
	p := C.AGDevDocuments()
	if p == nil {
		return 0
	}
	dir := C.GoString(p)
	C.free(unsafe.Pointer(p))
	lanOpen := os.Getenv("AGOV_DEV_LAN") == "1"
	listener, err := net.Listen("tcp4", "0.0.0.0:8820")
	for deadline := time.Now().Add(2 * time.Second); errors.Is(err, syscall.EADDRINUSE) && time.Now().Before(deadline); {
		time.Sleep(100 * time.Millisecond)
		listener, err = net.Listen("tcp4", "0.0.0.0:8820")
	}
	if err != nil {
		fmt.Println("development service:", err)
		return 0
	}
	var mu sync.Mutex
	selected := ""
	selectionPath := filepath.Join(dir, "selected-program")
	if saved, e := os.ReadFile(selectionPath); e == nil {
		id := strings.TrimSpace(string(saved))
		if decoded, e := hex.DecodeString(id); e == nil && len(decoded) == 32 {
			candidate := filepath.Join(dir, "Scripts", id)
			if info, e := os.Stat(filepath.Join(candidate, "Program.app", "AGScript")); e == nil && info.Mode().IsRegular() {
				selected = candidate
			}
		}
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorized := subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) == 1
		if !authorized && lanOpen {
			host, _, splitErr := net.SplitHostPort(r.RemoteAddr)
			if splitErr == nil {
				if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
					authorized = true
				}
			}
		}
		if !authorized {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		fail := func(err error) { http.Error(w, err.Error(), 500) }
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/builtin":
			failure := C.AGDevBuiltin()
			if failure != nil {
				message := C.GoString(failure)
				C.free(unsafe.Pointer(failure))
				fail(fmt.Errorf("%s", message))
				return
			}
			io.WriteString(w, "started")
		case r.Method == "GET" && r.URL.Path == "/v1/apps":
			json.NewEncoder(w).Encode(app.GetList(true))
		case r.Method == "POST" && r.URL.Path == "/v1/preview":
			var request struct{ Bundle string }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request) != nil || request.Bundle == "" || !app.IsInstalled(request.Bundle) {
				http.Error(w, "Choose an installed application", 400)
				return
			}
			bundle := C.CString(request.Bundle)
			failure := C.AGDevPreview(bundle)
			C.free(unsafe.Pointer(bundle))
			if failure != nil {
				message := C.GoString(failure)
				C.free(unsafe.Pointer(failure))
				fail(fmt.Errorf("%s", message))
				return
			}
			io.WriteString(w, "started")
		case r.Method == "GET" && r.URL.Path == "/v1/status":
			w.Header().Set("Content-Type", "application/json")
			state := map[string]any{"protocol": 1, "host": "agov"}
			raw := C.AGDevStatus()
			if raw != nil {
				_ = json.Unmarshal([]byte(C.GoString(raw)), &state)
				C.free(unsafe.Pointer(raw))
			}
			id := ""
			if selected != "" {
				id = filepath.Base(selected)
			}
			state["protocol"], state["host"], state["selected"] = 1, "agov", id
			json.NewEncoder(w).Encode(state)
		case r.Method == "PUT" && r.URL.Path == "/v1/program":
			body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 128<<20))
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			sum := sha256.Sum256(body)
			id := hex.EncodeToString(sum[:])
			z, e := zip.NewReader(bytes.NewReader(body), int64(len(body)))
			if e != nil {
				http.Error(w, "Invalid program archive", 400)
				return
			}
			scripts := filepath.Join(dir, "Scripts")
			if e = os.MkdirAll(scripts, 0700); e != nil {
				fail(e)
				return
			}
			stage, e := os.MkdirTemp(scripts, "upload-")
			if e != nil {
				fail(e)
				return
			}
			defer os.RemoveAll(stage)
			total := uint64(0)
			if len(z.File) > 10000 {
				http.Error(w, "Too many files", 400)
				return
			}
			for _, f := range z.File {
				name := f.Name
				if strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains(name, ":") || f.Mode()&os.ModeSymlink != 0 {
					http.Error(w, "Invalid archive path", 400)
					return
				}
				clean := filepath.Clean(filepath.FromSlash(name))
				if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
					http.Error(w, "Invalid archive path", 400)
					return
				}
				if f.UncompressedSize64 > 160<<20-total {
					http.Error(w, "Archive too large", 400)
					return
				}
				total += f.UncompressedSize64
				destination := filepath.Join(stage, clean)
				if f.FileInfo().IsDir() {
					e = os.MkdirAll(destination, 0700)
				} else {
					e = os.MkdirAll(filepath.Dir(destination), 0700)
					if e == nil {
						var input io.ReadCloser
						input, e = f.Open()
						if e == nil {
							var output *os.File
							output, e = os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
							if e == nil {
								_, e = io.Copy(output, io.LimitReader(input, int64(f.UncompressedSize64)+1))
								ce := output.Close()
								if e == nil {
									e = ce
								}
							}
							input.Close()
						}
					}
				}
				if e != nil {
					fail(e)
					return
				}
			}
			executable := filepath.Join(stage, "Program.app", "AGScript")
			m, e := macho.Open(executable)
			if e != nil {
				http.Error(w, "Missing Mach-O script", 400)
				return
			}
			valid := m.Cpu == macho.CpuArm64 && m.Type == macho.TypeExec
			m.Close()
			if !valid {
				http.Error(w, "Expected ARM64 executable", 400)
				return
			}
			if e = os.Chmod(executable, 0755); e != nil {
				fail(e)
				return
			}
			final := filepath.Join(scripts, id)
			if _, e = os.Stat(final); os.IsNotExist(e) {
				e = os.Rename(stage, final)
			} else {
				e = nil
			}
			if e != nil {
				fail(e)
				return
			}
			selected = final
			if e = os.WriteFile(selectionPath+".tmp", []byte(id), 0600); e == nil {
				e = os.Rename(selectionPath+".tmp", selectionPath)
			}
			if e != nil {
				fail(e)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"program": id})
		case r.Method == "POST" && r.URL.Path == "/v1/start":
			if selected == "" {
				http.Error(w, "Upload a program first", 409)
				return
			}
			path := C.CString(filepath.Join(selected, "Program.app", "AGScript"))
			failure := C.AGDevStart(path)
			C.free(unsafe.Pointer(path))
			if failure != nil {
				message := C.GoString(failure)
				C.free(unsafe.Pointer(failure))
				fail(fmt.Errorf("%s", message))
				return
			}
			io.WriteString(w, "started")
		case r.Method == "POST" && r.URL.Path == "/v1/stop":
			C.AGStopOverlayHost()
			io.WriteString(w, "stopped")
		case r.Method == "GET" && r.URL.Path == "/v1/log":
			f, e := os.Open(filepath.Join(dir, "script-console.log"))
			if os.IsNotExist(e) {
				return
			}
			if e != nil {
				fail(e)
				return
			}
			defer f.Close()
			io.Copy(w, io.LimitReader(f, 4<<20))
		default:
			http.NotFound(w, r)
		}
	})
	go func() {
		server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 120 * time.Second, WriteTimeout: 120 * time.Second}
		if e := server.Serve(listener); e != nil {
			fmt.Println("development service:", e)
		}
	}()
	return 1
}
