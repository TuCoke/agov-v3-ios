// List the callable public surface of the twenty top-level iOS SDK packages.
package main

import (
	"encoding/csv"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func receiver(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiver(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return receiver(t.X)
	case *ast.IndexListExpr:
		return receiver(t.X)
	}
	return ""
}

func main() {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = "ios", "arm64", true
	out := csv.NewWriter(os.Stdout)
	if err := out.Write([]string{"package", "file", "line", "api"}); err != nil {
		panic(err)
	}
	packages := "apkctl app console device dotocr files https hud images ime imgui motion opencv ppocr storages system uiacc utils vdisplay yolo"
	if len(os.Args) > 2 && os.Args[2] == "all" {
		var names []string
		err := filepath.WalkDir(os.Args[1], func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				return nil
			}
			if d.Name() == "internal" || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			rel, err := filepath.Rel(os.Args[1], path)
			if err == nil && rel != "." {
				names = append(names, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			panic(err)
		}
		packages = strings.Join(names, " ")
	}
	for _, pkg := range strings.Fields(packages) {
		dir := filepath.Join(os.Args[1], pkg)
		files, err := os.ReadDir(dir)
		if err != nil {
			panic(err)
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
				continue
			}
			included, err := ctx.MatchFile(dir, f.Name())
			if err != nil {
				panic(err)
			}
			if !included {
				continue
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, filepath.Join(dir, f.Name()), nil, 0)
			if err != nil {
				panic(err)
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || !fn.Name.IsExported() {
					continue
				}
				name := fn.Name.Name
				if fn.Recv != nil {
					r := receiver(fn.Recv.List[0].Type)
					if !ast.IsExported(r) {
						continue
					}
					name = r + "." + name
				}
				err = out.Write([]string{pkg, fmt.Sprintf("gomaton.dev/sdk/%s/%s", pkg, f.Name()), strconv.Itoa(fs.Position(fn.Pos()).Line), name})
				if err != nil {
					panic(err)
				}
			}
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		panic(err)
	}
}
