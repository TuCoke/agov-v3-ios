package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func initNativeIOS() error {
	if fileExists("main.go") {
		return fmt.Errorf("main.go already exists")
	}
	for _, dir := range []string{"resources", "resources/META-INF", ".openidea"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	for path, content := range map[string]string{
		"go.mod":     "module script.local/ios\n\ngo 1.25.0\n",
		"main.go":    "package main\n\nimport (\n\"fmt\"\n\"gomaton.dev/sdk/utils\"\n)\nfunc main(){fmt.Println(\"AutoAgent iOS\");utils.Sleep(500)}\n",
		".gitignore": "build/\n.agov-ios-build-*/\n.agov-ios-session.json\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

// The build uses the real SDK through iosCompilerModule; project/sdk remains
// the declarations used by the editor. No AutoGo executable participates.
func buildNativeIOS(root, chain string) error {
	return buildNativeIOSOptions(root, chain, nil)
}

func buildNativeIOSOptions(root, chain string, options *iosBuildOptions) error {
	return buildNativeIOSMode(root, chain, options, false)
}

// Interactive runs need a signed executable bundle, not an installable IPA.
func buildNativeIOSForRun(root, chain string) error {
	return buildNativeIOSMode(root, chain, nil, true)
}

func buildNativeIOSMode(root, chain string, options *iosBuildOptions, runOnly bool) error {
	project, err := os.Getwd()
	if err != nil {
		return err
	}
	cleanup, err := iosCompilerModule(root)
	if err != nil {
		return err
	}
	defer cleanup()
	stage, err := os.MkdirTemp(project, ".agov-ios-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	skip := map[string]bool{".git": true, ".openidea": true, "build": true, "sdk": true, ".agov-ios-session.json": true}
	entries, err := os.ReadDir(project)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".agov-ios-build-") {
			skip[entry.Name()] = true
		}
	}
	if err = copyTree(project, stage, skip); err != nil {
		return err
	}
	if err = embedIOSProjectResources(stage); err != nil {
		return err
	}
	if os.Getenv("AGOV_IOS_DEBUG") == "1" {
		if err = instrumentIOSDebug(project, stage); err != nil {
			return err
		}
	}
	remove, err := iosEntryWrapper(root, stage)
	if err != nil {
		return err
	}
	defer remove()
	host := iosHostOptions{FrontBoard: true, Probe: os.Getenv("AGOV_IOS_ACCEPTANCE") == "1", RunOnly: runOnly}
	if err = compileIOSNative(root, chain, stage, options, host, true); err != nil {
		return err
	}
	if runOnly {
		// Do not copy the large CGo archive and intermediate object files back
		// into the project for every click of Run.
		if err = publishIOSRunBundle(filepath.Join(stage, "build/ios/Payload/AGScript.app"), filepath.Join(project, "build/ios/Payload/AGScript.app")); err != nil {
			return err
		}
	} else {
		if err = copyTree(filepath.Join(stage, "build", "ios"), filepath.Join(project, "build", "ios"), nil); err != nil {
			return err
		}
	}
	if options != nil && options.Target == "deb" {
		if err = packageIOSDeb(filepath.Join(project, "build/ios/Payload/AGScript.app"), filepath.Join(project, "build/app-release.deb"), *options); err != nil {
			return err
		}
	}
	if !runOnly {
		if err = copyBuildFile(filepath.Join(stage, "build", "ios", "AGScript-unsigned.ipa"), filepath.Join(project, "build", "app-release.ipa")); err != nil {
			return err
		}
	}
	source := filepath.Join(stage, "build", "ios", "Payload", "AGScript.app", "AGScript")
	return copyBuildFile(source, filepath.Join(project, "build", "ios", "script"))
}

// Replace the generated bundle as a unit: removed project resources must not
// survive in the previously published bundle. Preserve it if publishing fails.
func publishIOSRunBundle(source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(target), ".agov-publish-")
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(stage)
		}
	}()
	next, old := filepath.Join(stage, "next"), filepath.Join(stage, "old")
	if err = copyTree(source, next, nil); err != nil {
		return err
	}
	if _, err = os.Stat(target); err == nil {
		if err = os.Rename(target, old); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.Rename(next, target); err != nil {
		if dirExists(old) {
			if restore := os.Rename(old, target); restore != nil {
				cleanup = false
				return fmt.Errorf("publish iOS bundle: %v; previous bundle preserved at %s: %w", err, old, restore)
			}
		}
		return err
	}
	return nil
}

func iosEntryWrapper(root, project string) (func(), error) {
	files, err := os.ReadDir(project)
	if err != nil {
		return nil, err
	}
	context := build.Default
	context.GOOS, context.GOARCH, context.CgoEnabled = "ios", "arm64", true
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		matches, e := context.MatchFile(project, file.Name())
		if e != nil {
			return nil, e
		}
		if !matches {
			continue
		}
		parsed, e := parser.ParseFile(token.NewFileSet(), filepath.Join(project, file.Name()), nil, 0)
		if e != nil {
			return nil, e
		}
		if parsed.Name.Name != "main" {
			continue
		}
		for _, decl := range parsed.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "AGOVRun" {
				return func() {}, nil
			}
		}
	}
	var created []string
	remove := func() {
		for _, p := range created {
			_ = os.Remove(p)
		}
	}
	// Copy embedded CA bundle (roots.pem) when present in SDK root.
	rootsSrc := filepath.Join(root, "ios", "roots.pem")
	rootsDst := filepath.Join(project, "roots.pem")
	hasRoots := false
	if fileExists(rootsSrc) && !fileExists(rootsDst) {
		if err = copyBuildFile(rootsSrc, rootsDst); err != nil {
			return nil, err
		}
		created = append(created, rootsDst)
		hasRoots = true
	} else if fileExists(rootsDst) {
		hasRoots = true
	}

	// A stable CGo basename avoids an unnecessary change on every run.
	path := filepath.Join(project, "agov_entry_bridge_ios.go")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		remove()
		return nil, err
	}
	created = append(created, path)

	var body string
	if hasRoots {
		body = `//go:build ios && cgo

package main

import "C"
import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"net/http"
	"os"
	"strings"
	"time"

	_ "gomaton.dev/sdk"
	"gomaton.dev/sdk/core/runtimeenv"
)

//go:embed roots.pem
var agovRootsPEM []byte

func agovEnableHTTPSFallback() {
	if cur := os.Getenv("GODEBUG"); cur == "" {
		_ = os.Setenv("GODEBUG", "x509usefallbackroots=1")
	} else if !strings.Contains(cur, "x509usefallbackroots=") {
		_ = os.Setenv("GODEBUG", cur+",x509usefallbackroots=1")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(agovRootsPEM) {
		return
	}
	func() {
		defer func() { _ = recover() }()
		x509.SetFallbackRoots(pool)
	}()
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		tr := dt.Clone()
		if tr.TLSClientConfig == nil {
			tr.TLSClientConfig = &tls.Config{}
		} else {
			tr.TLSClientConfig = tr.TLSClientConfig.Clone()
		}
		tr.TLSClientConfig.RootCAs = pool
		http.DefaultTransport = tr
	}
}

//export AGOVRun
func AGOVRun() {
	if len(os.Args) > 0 {
		_ = runtimeenv.Prepare(os.Args[0])
	}
	time.Local = time.FixedZone("CST", 8*3600)
	agovEnableHTTPSFallback()
	main()
}
`
	} else {
		body = `//go:build ios && cgo

package main

import "C"
import (
	"os"
	"time"

	_ "gomaton.dev/sdk"
	"gomaton.dev/sdk/core/runtimeenv"
)

//export AGOVRun
func AGOVRun() {
	if len(os.Args) > 0 {
		_ = runtimeenv.Prepare(os.Args[0])
	}
	time.Local = time.FixedZone("CST", 8*3600)
	main()
}
`
	}
	_, err = file.WriteString(body)
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		remove()
		return nil, err
	}
	return remove, nil
}
