package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

//go:embed script_debug.go.txt
var debugRuntime []byte

type debugInsertion struct {
	offset int
	code   string
}

func writeDebugOverlay(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("debug-overlay requires project, stage and Go source files")
	}
	overlay, err := createDebugOverlay(args[0], args[1], args[2:], debugRuntime)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(overlay)
}
func createDebugOverlay(project, stage string, names []string, runtimeTemplate []byte) (map[string]string, error) {

	overlay := map[string]string{}
	lines := map[string]map[int]bool{}
	generated := filepath.Join(project, "agov_generated_debug.go")
	if _, err := os.Stat(generated); !os.IsNotExist(err) {
		return nil, fmt.Errorf("reserved debug source: %s", generated)
	}
	for _, name := range names {
		path := filepath.Join(project, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, path, data, 0)
		if err != nil {
			return nil, err
		}
		positions := fs.File(file.Pos())
		var inserts []debugInsertion
		lines[filepath.ToSlash(path)] = map[int]bool{}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if fn.Name.Name == "main" && fn.Recv == nil {
				inserts = append(inserts, debugInsertion{positions.Offset(fn.Body.Lbrace) + 1, ";agovDebugBegin();defer agovDebugEnd();"})
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				var list []ast.Stmt
				switch n := node.(type) {
				case *ast.BlockStmt:
					list = n.List
				case *ast.CaseClause:
					list = n.Body
				case *ast.CommClause:
					list = n.Body
				default:
					return true
				}
				var locals []string
				for _, stmt := range list {
					switch stmt.(type) {
					case *ast.CaseClause, *ast.CommClause, *ast.LabeledStmt, *ast.EmptyStmt:
						continue
					}
					line := positions.Line(stmt.Pos())
					lines[filepath.ToSlash(path)][line] = true
					var pairs []string
					for _, local := range locals {
						pairs = append(pairs, strconv.Quote(local)+":"+local)
					}
					code := fmt.Sprintf("agovDebugLine(%q,%d,%q,func() agovDebugValues{return agovDebugValues{%s}});", filepath.ToSlash(path), line, fn.Name.Name, strings.Join(pairs, ","))
					inserts = append(inserts, debugInsertion{positions.Offset(stmt.Pos()), code})
					if a, ok := stmt.(*ast.AssignStmt); ok && a.Tok == token.DEFINE {
						for _, lhs := range a.Lhs {
							if id, ok := lhs.(*ast.Ident); ok && id.Name != "_" {
								found := false
								for _, v := range locals {
									if v == id.Name {
										found = true
									}
								}
								if !found {
									locals = append(locals, id.Name)
								}
							}
						}
					}
				}
				return true
			})
		}
		sort.SliceStable(inserts, func(i, j int) bool { return inserts[i].offset < inserts[j].offset })
		var buf bytes.Buffer
		last := 0
		for _, insert := range inserts {
			buf.Write(data[last:insert.offset])
			buf.WriteString(insert.code)
			last = insert.offset
		}
		buf.Write(data[last:])
		dest := filepath.Join(stage, "debug_"+name)
		if err := os.WriteFile(dest, buf.Bytes(), 0600); err != nil {
			return nil, err
		}
		overlay[path] = dest
	}
	encoded, err := json.Marshal(lines)
	if err != nil {
		return nil, err
	}
	dest := filepath.Join(stage, "debug_runtime.go")
	runtimeSource := string(runtimeTemplate) + "\nconst agovDebugLocations = " + strconv.Quote(string(encoded)) + "\n"
	if err := os.WriteFile(dest, []byte(runtimeSource), 0600); err != nil {
		return nil, err
	}
	overlay[generated] = dest
	return overlay, nil
}
