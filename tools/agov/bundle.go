package main

import (
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// validateAndroidELF checks the bundled dependency closure and the symbols
// bound by the SDK's OCR/YOLO wrappers before touching the device.
func validateAndroidELF(abi, binary string, libraries []string) error {
	machines := map[string]elf.Machine{
		"arm64-v8a": elf.EM_AARCH64, "x86_64": elf.EM_X86_64, "x86": elf.EM_386, "armeabi-v7a": elf.EM_ARM,
	}
	machine, ok := machines[abi]
	if !ok {
		return fmt.Errorf("不支持的 Android ABI: %s", abi)
	}
	system := map[string]bool{
		"libc.so": true, "libm.so": true, "libdl.so": true, "liblog.so": true,
		"libandroid.so": true, "libjnigraphics.so": true, "libz.so": true,
		"libEGL.so": true, "libGLESv2.so": true, "libGLESv3.so": true,
		"libOpenSLES.so": true, "libaaudio.so": true, "libmediandk.so": true,
		"libnativewindow.so": true, "libvulkan.so": true, "libbinder_ndk.so": true, "libsync.so": true,
	}
	byName := map[string]string{}
	for _, lib := range libraries {
		byName[filepath.Base(lib)] = lib
	}
	visited := map[string]bool{}
	exports := map[string]bool{}
	required := map[string]string{}
	var visit func(string) error
	visit = func(path string) error {
		if visited[path] {
			return nil
		}
		visited[path] = true
		f, err := elf.Open(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		defer f.Close()
		if f.Machine != machine {
			return fmt.Errorf("%s 的 ELF 架构是 %s，目标为 %s", path, f.Machine, abi)
		}
		symbols, err := f.DynamicSymbols()
		if err != nil && err != elf.ErrNoSymbols {
			return err
		}
		for _, sym := range symbols {
			if sym.Section != elf.SHN_UNDEF && (elf.ST_BIND(sym.Info) == elf.STB_GLOBAL || elf.ST_BIND(sym.Info) == elf.STB_WEAK) {
				exports[sym.Name] = true
			}
			if sym.Section == elf.SHN_UNDEF && elf.ST_BIND(sym.Info) == elf.STB_GLOBAL &&
				(strings.HasPrefix(sym.Name, "ppocr_") || strings.HasPrefix(sym.Name, "yolo_")) {
				required[sym.Name] = path
			}
		}
		deps, err := f.ImportedLibraries()
		if err != nil {
			return err
		}
		for _, dep := range deps {
			if lib := byName[dep]; lib != "" {
				if err := visit(lib); err != nil {
					return err
				}
				continue
			}
			if !system[dep] {
				return fmt.Errorf("%s 缺少原生依赖 %s", filepath.Base(path), dep)
			}
		}
		return nil
	}
	if err := visit(binary); err != nil {
		return err
	}
	var missing []string
	for name, file := range required {
		if !exports[name] {
			missing = append(missing, fmt.Sprintf("%s: %s", filepath.Base(file), name))
		}
	}
	sort.Strings(missing)
	if len(missing) != 0 {
		return fmt.Errorf("原生库缺少符号: %s", strings.Join(missing, ", "))
	}
	for _, lib := range libraries {
		if err := visit(lib); err != nil {
			return err
		}
	}
	return nil
}

func deployBundle(e env, o buildOpts, dev, name string, files []resourceFile) error {
	sort.Slice(files, func(i, j int) bool { return files[i].relative < files[j].relative })
	manifest, err := os.CreateTemp("", "agov-bundle-*.sha256")
	if err != nil {
		return err
	}
	defer os.Remove(manifest.Name())
	for _, file := range files {
		if strings.ContainsAny(file.relative, "\\\r\n") {
			manifest.Close()
			return fmt.Errorf("无法校验文件名 %q", file.relative)
		}
		src, err := os.Open(file.local)
		if err != nil {
			manifest.Close()
			return err
		}
		hash := sha256.New()
		_, err = io.Copy(hash, src)
		src.Close()
		if err != nil {
			manifest.Close()
			return err
		}
		if _, err = fmt.Fprintf(manifest, "%x  %s\n", hash.Sum(nil), file.relative); err != nil {
			manifest.Close()
			return err
		}
	}
	if err := manifest.Close(); err != nil {
		return err
	}
	suffix := fmt.Sprintf("-%d-%d", os.Getpid(), time.Now().UnixNano())
	staged, previous, lock := dev+".stage"+suffix, dev+".previous"+suffix, dev+".deploy-lock"
	adb := func(args ...string) error { return stream(backgroundCommand(e.adb, o.adbArgs(args...)...)) }
	q := shellQuote
	if err := adb("shell", "mkdir "+q(staged)+" && mkdir "+q(staged+"/libs")+" "+q(staged+"/resources")); err != nil {
		return err
	}
	defer adb("shell", "rm -rf "+q(staged))
	if err := syncResources(files, staged, adb); err != nil {
		return err
	}
	if err := adb("push", manifest.Name(), staged+"/.agov-bundle.sha256"); err != nil {
		return err
	}
	if err := adb("shell", "cd "+q(staged)+" && sha256sum -c .agov-bundle.sha256 && chmod 755 "+q("./"+name)); err != nil {
		return fmt.Errorf("校验设备暂存制品: %w", err)
	}
	script := "set -e; mkdir " + q(lock) + "; trap " + q("rmdir "+q(lock)) + " EXIT; (" + stopCommand(name) + "); "
	script += "if [ -e " + q(dev) + " ]; then mv " + q(dev) + " " + q(previous) + "; fi; "
	script += "if ! mv " + q(staged) + " " + q(dev) + "; then if [ -e " + q(previous) + " ]; then mv " + q(previous) + " " + q(dev) + "; fi; exit 1; fi"
	if err := adb("shell", script); err != nil {
		return fmt.Errorf("切换设备制品: %w", err)
	}
	fmt.Fprintln(progress, "== 部署完成:", dev)
	return nil
}
