// stubgen —— 从 sdk/(真身)剥出 stub/(给用户的纯 Go 空壳)。
//
// 规则:
//   - 遍历 sdk/ 下每个包目录(跳过 internal/);
//   - 首行 //agov:shared 的文件 = 纯 Go 真实现(类型/选择器链/工具函数),原样复制;
//   - 其余文件:保留 package 注释、类型/常量/变量声明;把每个函数体换成"返回零值";
//     然后按剩余代码实际引用重算 import(丢掉只在函数体里用到的 import,尤其 agent 包),
//     保证 stub 是零 C、零 agent 依赖的纯 Go。
//
// 用法: go run . -src ../../../../sdk/script -dst ../../../../sdk/stub
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const sharedMark = "//agov:shared"

func main() {
	src := flag.String("src", "../../../../sdk/script", "真身目录")
	dst := flag.String("dst", "../../../../sdk/stub", "空壳输出目录")
	check := flag.Bool("check", false, "只校验签名一致,不写盘")
	flag.Parse()

	pkgs, err := listPkgs(*src)
	must(err)
	total := 0
	expected := map[string]bool{}
	for _, pdir := range pkgs {
		files, _ := filepath.Glob(filepath.Join(pdir, "*.go"))
		rel, _ := filepath.Rel(*src, pdir)
		outDir := filepath.Join(*dst, rel)
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") || rel == "imgui" && filepath.Base(f) == "texture_fallback.go" {
				continue
			}
			code, err := stubFile(f)
			must(err)
			out := filepath.Join(outDir, filepath.Base(f))
			expected[filepath.Clean(out)] = true
			if *check {
				old, e := os.ReadFile(out)
				if e != nil || !bytes.Equal(normalize(old), normalize(code)) {
					fmt.Fprintf(os.Stderr, "stub 过期或缺失: %s(在 stubgen 模块运行 go run . 重新生成)\n", out)
					os.Exit(1)
				}
			} else {
				must(os.MkdirAll(outDir, 0o755))
				must(os.WriteFile(out, code, 0o644))
			}
			total++
		}
	}
	// 顶层 doc.go
	if b, err := os.ReadFile(filepath.Join(*src, "doc.go")); err == nil {
		out := filepath.Join(*dst, "doc.go")
		expected[filepath.Clean(out)] = true
		if *check {
			old, _ := os.ReadFile(out)
			if !bytes.Equal(normalize(old), normalize(b)) {
				fmt.Fprintln(os.Stderr, "stub/doc.go 过期")
				os.Exit(1)
			}
		} else {
			must(os.WriteFile(out, b, 0o644))
		}
	}
	if *check {
		must(filepath.WalkDir(*dst, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() && filepath.Ext(path) == ".go" && !expected[filepath.Clean(path)] {
				return fmt.Errorf("多余生成文件: %s", path)
			}
			return nil
		}))
		fmt.Printf("stubgen: 校验通过(%d 文件)\n", total)
	} else {
		writeGoMod(*dst)
		fmt.Printf("stubgen: 生成 %d 文件 → %s/\n", total, *dst)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stubgen:", err)
		os.Exit(1)
	}
}

// normalize 去掉行首空白差异,便于 -check 比对(gofmt 后其实已稳定,这里再保险一层)。
func normalize(b []byte) []byte { return bytes.TrimSpace(b) }

func listPkgs(root string) ([]string, error) {
	set := map[string]bool{}
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		dir := filepath.Dir(p)
		rel, _ := filepath.Rel(root, dir)
		if rel == "." || strings.HasPrefix(rel, "internal") {
			return nil // 顶层 doc.go 单独处理;internal 不进 stub
		}
		set[dir] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out []string
	for d := range set {
		out = append(out, d)
	}
	return out, nil
}

// stubFile 把一个真身文件变成空壳字节。
// Generated ImGui bindings expose distinct native handles in their signatures.
var imguiHandles = map[string]bool{}
var cHandle = regexp.MustCompile(`\bC\.([a-zA-Z_]\w*)`)

func stubFile(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// shared 文件原样(它本就是纯 Go,不含 agent/C)
	if bytes.HasPrefix(bytes.TrimSpace(b), []byte(sharedMark)) {
		return b, nil
	}
	fset := token.NewFileSet()
	binding := filepath.Base(filepath.Dir(path)) == "imgui" && bytes.Contains(b, []byte("//go:build android && cgo")) && filepath.Base(path) != "native_android.go" && filepath.Base(path) != "widgets_android.go"
	mode := parser.ParseComments
	if binding {
		mode = 0
	}
	af, err := parser.ParseFile(fset, path, b, mode)
	if err != nil {
		return nil, err
	}
	// 1) 收集非 import 声明:丢掉非导出函数(内部 helper,签名可能带 agent 类型,用户也用不到);
	//    导出函数把函数体换成零值返回;类型/常量/变量原样保留。
	var body []ast.Decl
	for _, d := range af.Decls {
		switch x := d.(type) {
		case *ast.GenDecl:
			if x.Tok == token.IMPORT || binding && x.Tok == token.VAR {
				continue
			}
			if binding && x.Tok == token.TYPE {
				var exported []ast.Spec
				for _, spec := range x.Specs {
					if spec.(*ast.TypeSpec).Name.Name != "inputTextInternalState" {
						exported = append(exported, spec)
					}
				}
				x.Specs = exported
				if len(exported) == 0 {
					continue
				}
			}
			body = append(body, x)
		case *ast.FuncDecl:
			if !x.Name.IsExported() {
				continue // 非导出 helper 不进 stub
			}
			if x.Body != nil {
				x.Body = zeroBody(x.Type.Results)
			}
			body = append(body, x)
		}
	}
	// 2) 重算 import:只看留下来的声明实际引用了哪些包(丢掉只在被删函数里用到的 import,尤其 agent 包)。
	af.Decls = body
	// GoCV exposes opaque native handles. The IDE-only module has no cgo
	// toolchain, so represent those pointer types with unsafe.Pointer.
	if af.Name.Name == "opencv" {
		ast.Inspect(af, func(n ast.Node) bool {
			if t, ok := n.(*ast.TypeSpec); ok && t.Name.Name == "nativeResult" {
				t.Type = &ast.StructType{Fields: &ast.FieldList{}}
			}
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if ok && pkg.Name == "C" {
				switch sel.Sel.Name {
				case "Mat", "TermCriteria", "PointVector", "PointsVector", "Point2fVector", "Points2fVector", "Point3fVector", "Points3fVector", "RNG":
					sel.X = ast.NewIdent("unsafe")
					sel.Sel = ast.NewIdent("Pointer")
				}
			}
			return true
		})
	}
	used := usedPkgs(af)
	var kept []ast.Spec
	for _, imp := range af.Imports {
		if used[importName(imp)] && !(binding && imp.Path.Value == `"C"`) {
			kept = append(kept, imp)
		}
	}
	var decls []ast.Decl
	if len(kept) > 0 {
		decls = append(decls, &ast.GenDecl{Tok: token.IMPORT, Lparen: token.Pos(1), Specs: kept})
	}
	af.Decls = append(decls, body...)

	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, af); err != nil {
		return nil, err
	}
	if binding {
		var defs strings.Builder
		code := cHandle.ReplaceAllStringFunc(buf.String(), func(s string) string {
			name := s[2:]
			if !imguiHandles[name] {
				imguiHandles[name] = true
				underlying := "struct{}"
				switch name {
				case "uint", "ImWchar":
					underlying = "uint32"
				case "char", "uchar":
					underlying = "uint8"
				case "int":
					underlying = "int32"
				case "float":
					underlying = "float32"
				}
				fmt.Fprintf(&defs, "\ntype imguiNative_%s %s\n", name, underlying)
			}
			return "imguiNative_" + name
		})
		return format.Source([]byte(code + defs.String()))
	}
	return format.Source(buf.Bytes())
}

// zeroBody 生成"返回零值"的函数体。命名返回值直接 return;否则 var 出零值再 return。
func zeroBody(results *ast.FieldList) *ast.BlockStmt {
	if results == nil || len(results.List) == 0 {
		return &ast.BlockStmt{}
	}
	named := false
	var types_ []ast.Expr
	for _, r := range results.List {
		n := len(r.Names)
		if n > 0 {
			named = true
		}
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			types_ = append(types_, r.Type)
		}
	}
	if named {
		return &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{}}}
	}
	var stmts []ast.Stmt
	var rets []ast.Expr
	for i, t := range types_ {
		name := fmt.Sprintf("r%d", i)
		stmts = append(stmts, &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR,
			Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(name)}, Type: t}}}})
		rets = append(rets, ast.NewIdent(name))
	}
	stmts = append(stmts, &ast.ReturnStmt{Results: rets})
	return &ast.BlockStmt{List: stmts}
}

// usedPkgs 收集 AST 里所有 pkg.X 形式引用到的包名(函数体已被替换成零值,故只会命中签名/类型/剩余代码)。
func usedPkgs(af *ast.File) map[string]bool {
	used := map[string]bool{}
	ast.Inspect(af, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
				used[id.Name] = true
			}
		}
		return true
	})
	return used
}

func importName(imp *ast.ImportSpec) string {
	if imp.Name != nil {
		return imp.Name.Name
	}
	p := strings.Trim(imp.Path.Value, `"`)
	return p[strings.LastIndex(p, "/")+1:]
}

// exprString 便于调试;当前未直接用,保留以对齐 gen 习惯。
var _ = types.ExprString

func writeGoMod(dst string) {
	// stub 是纯 Go、独立 module,便于 agov init 释放到用户项目;module 路径与真身一致。
	gomod := "module gomaton.dev/sdk\n\ngo 1.22\n"
	_ = os.WriteFile(filepath.Join(dst, "go.mod"), []byte(gomod), 0o644)
}
