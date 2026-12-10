package main

import (
	"crypto/sha256"
	"debug/elf"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func androidBuildStage(project, root string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	project, _ = filepath.Abs(project)
	root, _ = filepath.Abs(root)
	if runtime.GOOS == "windows" {
		project = strings.ToLower(project)
	}
	key := sha256.Sum256([]byte(project + "\x00" + root))
	stage := filepath.Join(cache, "agov", "android-build", fmt.Sprintf("%x", key[:12]))
	return stage, os.MkdirAll(stage, 0755)
}

func javaArgs(path string, args []string) error {
	var lines []string
	for _, arg := range args {
		lines = append(lines, strconv.Quote(arg))
	}
	return writeBuildText(path, strings.Join(lines, "\n")+"\n")
}

func writeBuildText(path, text string) error {
	if data, err := os.ReadFile(path); err == nil && string(data) == text {
		return nil
	}
	return os.WriteFile(path, []byte(text), 0644)
}

func compileAndroidDex(root, stage, jdk, androidJar, d8 string) error {
	java := filepath.Join(jdk, "bin", "java"+exeSuffix())
	javac := filepath.Join(jdk, "bin", "javac"+exeSuffix())
	sources, err := sourceFiles(filepath.Join(root, "android", "java"), ".java")
	if err != nil {
		return err
	}
	var stubSources []string
	if stubsDir := filepath.Join(root, "android", "java-stubs"); dirExists(stubsDir) {
		stubSources, err = sourceFiles(stubsDir, ".java")
		if err != nil {
			return err
		}
	}
	self, _ := os.Executable()
	files := append([]string{self, androidJar, d8, filepath.Join(jdk, "release")}, stubSources...)
	files = append(files, sources...)
	key, err := fingerprintFiles(files)
	if err != nil {
		return err
	}
	for _, name := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "JDK_JAVAC_OPTIONS", "_JAVA_OPTIONS"} {
		key += "\n" + name + "=" + os.Getenv(name)
	}
	if old, e := os.ReadFile(filepath.Join(stage, "dex.key")); e == nil && string(old) == key && fileExists(filepath.Join(stage, "classes.dex")) {
		return nil
	}
	tmp, err := os.MkdirTemp(stage, "dex-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	classpath := androidJar
	if len(stubSources) > 0 {
		stubsOut := filepath.Join(tmp, "stubs")
		if err = os.MkdirAll(stubsOut, 0755); err != nil {
			return err
		}
		stubArgs := append([]string{"--release", "8", "-encoding", "UTF-8", "-classpath", androidJar, "-d", stubsOut}, stubSources...)
		stubArgsFile := filepath.Join(tmp, "stubs.args")
		if err = javaArgs(stubArgsFile, stubArgs); err != nil {
			return err
		}
		if _, err = buildOutput("", nil, javac, "@"+stubArgsFile); err != nil {
			return err
		}
		classpath = stubsOut + string(os.PathListSeparator) + classpath
	}
	classes := filepath.Join(tmp, "classes")
	if err = os.MkdirAll(classes, 0755); err != nil {
		return err
	}
	args := append([]string{"--release", "8", "-encoding", "UTF-8", "-classpath", classpath, "-d", classes}, sources...)
	file := filepath.Join(tmp, "javac.args")
	if err = javaArgs(file, args); err != nil {
		return err
	}
	if _, err = buildOutput("", nil, javac, "@"+file); err != nil {
		return err
	}
	classFiles, err := sourceFiles(classes, ".class")
	if err != nil {
		return err
	}
	args = append([]string{"-cp", d8, "com.android.tools.r8.D8", "--min-api", "25", "--lib", androidJar, "--output", tmp}, classFiles...)
	file = filepath.Join(tmp, "d8.args")
	if err = javaArgs(file, args); err != nil {
		return err
	}
	if _, err = buildOutput("", nil, java, "@"+file); err != nil {
		return err
	}
	if err = copyBuildFile(filepath.Join(tmp, "classes.dex"), filepath.Join(stage, "classes.dex")); err != nil {
		return err
	}
	return writeBuildText(filepath.Join(stage, "dex.key"), key)
}

func buildAndroidNative(e env, o buildOpts, root, output, libs string) error {
	stage, err := androidBuildStage(o.proj, root)
	if err != nil {
		return err
	}
	unlock, err := buildLock(filepath.Join(stage, "build.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	if err = compileAndroidDex(root, stage, filepath.Join(root, "jdk"), filepath.Join(root, "jars", "android.jar"), filepath.Join(root, "jars", "d8.jar")); err != nil {
		return err
	}
	bin := filepath.Join(e.ndk, "toolchains", "llvm", "prebuilt", nativeHostTag(), "bin")
	clang := filepath.Join(bin, "clang"+exeSuffix())
	clangxx := filepath.Join(bin, "clang++"+exeSuffix())
	for _, path := range []string{clang, clangxx} {
		if !fileExists(path) {
			return fmt.Errorf("missing Android compiler: %s", path)
		}
	}
	work := filepath.Join(stage, "go.work")
	version, err := buildOutput("", nil, e.goBin, "env", "GOVERSION")
	if err != nil {
		return err
	}
	sdk := filepath.Join(root, "android", "sdk")
	config := "go " + strings.TrimPrefix(strings.TrimSpace(string(version)), "go") + "\nuse " + strconv.Quote(o.proj) + "\nreplace gomaton.dev/sdk => " + strconv.Quote(sdk) + "\n"
	if err = writeBuildText(work, config); err != nil {
		return err
	}
	goarch, clangTarget, err := androidTargetSpec(o.abi)
	if err != nil {
		return err
	}
	environment := buildEnvironment(os.Environ(), map[string]string{
		"GOOS":        "android",
		"GOARCH":      goarch,
		"CGO_ENABLED": "1",
		"GOWORK":      work,
		"CC":          strconv.Quote(filepath.ToSlash(clang)) + " --target=" + clangTarget,
		"CXX":         strconv.Quote(filepath.ToSlash(clangxx)) + " --target=" + clangTarget,
		"CGO_CFLAGS":  strconv.Quote("-I" + filepath.ToSlash(filepath.Join(sdk, "core"))),
		"CGO_LDFLAGS": strconv.Quote("-L" + filepath.ToSlash(libs)),
	})
	entry := filepath.Join(o.proj, "agov_generated_entry.go")
	jniFile := filepath.Join(o.proj, "agov_generated_jni.c")
	showUIFile := filepath.Join(o.proj, "agov_generated_showui.go")
	if fileExists(entry) {
		return fmt.Errorf("reserved build entry already exists: %s", entry)
	}
	replacements := map[string]string{
		entry:   filepath.Join(root, "android", "export_.go"),
		jniFile: filepath.Join(root, "android", "jni_.c"),
	}
	noopShowUI := filepath.Join(stage, "showui_noop.go")
	if err = writeBuildText(noopShowUI, "package main\nfunc _showUi() {}\n"); err != nil {
		return err
	}
	if fileExists(filepath.Join(o.proj, "webui", "controls.go")) && fileExists(filepath.Join(root, "android", "showui_.go")) {
		replacements[showUIFile] = filepath.Join(root, "android", "showui_.go")
	} else {
		replacements[showUIFile] = noopShowUI
	}
	if archive := filepath.Join(o.proj, "resources", "agov.rc"); fileExists(archive) {
		replacements[filepath.Join(sdk, "resource", "autogo.rc")] = archive
	}
	if o.debug {
		raw, err := buildOutput(o.proj, environment, e.goBin, "list", "-json", ".")
		if err != nil {
			return err
		}
		var listed struct{ GoFiles, CgoFiles []string }
		if err = json.Unmarshal(raw, &listed); err != nil {
			return err
		}
		self, _ := os.Executable()
		args := append([]string{"debug-overlay", o.proj, stage}, append(listed.GoFiles, listed.CgoFiles...)...)
		raw, err = buildOutput(o.proj, environment, self, args...)
		if err != nil {
			return err
		}
		var overlay map[string]string
		if err = json.Unmarshal(raw, &overlay); err != nil {
			return err
		}
		for name, path := range overlay {
			replacements[name] = path
		}
	}
	raw, _ := json.Marshal(map[string]any{"Replace": replacements})
	overlay := filepath.Join(stage, "overlay.json")
	if err = writeBuildText(overlay, string(raw)); err != nil {
		return err
	}
	resolved, err := buildOutput(o.proj, environment, e.goBin, "list", "-m", "-f", "{{.Dir}}", "gomaton.dev/sdk")
	if err != nil {
		return err
	}
	actual := filepath.Clean(strings.TrimSpace(string(resolved)))
	expected := filepath.Clean(sdk)
	if actual != expected && !(runtime.GOOS == "windows" && strings.EqualFold(actual, expected)) {
		return fmt.Errorf("unexpected SDK module: %s", actual)
	}
	library := filepath.Join(stage, "script.so")
	if _, err = buildOutput(o.proj, environment, e.goBin, "build", "-trimpath", "-overlay", overlay, "-buildmode=c-shared", "-o", library, "."); err != nil {
		return err
	}
	native := filepath.Join(stage, "native")
	if err = os.MkdirAll(native, 0755); err != nil {
		return err
	}
	preview := filepath.Join(native, "libpreview.so")
	if _, err = buildOutput("", nil, clangxx, "--target=aarch64-linux-android28", "-std=c++17", "-O2", "-shared", "-fPIC", "-static-libstdc++", "-Wl,-z,defs", "-I", filepath.Join(sdk, "imgui"), "-I", filepath.Join(sdk, "imgui", "includes"), filepath.Join(root, "android", "native", "preview", "window.cpp"), "-ldl", "-lGLESv1_CM", "-o", preview); err != nil {
		return err
	}
	selected := map[string]bool{"libpreview.so": true}
	pending := []string{library}
	for len(pending) > 0 {
		file := pending[0]
		pending = pending[1:]
		binary, err := elf.Open(file)
		if err != nil {
			return err
		}
		dependencies, err := binary.ImportedLibraries()
		binary.Close()
		if err != nil {
			return err
		}
		for _, name := range dependencies {
			source := filepath.Join(libs, name)
			if selected[name] || !fileExists(source) {
				continue
			}
			target := filepath.Join(native, name)
			if err = copyBuildFile(source, target); err != nil {
				return err
			}
			selected[name] = true
			pending = append(pending, target)
		}
	}
	files, err := os.ReadDir(native)
	if err != nil {
		return err
	}
	for _, file := range files {
		if !file.IsDir() && !selected[file.Name()] {
			if err = os.Remove(filepath.Join(native, file.Name())); err != nil {
				return err
			}
		}
	}
	if err = copyBuildFile(filepath.Join(root, "android", "Release", "launcher.go"), filepath.Join(stage, "launcher.go")); err != nil {
		return err
	}
	launcherEnv := buildEnvironment(environment, map[string]string{"GOWORK": "off", "CGO_ENABLED": "0"})
	if _, err = buildOutput(stage, launcherEnv, e.goBin, "build", "-trimpath", "-o", filepath.Join(stage, "script"), "launcher.go"); err != nil {
		return err
	}
	return copyBuildFile(filepath.Join(stage, "script"), output)
}
