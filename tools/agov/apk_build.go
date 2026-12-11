package main

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// parseApkTarget parses `-t apk` or `-t apk[arm64-v8a,x86_64,x86]`.
func parseApkTarget(target string) (abis []string, isApk bool, err error) {
	t := strings.TrimSpace(target)
	if strings.EqualFold(t, "apk") {
		return []string{"arm64-v8a"}, true, nil
	}
	lower := strings.ToLower(t)
	if !strings.HasPrefix(lower, "apk[") || !strings.HasSuffix(t, "]") {
		return nil, false, nil
	}
	inner := strings.TrimSpace(t[4 : len(t)-1])
	if inner == "" {
		return nil, true, fmt.Errorf("empty ABI list in target %q", target)
	}
	seen := map[string]bool{}
	for _, raw := range strings.Split(inner, ",") {
		abi := strings.TrimSpace(raw)
		if abi == "" {
			continue
		}
		if _, _, specErr := androidTargetSpec(abi); specErr != nil {
			return nil, true, specErr
		}
		if !seen[abi] {
			seen[abi] = true
			abis = append(abis, abi)
		}
	}
	if len(abis) == 0 {
		return nil, true, fmt.Errorf("no valid ABIs in target %q", target)
	}
	return abis, true, nil
}

// collectUsedSharedLibs inspects ELF DT_NEEDED recursively starting from binaryPath
// and returns the subset of available .so filenames in libsDir that are actually needed.
func collectUsedSharedLibs(binaryPath, libsDir string) ([]string, error) {
	available := map[string]string{}
	entries, err := os.ReadDir(libsDir)
	if err != nil {
		return nil, err
	}
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".so") {
			available[ent.Name()] = filepath.Join(libsDir, ent.Name())
		}
	}

	needed := map[string]bool{}
	queue := []string{binaryPath}
	visited := map[string]bool{binaryPath: true}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		f, err := elf.Open(cur)
		if err != nil {
			continue
		}
		libs, _ := f.ImportedLibraries()
		_ = f.Close()
		for _, lib := range libs {
			if path, ok := available[lib]; ok {
				needed[lib] = true
				if !visited[path] {
					visited[path] = true
					queue = append(queue, path)
				}
			}
		}
	}

	// Always keep libc++_shared.so if any C++ library is included and it exists.
	if len(needed) > 0 {
		if _, ok := available["libc++_shared.so"]; ok {
			needed["libc++_shared.so"] = true
		}
	}

	out := make([]string, 0, len(needed))
	for name := range needed {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

// repackageApk injects compiled per-ABI script binaries, pruned shared libs,
// agov.toml, agov.rc, and webui/ into a template host APK with 4-byte alignment
// for uncompressed entries.
func repackageApk(shellApk, outApk, projDir string, cfg ProjectConfig, abiBinaries map[string]string, abiLibs map[string][]string) error {
	zr, err := zip.OpenReader(shellApk)
	if err != nil {
		return fmt.Errorf("open apk shell %q: %w", shellApk, err)
	}
	defer zr.Close()

	if err := os.MkdirAll(filepath.Dir(outApk), 0755); err != nil {
		return err
	}
	tmpApk := outApk + ".unsigned.tmp"
	outFile, err := os.Create(tmpApk)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(outFile)

	written := map[string]bool{}
	addStoredOrDeflated := func(name string, data []byte, store bool) error {
		if written[name] {
			return nil
		}
		written[name] = true
		hdr := &zip.FileHeader{Name: name}
		if store {
			hdr.Method = zip.Store
		} else {
			hdr.Method = zip.Deflate
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}

	// 1. Copy template APK entries, stripping old META-INF signatures so v1/v2 signing stays clean.
	for _, f := range zr.File {
		upper := strings.ToUpper(f.Name)
		if strings.HasPrefix(upper, "META-INF/") && (strings.HasSuffix(upper, ".SF") || strings.HasSuffix(upper, ".RSA") || strings.HasSuffix(upper, ".DSA") || strings.HasSuffix(upper, ".EC") || upper == "META-INF/MANIFEST.MF") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		data, readErr := io.ReadAll(rc)
		_ = rc.Close()
		if readErr != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return readErr
		}
		if f.Name == "AndroidManifest.xml" {
			data = patchBinaryManifestStrings(data, cfg)
		}
		store := f.Method == zip.Store || strings.HasSuffix(f.Name, ".so") || strings.HasSuffix(f.Name, ".arsc")
		if err := addStoredOrDeflated(f.Name, data, store); err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
	}

	// 2. Inject compiled script binaries & required shared libraries per ABI.
	for abi, binPath := range abiBinaries {
		raw, err := os.ReadFile(binPath)
		if err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		if err := addStoredOrDeflated("lib/"+abi+"/libagov_script.so", raw, true); err != nil {
			_ = zw.Close()
			_ = outFile.Close()
			return err
		}
		for _, libPath := range abiLibs[abi] {
			libRaw, err := os.ReadFile(libPath)
			if err != nil {
				continue
			}
			if err := addStoredOrDeflated("lib/"+abi+"/"+filepath.Base(libPath), libRaw, true); err != nil {
				_ = zw.Close()
				_ = outFile.Close()
				return err
			}
		}
	}

	// 3. Inject agov.toml, agov.rc, and webui/ assets.
	if tomlRaw, err := os.ReadFile(configPathForProject(projDir)); err == nil {
		_ = addStoredOrDeflated("assets/agov.toml", tomlRaw, false)
	}
	if rcRaw, err := os.ReadFile(filepath.Join(projDir, "resources", "agov.rc")); err == nil {
		_ = addStoredOrDeflated("assets/agov.rc", rcRaw, true)
	}
	webuiDir := filepath.Join(projDir, "webui")
	if dirExists(webuiDir) {
		_ = filepath.WalkDir(webuiDir, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			rel, err := filepath.Rel(webuiDir, p)
			if err != nil {
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return nil
			}
			return addStoredOrDeflated("assets/webui/"+filepath.ToSlash(rel), raw, false)
		})
	}

	if err := zw.Close(); err != nil {
		_ = outFile.Close()
		return err
	}
	if err := outFile.Close(); err != nil {
		return err
	}

	// 4. Run zipalign + apksigner when available in Android SDK build-tools; otherwise move aligned archive.
	alignedApk := outApk + ".aligned.tmp"
	if zipalign, err := exec.LookPath("zipalign"); err == nil {
		if err := exec.Command(zipalign, "-f", "-p", "4", tmpApk, alignedApk).Run(); err == nil {
			_ = os.Remove(tmpApk)
			tmpApk = alignedApk
		}
	}
	if apksigner, err := exec.LookPath("apksigner"); err == nil {
		ks := os.Getenv("AGOV_KEYSTORE")
		ksPass := os.Getenv("AGOV_KEYSTORE_PASS")
		if ks != "" && fileExists(ks) {
			cmd := exec.Command(apksigner, "sign", "--ks", ks, "--ks-pass", "pass:"+ksPass, "--out", outApk, tmpApk)
			if err := cmd.Run(); err == nil {
				_ = os.Remove(tmpApk)
				return nil
			}
		}
	}
	return os.Rename(tmpApk, outApk)
}

// patchBinaryManifestStrings replaces exact-length UTF-16LE / UTF-8 placeholder markers
// inside a compiled AndroidManifest.xml without corrupting chunk offsets.
func patchBinaryManifestStrings(data []byte, cfg ProjectConfig) []byte {
	out := append([]byte(nil), data...)
	if cfg.AppName != "" && len(cfg.AppName) == len("AGHost") {
		out = bytes.ReplaceAll(out, []byte("AGHost"), []byte(cfg.AppName))
	}
	return out
}

func cmdBuildApk(e env, o buildOpts, abis []string) (string, error) {
	cfg, err := loadProjectConfig(o.proj, "android")
	if err != nil {
		return "", err
	}
	shellApk := o.apkShell
	if shellApk == "" {
		candidates := []string{
			filepath.Join(e.repo, "resources", "apk-host.apk"),
			filepath.Join(e.repo, "android", "apk-host", "app", "build", "outputs", "apk", "release", "app-release-unsigned.apk"),
		}
		for _, c := range candidates {
			if fileExists(c) {
				shellApk = c
				break
			}
		}
	}
	if shellApk == "" || !fileExists(shellApk) {
		return "", fmt.Errorf("APK host shell not found; build android/apk-host first or pass -apk-shell <path>")
	}

	abiBins := map[string]string{}
	abiLibs := map[string][]string{}
	for _, abi := range abis {
		sub := o
		sub.abi = abi
		bin, err := buildWith(e, sub)
		if err != nil {
			return "", fmt.Errorf("build %s for apk: %w", abi, err)
		}
		abiBins[abi] = bin
		libsDir, lerr := resolveLibs(e, o.proj, abi)
		if lerr == nil && dirExists(libsDir) {
			if o.onlyUsedSo {
				used, uerr := collectUsedSharedLibs(bin, libsDir)
				if uerr == nil {
					for _, name := range used {
						abiLibs[abi] = append(abiLibs[abi], filepath.Join(libsDir, name))
					}
					continue
				}
			}
			if ents, rerr := os.ReadDir(libsDir); rerr == nil {
				for _, ent := range ents {
					if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".so") && ent.Name() != "libgoeval.so" {
						abiLibs[abi] = append(abiLibs[abi], filepath.Join(libsDir, ent.Name()))
					}
				}
			}
		}
	}
	outApk := filepath.Join(o.proj, "build", filepath.Base(o.proj)+".apk")
	if err := repackageApk(shellApk, outApk, o.proj, cfg, abiBins, abiLibs); err != nil {
		return "", err
	}
	fmt.Fprintln(progress, "== apk:", outApk)
	return outApk, nil
}
