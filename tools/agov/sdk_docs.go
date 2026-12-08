package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func generateSDKDocs(root, output string) error {
	type method struct {
		Name    string `json:"name"`
		Sig     string `json:"sig"`
		Doc     string `json:"doc"`
		Summary string `json:"summary"`
	}
	type pkg struct {
		Name    string   `json:"name"`
		Doc     string   `json:"doc"`
		Methods []method `json:"methods"`
	}
	packages := map[string]*pkg{}
	seen := map[string]bool{}
	for _, platform := range []string{"android", "ios"} {
		base := filepath.Join(root, platform, "ide-sdk")
		dirs, e := os.ReadDir(base)
		if e != nil {
			return e
		}
		for _, dir := range dirs {
			if !dir.IsDir() || dir.Name() == "internal" || dir.Name() == "core" {
				continue
			}
			entries, e := os.ReadDir(filepath.Join(base, dir.Name()))
			if e != nil {
				return e
			}
			for _, entry := range entries {
				if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
					continue
				}
				fs := token.NewFileSet()
				file, e := parser.ParseFile(fs, filepath.Join(base, dir.Name(), entry.Name()), nil, parser.ParseComments)
				if e != nil {
					return e
				}
				p := packages[dir.Name()]
				if p == nil {
					p = &pkg{Name: dir.Name(), Methods: []method{}}
					packages[dir.Name()] = p
				}
				if file.Doc != nil && p.Doc == "" {
					p.Doc = file.Doc.Text()
				}
				for _, decl := range file.Decls {
					fn, ok := decl.(*ast.FuncDecl)
					if !ok || !ast.IsExported(fn.Name.Name) {
						continue
					}
					copy := *fn
					copy.Body = nil
					copy.Doc = nil
					var b bytes.Buffer
					if e = printer.Fprint(&b, fs, &copy); e != nil {
						return e
					}
					sig := b.String()
					key := platform + "/" + p.Name + "/" + sig
					if seen[key] {
						continue
					}
					seen[key] = true
					doc := ""
					if fn.Doc != nil {
						doc = fn.Doc.Text()
					}
					p.Methods = append(p.Methods, method{Name: fn.Name.Name, Sig: sig, Doc: "[" + platform + "] " + doc, Summary: "[" + platform + "] " + strings.Split(strings.TrimSpace(doc), "\n")[0]})
				}
			}
		}
	}
	result := struct {
		Packages []*pkg `json:"packages"`
		Source   string `json:"source"`
	}{Source: "v3 android/ide-sdk + ios/ide-sdk"}
	for _, p := range packages {
		sort.SliceStable(p.Methods, func(i, j int) bool { return p.Methods[i].Name < p.Methods[j].Name })
		result.Packages = append(result.Packages, p)
	}
	sort.Slice(result.Packages, func(i, j int) bool { return result.Packages[i].Name < result.Packages[j].Name })
	data, e := json.MarshalIndent(result, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(output, append(data, '\n'), 0644)
}
