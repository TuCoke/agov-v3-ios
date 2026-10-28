// archcheck 只读取源码，检查新旧模块混用和核心层反向依赖，不执行应用或测试。
package main

import (
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	rootFlag := flag.String("root", ".", "v2 工作区路径")
	flag.Parse()
	root, err := filepath.Abs(*rootFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.Contains(strings.ReplaceAll(string(module), "\r\n", "\n"), "module autogov1/v2\n") {
		fmt.Fprintln(os.Stderr, "目录不是 autogov1/v2 工作区")
		os.Exit(1)
	}
	failed, checked := false, 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root {
				switch entry.Name() {
				case ".git", "node_modules", "dist", "work", "target", "build":
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		relative, _ := filepath.Rel(root, path)
		relative = filepath.ToSlash(relative)
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		for _, spec := range parsed.Imports {
			dependency, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if strings.HasPrefix(dependency, "autogov1/") && !strings.HasPrefix(dependency, "autogov1/v2/") {
				fmt.Printf("%s 引用了旧模块 %s\n", relative, dependency)
				failed = true
			}
			if !strings.HasPrefix(dependency, "autogov1/v2/") {
				continue
			}
			local := strings.TrimPrefix(dependency, "autogov1/v2/")
			if strings.HasPrefix(relative, "core/") {
				for _, forbidden := range []string{"adapters/", "server/", "apps/", "device/", "business/", "agent/"} {
					if strings.HasPrefix(local, forbidden) {
						fmt.Printf("核心反向依赖：%s -> %s\n", relative, dependency)
						failed = true
					}
				}
			}
			if strings.HasPrefix(relative, "device/android/") && !strings.HasPrefix(local, "device/android/") && !strings.HasPrefix(local, "protocol/") {
				fmt.Printf("设备能力反向依赖：%s -> %s\n", relative, dependency)
				failed = true
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(local))); err != nil {
				fmt.Printf("本地包不存在：%s -> %s\n", relative, dependency)
				failed = true
			}
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "源码检查失败:", err)
		os.Exit(1)
	}
	if failed {
		os.Exit(1)
	}
	fmt.Printf("架构依赖检查通过，共读取 %d 个源码文件。\n", checked)
}
