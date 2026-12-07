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
	skip := map[string]bool{".git": true, "build": true, "sdk": true, ".agov-ios-session.json": true}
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
	remove, err := iosEntryWrapper(stage)
	if err != nil {
		return err
	}
	defer remove()
	if err = compileIOSProject(root, chain, stage, options); err != nil {
		return err
	}
	if err = copyTree(filepath.Join(stage, "build", "ios"), filepath.Join(project, "build", "ios"), nil); err != nil {
		return err
	}
	ipa, err := os.ReadFile(filepath.Join(stage, "build", "ios", "AGScript-unsigned.ipa"))
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(project, "build", "app-release.ipa"), ipa, 0644); err != nil {
		return err
	}
	source := filepath.Join(stage, "build", "ios", "Payload", "AGScript.app", "AGScript")
	payload, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(project, "build", "ios", "script"), payload, 0755)
}

func iosEntryWrapper(project string) (func(), error) {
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
	file, err := os.CreateTemp(project, "agov_entry_*_ios.go")
	if err != nil {
		return nil, err
	}
	path := file.Name()
	remove := func() { _ = os.Remove(path) }
	_, err = file.WriteString("//go:build ios && cgo\n\npackage main\n\nimport \"C\"\n\n//export AGOVRun\nfunc AGOVRun() { main() }\n")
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
