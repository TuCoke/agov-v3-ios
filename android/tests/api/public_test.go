package api

import (
	"bufio"
	"bytes"
	"flag"
	"go/ast"
	"go/build"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var updateSignatures = flag.Bool("update-signatures", false, "record current differences in declared signatures")
var strict = flag.Bool("strict", false, "fail on every missing declaration and signature difference")

// Each reference method is a subtest. Known omissions are individually skipped;
// a removed implementation or stale omission entry fails the comparison.
func TestAndroidPublicNames(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	known := map[string]bool{}
	var differences []string
	f, err := os.Open(filepath.Join(root, "android", "examples", "v3-services", "ANDROID_API.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "|")
		if len(c) != 6 {
			continue
		}
		if _, err := strconv.Atoi(strings.TrimSpace(c[2])); err != nil {
			continue
		}
		pkg := strings.TrimSpace(c[1])
		for _, name := range strings.Split(c[4], ",") {
			name = strings.TrimSpace(name)
			if name != "" {
				known[pkg+"/"+name] = true
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	ref := filepath.Join(root, "third_party", "autogo-reference", "android", "sdk", "AutoGo")
	// Retain the legacy coverage, with public declarations from the 2.0.5 Android SDK.
	overrides, err := os.ReadFile("autogo-2.0.5-signatures.tsv")
	if err != nil {
		t.Fatal(err)
	}
	declarations := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(overrides)), "\n") {
		path, signature, ok := strings.Cut(strings.TrimSpace(line), "\t")
		pkg, name, qualified := strings.Cut(path, "/")
		if !ok || !qualified || signature == "" {
			t.Fatalf("invalid reference declaration: %q", line)
		}
		if declarations[pkg] == nil {
			declarations[pkg] = map[string]string{}
		}
		declarations[pkg][name] = signature
	}
	dirs, err := os.ReadDir(ref)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		pkg := dir.Name()
		t.Run(pkg, func(t *testing.T) {
			reference := symbols(t, filepath.Join(ref, pkg))
			for name, sig := range declarations[pkg] {
				reference[name] = sig
			}
			actual := symbols(t, filepath.Join(root, "android", "sdk", pkg))
			for name := range reference {
				t.Run(name, func(t *testing.T) {
					key := pkg + "/" + name
					if known[key] {
						if actual[name] != "" {
							t.Errorf("implemented; update compatibility inventory: %s", key)
						} else {
							if *strict {
								t.Fatal("missing reference API", key)
							}
							t.Skip("documented missing API")
						}
						return
					}
					if actual[name] == "" {
						t.Fatal("missing Android ARM64 declaration:", key)
					}
					if actual[name] != reference[name] {
						differences = append(differences, key+"\t"+reference[name]+"\t"+actual[name])
						if *strict {
							t.Fatalf("reference %s; SDK %s", reference[name], actual[name])
						}
						t.Skip("different declaration; see signature-gaps.tsv")
					}
				})
			}
		})
	}
	sort.Strings(differences)
	report := strings.Join(append([]string{"API\treference declaration\tv3 declaration"}, differences...), "\n") + "\n"
	const path = "signature-gaps.tsv"
	if *updateSignatures {
		if err := os.WriteFile(path, []byte(report), 0644); err != nil {
			t.Fatal(err)
		}
	} else {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.ReplaceAll(string(b), "\r\n", "\n") != report {
			t.Fatal("signature differences changed; review with -update-signatures")
		}
	}
	t.Logf("%d declared signature differences", len(differences))
}
func symbols(t *testing.T, dir string) map[string]string {
	t.Helper()
	ctx := build.Default
	ctx.GOOS = "android"
	ctx.GOARCH = "arm64"
	ctx.CgoEnabled = true
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		n := f.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		ok, err := ctx.MatchFile(dir, n)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			continue
		}
		unit, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, n), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range unit.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			name := fn.Name.Name
			if fn.Recv != nil {
				r := fn.Recv.List[0].Type
				if ptr, ok := r.(*ast.StarExpr); ok {
					r = ptr.X
				}
				id, ok := r.(*ast.Ident)
				if !ok {
					t.Fatalf("unhandled receiver at %s/%s: %T", dir, n, r)
				}
				name = id.Name + "." + name
			}
			// Parameter names, including names inside callback types, are not part of a Go signature.
			ast.Inspect(fn.Type, func(n ast.Node) bool {
				ft, ok := n.(*ast.FuncType)
				if !ok {
					return true
				}
				for _, fields := range []*ast.FieldList{ft.Params, ft.Results} {
					if fields == nil {
						continue
					}
					var list []*ast.Field
					for _, f := range fields.List {
						for i := 0; i < max(1, len(f.Names)); i++ {
							list = append(list, &ast.Field{Type: f.Type})
						}
					}
					fields.List = list
				}
				return true
			})
			var buf bytes.Buffer
			if err := format.Node(&buf, token.NewFileSet(), fn.Type); err != nil {
				t.Fatal(err)
			}
			sig := buf.String()
			if fn.Recv != nil {
				if _, ptr := fn.Recv.List[0].Type.(*ast.StarExpr); ptr {
					sig = "(*) " + sig
				} else {
					sig = "(value) " + sig
				}
			}
			out[name] = sig
		}
	}
	return out
}
