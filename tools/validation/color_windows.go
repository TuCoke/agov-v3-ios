//go:build windows

// Run with: go run tools/validation/color_windows.go <NDK root or color.dll>
// The DLL is compiled from android/sdk/images/color.c, without a CRT. This
// checks the real C implementation on Windows, not Android injection or capture.
package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"unsafe"
)

type spec struct{ r, g, b, dr, dg, db int32 }

func address[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

func library(input string) (string, func(), error) {
	if info, err := os.Stat(input); err != nil || !info.IsDir() {
		return input, func() {}, err
	}
	root, err := os.Getwd()
	if err != nil {
		return "", nil, err
	}
	for {
		if _, err = os.Stat(filepath.Join(root, "android/sdk/images/color.c")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			return "", nil, fmt.Errorf("run from the SDK repository")
		}
		root = parent
	}
	dir, err := os.MkdirTemp("", "agov-color-validate-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	bin := filepath.Join(input, "toolchains/llvm/prebuilt/windows-x86_64/bin")
	object := filepath.Join(dir, "color.obj")
	dll := filepath.Join(dir, "color.dll")
	commands := []*exec.Cmd{
		exec.Command(filepath.Join(bin, "clang.exe"), "--target=x86_64-w64-windows-gnu", "-ffreestanding", "-O2", "-c", filepath.Join(root, "android/sdk/images/color.c"), "-o", object),
		exec.Command(filepath.Join(bin, "ld.lld.exe"), "-flavor", "link", "/dll", "/noentry", "/nodefaultlib", "/export:kit_scan_rgba", "/export:kit_find", "/export:kit_count", "/export:kit_find_multi_all", object, "/out:"+dll),
	}
	for _, command := range commands {
		command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if out, err := command.CombinedOutput(); err != nil {
			cleanup()
			return "", nil, fmt.Errorf("native validation build: %w\n%s", err, out)
		}
	}
	return dll, cleanup, nil
}
func main() {
	if len(os.Args) != 2 {
		panic("expected NDK root or compiled color.dll path")
	}
	path, cleanup, err := library(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer cleanup()
	dll, err := syscall.LoadDLL(path)
	if err != nil {
		panic(err)
	}
	defer dll.Release()
	procs := map[string]*syscall.Proc{}
	for _, name := range []string{"kit_scan_rgba", "kit_find", "kit_count", "kit_find_multi_all"} {
		p, e := dll.FindProc(name)
		if e != nil {
			panic(e)
		}
		procs[name] = p
	}
	call := func(name string, args ...uintptr) int { r, _, _ := procs[name].Call(args...); return int(int32(r)) }
	rng := rand.New(rand.NewSource(20261208))
	cases := 0
	for trial := 0; trial < 200; trial++ {
		w, h := 3+rng.Intn(17), 3+rng.Intn(13)
		stride := w*4 + rng.Intn(5)*4
		rgba, rgb := make([]byte, stride*h), make([]byte, w*h*3)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				for c := 0; c < 3; c++ {
					v := byte(rng.Intn(256))
					rgba[y*stride+x*4+c] = v
					rgb[(y*w+x)*3+c] = v
				}
				rgba[y*stride+x*4+3] = byte(rng.Intn(256))
			}
		}
		anchor := []spec{{128, 128, 128, 50, 50, 50}, {int32(rgb[0]), int32(rgb[1]), int32(rgb[2]), 0, 0, 0}}
		relative := []spec{{128, 128, 128, 70, 70, 70}}
		dx, dy, off, cnt := []int32{1}, []int32{-1}, []int32{0}, []int32{1}
		oldOut, newOut := make([]int32, w*h*2), make([]int32, w*h*2)
		var pin runtime.Pinner
		for _, v := range []any{&rgba[0], &rgb[0], &anchor[0], &relative[0], &dx[0], &dy[0], &off[0], &cnt[0], &oldOut[0], &newOut[0]} {
			pin.Pin(v)
		}
		x1, y1, x2, y2 := rng.Intn(w)-1, rng.Intn(h)-1, w+1, h+1
		base := 0
		if trial%3 == 0 {
			base = 255
		}
		for dir := 0; dir < 4; dir++ {
			oldPoint, newPoint := [2]int32{-1, -1}, [2]int32{-1, -1}
			pin.Pin(&oldPoint)
			pin.Pin(&newPoint)
			oldPrefix := []uintptr{address(&rgb[0]), uintptr(w), uintptr(h), uintptr(x1), uintptr(y1), uintptr(x2), uintptr(y2), address(&anchor[0]), uintptr(len(anchor)), uintptr(base), uintptr(dir)}
			newPrefix := []uintptr{address(&rgba[0]), uintptr(w), uintptr(h), uintptr(stride), uintptr(x1), uintptr(y1), uintptr(x2), uintptr(y2), address(&anchor[0]), uintptr(len(anchor)), uintptr(base), uintptr(dir)}
			oldArgs := append(append([]uintptr{}, oldPrefix...), address(&oldPoint[0]), address(&oldPoint[1]))
			call("kit_find", oldArgs...)
			newArgs := append(append([]uintptr{}, newPrefix...), 0, 0, 0, 0, 0, 0, address(&newPoint[0]), 1, 0)
			call("kit_scan_rgba", newArgs...)
			if oldPoint != newPoint {
				panic(fmt.Sprintf("first match trial=%d dir=%d old=%v new=%v", trial, dir, oldPoint, newPoint))
			}
			countArgs := append([]uintptr{}, oldPrefix[:10]...) // kit_count has no direction.
			oldCount := call("kit_count", countArgs...)
			newArgs = append(append([]uintptr{}, newPrefix...), 0, 0, 0, 0, 0, 0, 0, 0, 1)
			if got := call("kit_scan_rgba", newArgs...); got != oldCount {
				panic(fmt.Sprintf("count mismatch %d != %d", got, oldCount))
			}
			relArgs := []uintptr{address(&dx[0]), address(&dy[0]), address(&off[0]), address(&cnt[0]), address(&relative[0]), 1}
			oldArgs = append(append(append([]uintptr{}, oldPrefix...), relArgs...), address(&oldOut[0]), uintptr(w*h))
			newArgs = append(append(append([]uintptr{}, newPrefix...), relArgs...), address(&newOut[0]), uintptr(w*h), 0)
			oldN, newN := call("kit_find_multi_all", oldArgs...), call("kit_scan_rgba", newArgs...)
			if oldN != newN || !reflect.DeepEqual(oldOut[:oldN*2], newOut[:newN*2]) {
				panic(fmt.Sprintf("multi match trial=%d dir=%d", trial, dir))
			}
			cases++
		}
		pin.Unpin()
	}
	fmt.Printf("PASS: %d strided RGBA cases; first match, counts and relative multi-match equal existing RGB C implementation\n", cases)
}
