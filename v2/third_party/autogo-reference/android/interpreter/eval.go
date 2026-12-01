package main

import (
	"archive/zip"
	"context"
	"flag"
	"fmt"
	"github.com/Dasongzi1366/AutoGo/resource"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"testing/fstest"

	"app/yaegi/interp"
	"app/yaegi/stdlib"
)

const version = "2.0.3"

func main() {
	if len(os.Args) > 0 && os.Args[0] != "" {
		os.Chdir(filepath.Dir(os.Args[0]))
	}
	runTarget := flag.String("run", "", "ZIP项目路径，或单个 package main 的 .go 文件（无资源文件）")
	debugTarget := flag.String("dap", "", "ZIP项目路径，使用 DAP 调试")
	showVersion := flag.Bool("version", false, "显示版本信息")
	flag.Usage = printUsage
	flag.Parse()

	switch {
	case *showVersion:
		fmt.Printf("v%s\n", version)
	case *debugTarget != "":
		if err := serveAndroidDebug(*debugTarget); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case *runTarget != "":
		p := *runTarget
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && strings.HasSuffix(strings.ToLower(filepath.Base(p)), ".go") {
			runGoFile(p)
		} else {
			runZip(p)
		}
	default:
		printUsage()
	}
}

func serveAndroidDebug(zipPath string) error {
	out, err := debugPipe()
	if err != nil {
		return err
	}
	defer out.Close()
	return runDAP(context.Background(), os.Stdin, out, zipPath)
}

func runZip(zipPath string) {
	defer func() {
		if r := recover(); r != nil {
			printRecoveredPanic(r)
			os.Exit(1)
		}
	}()

	mapFS, err := loadZipProject(zipPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	i := interp.New(interp.Options{
		GoPath:               ".",
		SourcecodeFilesystem: mapFS,
	})

	if err := i.Use(mergeAllSymbols()); err != nil {
		fmt.Fprintf(os.Stderr, "加载符号失败: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := i.Use(debugWebUIExports(ctx, mapFS)); err != nil {
		printRunError(err)
		os.Exit(1)
	}
	if _, err := i.EvalPath("app"); err != nil {
		printRunError(err)
		os.Exit(1)
	}
}

// runGoFile 运行磁盘上的单个 .go 文件：约定仅为 package main，且不包含任何需从磁盘加载的资源（不扫描目录、不支持 //go:embed）。
func runGoFile(goPath string) {
	defer func() {
		if r := recover(); r != nil {
			printRecoveredPanic(r)
			os.Exit(1)
		}
	}()

	absPath, err := filepath.Abs(goPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	baseName := filepath.Base(absPath)
	if strings.HasSuffix(baseName, "_test.go") {
		fmt.Fprintf(os.Stderr, "错误: 不支持运行 _test.go\n")
		os.Exit(1)
	}

	srcBytes, err := os.ReadFile(absPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 读取源文件失败: %v\n", err)
		os.Exit(1)
	}

	// 单文件模式：不向 PreprocessSource 提供任何资源；仅自身源码参与预处理。
	projectFiles := map[string][]byte{baseName: srcBytes}

	processed, err := PreprocessSource(baseName, string(srcBytes), projectFiles)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 预处理失败: %v\n", err)
		os.Exit(1)
	}

	fset := token.NewFileSet()
	pf, err := parser.ParseFile(fset, baseName, processed.Source, parser.PackageClauseOnly)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 解析包名失败: %v\n", err)
		os.Exit(1)
	}
	if pf.Name == nil || pf.Name.Name != "main" {
		fmt.Fprintf(os.Stderr, "错误: 单文件模式仅支持 package main\n")
		os.Exit(1)
	}

	mapFS := fstest.MapFS{}
	mapFS["src/app/"+baseName] = &fstest.MapFile{Data: []byte(processed.Source)}
	for _, generated := range processed.Generated {
		mapFS["src/app/"+generated.Name] = &fstest.MapFile{Data: []byte(generated.Source)}
	}

	i := interp.New(interp.Options{
		GoPath:               ".",
		SourcecodeFilesystem: mapFS,
	})

	if err := i.Use(mergeAllSymbols()); err != nil {
		fmt.Fprintf(os.Stderr, "加载符号失败: %v\n", err)
		os.Exit(1)
	}

	if _, err := i.EvalPath("app"); err != nil {
		printRunError(err)
		os.Exit(1)
	}
}

func printRecoveredPanic(r any) {
	fmt.Fprintf(os.Stderr, "panic: %v\n", r)

	switch v := r.(type) {
	case interp.Panic:
		if len(v.Stack) > 0 {
			_, _ = os.Stderr.Write(v.Stack)
			return
		}
	case *interp.Panic:
		if v != nil && len(v.Stack) > 0 {
			_, _ = os.Stderr.Write(v.Stack)
			return
		}
	}

	_, _ = os.Stderr.Write(debug.Stack())
}

func printRunError(err error) {
	if err == nil {
		return
	}

	switch e := err.(type) {
	case interp.Panic:
		fmt.Fprintf(os.Stderr, "panic: %v\n", e.Value)
		if len(e.Stack) > 0 {
			_, _ = os.Stderr.Write(e.Stack)
			return
		}
		_, _ = os.Stderr.Write(debug.Stack())
	case *interp.Panic:
		if e == nil {
			return
		}
		fmt.Fprintf(os.Stderr, "panic: %v\n", e.Value)
		if len(e.Stack) > 0 {
			_, _ = os.Stderr.Write(e.Stack)
			return
		}
		_, _ = os.Stderr.Write(debug.Stack())
	default:
		fmt.Fprintln(os.Stderr, err)
	}
}

func mergeAllSymbols() interp.Exports {
	merged := interp.Exports{}
	for k, v := range stdlib.Symbols {
		merged[k] = v
	}
	for k, v := range getAllSymbols() {
		merged[k] = v
	}
	for k, v := range getProjectExtraSymbols() {
		merged[k] = v
	}
	return merged
}

// ============ ZIP 加载 ============

func loadZipProject(zipPath string) (fstest.MapFS, error) {
	resource.UseArchive(nil)
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("打开ZIP失败: %v", err)
	}
	defer r.Close()

	rootPrefix := detectRootPrefix(r)

	type zipEntry struct {
		name string
		data []byte
	}
	var entries []zipEntry

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if rootPrefix != "" {
			if !strings.HasPrefix(name, rootPrefix) {
				continue
			}
			name = strings.TrimPrefix(name, rootPrefix)
		}
		if name == "" {
			continue
		}

		data, err := readZipFile(f)
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败: %v", f.Name, err)
		}

		entries = append(entries, zipEntry{name, data})

	}

	projectFiles := make(map[string][]byte, len(entries))
	for _, e := range entries {
		projectFiles[e.name] = e.data
	}

	resource.UseArchive(projectFiles["resources/autogo.rc"])

	mapFS := fstest.MapFS{}
	hasGoFile := false

	for _, e := range entries {
		if strings.HasPrefix(e.name, "webui/static/") || !strings.HasSuffix(e.name, ".go") || strings.HasSuffix(e.name, "_test.go") {
			continue
		}

		processed, err := PreprocessSource(e.name, string(e.data), projectFiles)
		if err != nil {
			return nil, fmt.Errorf("预处理 %s 失败: %v", e.name, err)
		}

		mapFS["src/app/"+e.name] = &fstest.MapFile{Data: []byte(processed.Source)}
		for _, generated := range processed.Generated {
			mapFS["src/app/"+generated.Name] = &fstest.MapFile{Data: []byte(generated.Source)}
		}
		hasGoFile = true
	}

	if err := addWebUIProject(mapFS, projectFiles); err != nil {
		return nil, err
	}

	if !hasGoFile {
		return nil, fmt.Errorf("ZIP中没有找到Go源文件")
	}

	return mapFS, nil
}

func detectRootPrefix(r *zip.ReadCloser) string {
	dirs := make(map[string]bool)
	hasRootFiles := false

	for _, f := range r.File {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if strings.HasSuffix(name, "/") {
			continue
		}

		idx := strings.Index(name, "/")
		if idx == -1 {
			hasRootFiles = true
		} else {
			dirs[name[:idx]] = true
		}
	}

	if !hasRootFiles && len(dirs) == 1 {
		for d := range dirs {
			return d + "/"
		}
	}
	return ""
}

func readZipFile(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func printUsage() {
	fmt.Println("Go 解释器")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  解释器 -run <ZIP路径>       运行ZIP项目")
	fmt.Println("  解释器 -run <.go路径>       运行单个Go文件（须为 package main，无资源/embed）")
	fmt.Println("  解释器 -dap <ZIP路径>       调试 ZIP 项目")
	fmt.Println("  解释器 -version            显示版本信息")
}

type preprocessResult struct {
	Source    string
	Generated []generatedSource
}

type generatedSource struct {
	Name   string
	Source string
}

// PreprocessSource 预处理 Go 源码。
//  1. 自动给导入包的变量添加 * 解引用。
//  2. 将常用的 //go:embed 声明改写为普通初始化。
//     改写时只替换原声明所在行，不增删行，避免日志行号漂移。
func PreprocessSource(filename, source string, projectFiles map[string][]byte) (preprocessResult, error) {
	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, filename, source, parser.ParseComments)
	if err != nil {
		return preprocessResult{}, fmt.Errorf("解析失败: %v", err)
	}

	importedPkgs := make(map[string]string)
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		alias := ""
		if imp.Name != nil {
			alias = imp.Name.Name
		} else {
			parts := strings.Split(path, "/")
			alias = parts[len(parts)-1]
		}
		importedPkgs[alias] = path
	}

	packageVars := getPackageVariables()
	result := source

	for alias, fullPath := range importedPkgs {
		if vars, exists := packageVars[fullPath]; exists {
			for varName := range vars {
				pattern := alias + "." + varName
				re := regexp.MustCompile(`([^*&\w])` + regexp.QuoteMeta(pattern) + `\b`)
				result = re.ReplaceAllString(result, `${1}*`+pattern)

				reStart := regexp.MustCompile(`^` + regexp.QuoteMeta(pattern) + `\b`)
				result = reStart.ReplaceAllString(result, `*`+pattern)

				lines := strings.Split(result, "\n")
				for i, line := range lines {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, pattern) && !strings.HasPrefix(trimmed, "*"+pattern) && !strings.HasPrefix(trimmed, "&"+pattern) {
						indent := line[:len(line)-len(trimmed)]
						lines[i] = indent + "*" + trimmed
					}
				}
				result = strings.Join(lines, "\n")
			}
		}
	}

	result, generated, err := preprocessEmbedDirectives(fset, file, filename, source, result, projectFiles, importedPkgs)
	if err != nil {
		return preprocessResult{}, err
	}

	return preprocessResult{
		Source:    result,
		Generated: generated,
	}, nil
}

func preprocessEmbedDirectives(fset *token.FileSet, file *ast.File, filename, originalSource, source string, projectFiles map[string][]byte, importedPkgs map[string]string) (string, []generatedSource, error) {
	lines := strings.Split(source, "\n")
	processed := map[token.Pos]bool{}
	packageName := "main"
	if file.Name != nil && file.Name.Name != "" {
		packageName = file.Name.Name
	}

	var generated []generatedSource
	helperIndex := 0

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}

		for i, specNode := range gen.Specs {
			spec, ok := specNode.(*ast.ValueSpec)
			if !ok {
				continue
			}

			doc := spec.Doc
			if doc == nil && len(gen.Specs) == 1 && i == 0 {
				doc = gen.Doc
			}

			patterns, hasEmbed, err := extractEmbedPatterns(doc)
			if err != nil {
				return "", nil, embedPreprocessError(fset, doc, err.Error())
			}
			if !hasEmbed {
				continue
			}
			processed[doc.Pos()] = true

			if len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil {
				return "", nil, embedPreprocessError(fset, doc, "仅支持单个变量且不能带初始化值")
			}

			kind, ok := supportedEmbedVarType(spec.Type, importedPkgs)
			if !ok {
				return "", nil, embedPreprocessError(fset, doc, "目前仅支持 string、[]byte 和 embed.FS")
			}

			startLine := fset.Position(spec.Pos()).Line
			endLine := fset.Position(spec.End()).Line
			if startLine != endLine {
				return "", nil, embedPreprocessError(fset, doc, "仅支持单行变量声明")
			}
			if startLine < 1 || startLine > len(lines) {
				return "", nil, embedPreprocessError(fset, doc, "无法定位变量声明行")
			}

			indent := leadingWhitespace(lines[startLine-1])
			typeText := sourceSliceByPos(fset, originalSource, spec.Type.Pos(), spec.Type.End())
			if typeText == "" {
				return "", nil, embedPreprocessError(fset, doc, "无法提取变量类型")
			}

			switch kind {
			case "string", "bytes":
				if len(patterns) != 1 {
					return "", nil, embedPreprocessError(fset, doc, "string 和 []byte 目前仅支持单个文件")
				}

				pattern := patterns[0]
				if strings.ContainsAny(pattern, "*?[") {
					return "", nil, embedPreprocessError(fset, doc, "string 和 []byte 目前不支持 glob pattern")
				}

				resolvedPath, err := resolveEmbedPath(filename, pattern)
				if err != nil {
					return "", nil, embedPreprocessError(fset, doc, err.Error())
				}

				data, ok := projectFiles[resolvedPath]
				if !ok {
					return "", nil, embedPreprocessError(fset, doc, fmt.Sprintf("找不到 embed 文件 %q", pattern))
				}

				lines[startLine-1] = buildEmbedAssignment(spec.Names[0].Name, typeText, kind, data, indent, gen.Lparen.IsValid(), "")

			case "fs":
				matchedPaths, err := expandEmbedPatterns(filename, patterns, projectFiles)
				if err != nil {
					return "", nil, embedPreprocessError(fset, doc, err.Error())
				}

				helperIndex++
				helperName := generatedEmbedHelperName(filename, helperIndex)
				generated = append(generated, generatedSource{
					Name:   generatedEmbedHelperFileName(filename, helperIndex),
					Source: buildEmbedFSHelperSource(packageName, helperName, matchedPaths, projectFiles),
				})

				lines[startLine-1] = buildEmbedAssignment(spec.Names[0].Name, typeText, kind, nil, indent, gen.Lparen.IsValid(), helperName+"()")
			}
		}
	}

	for _, commentGroup := range file.Comments {
		patterns, hasEmbed, err := extractEmbedPatterns(commentGroup)
		if err != nil {
			return "", nil, embedPreprocessError(fset, commentGroup, err.Error())
		}
		if !hasEmbed {
			continue
		}
		if processed[commentGroup.Pos()] {
			continue
		}
		if len(patterns) == 0 {
			return "", nil, embedPreprocessError(fset, commentGroup, "embed 指令位置不正确")
		}
		return "", nil, embedPreprocessError(fset, commentGroup, "仅支持直接作用在 var string、var []byte 或 var embed.FS 声明上的 //go:embed")
	}

	return strings.Join(lines, "\n"), generated, nil
}

func extractEmbedPatterns(doc *ast.CommentGroup) ([]string, bool, error) {
	if doc == nil {
		return nil, false, nil
	}

	var patterns []string
	found := false

	for _, comment := range doc.List {
		if !strings.HasPrefix(comment.Text, "//") {
			continue
		}
		text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
		if text == "go:embed" {
			return nil, true, fmt.Errorf("embed 指令不能为空")
		}
		if !strings.HasPrefix(text, "go:embed ") {
			continue
		}

		found = true
		items, err := parseEmbedPatterns(strings.TrimSpace(strings.TrimPrefix(text, "go:embed ")))
		if err != nil {
			return nil, true, err
		}
		patterns = append(patterns, items...)
	}

	return patterns, found, nil
}

func parseEmbedPatterns(raw string) ([]string, error) {
	if raw == "" {
		return nil, fmt.Errorf("embed 指令不能为空")
	}

	if raw[0] == '"' || raw[0] == '`' {
		pattern, err := strconv.Unquote(raw)
		if err != nil {
			return nil, fmt.Errorf("embed 指令解析失败: %v", err)
		}
		return []string{pattern}, nil
	}

	return strings.Fields(raw), nil
}

func supportedEmbedVarType(expr ast.Expr, importedPkgs map[string]string) (string, bool) {
	switch t := expr.(type) {
	case *ast.Ident:
		return "string", t.Name == "string"
	case *ast.ArrayType:
		if t.Len != nil {
			return "", false
		}
		elt, ok := t.Elt.(*ast.Ident)
		return "bytes", ok && elt.Name == "byte"
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok || t.Sel == nil {
			return "", false
		}
		return "fs", t.Sel.Name == "FS" && importedPkgs[pkg.Name] == "embed"
	default:
		return "", false
	}
}

func resolveEmbedPath(filename, pattern string) (string, error) {
	if strings.ContainsAny(pattern, "*?[") {
		return "", fmt.Errorf("目前不支持 glob pattern %q", pattern)
	}
	return resolveEmbedPattern(filename, pattern)
}

func resolveEmbedPattern(filename, pattern string) (string, error) {
	if pattern == "" {
		return "", fmt.Errorf("embed 文件路径不能为空")
	}

	cleanPattern := path.Clean(pattern)
	if path.IsAbs(cleanPattern) || cleanPattern == "." || cleanPattern == ".." || strings.HasPrefix(cleanPattern, "../") {
		return "", fmt.Errorf("暂不支持当前包目录之外的 embed 路径 %q", pattern)
	}

	dir := path.Dir(filename)
	if dir == "." {
		return cleanPattern, nil
	}
	return path.Clean(path.Join(dir, cleanPattern)), nil
}

func expandEmbedPatterns(filename string, patterns []string, projectFiles map[string][]byte) ([]string, error) {
	matched := make(map[string]bool)

	for _, pattern := range patterns {
		resolvedPattern, err := resolveEmbedPattern(filename, pattern)
		if err != nil {
			return nil, err
		}

		current := matchEmbedPattern(resolvedPattern, projectFiles)
		if len(current) == 0 {
			return nil, fmt.Errorf("embed pattern %q 没有匹配到任何文件", pattern)
		}
		for _, name := range current {
			matched[name] = true
		}
	}

	result := make([]string, 0, len(matched))
	for name := range matched {
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}

func matchEmbedPattern(pattern string, projectFiles map[string][]byte) []string {
	var matches []string

	if strings.ContainsAny(pattern, "*?[") {
		for name := range projectFiles {
			ok, err := path.Match(pattern, name)
			if err == nil && ok {
				matches = append(matches, name)
			}
		}
		sort.Strings(matches)
		return matches
	}

	if _, ok := projectFiles[pattern]; ok {
		return []string{pattern}
	}

	prefix := pattern
	if prefix != "." {
		prefix += "/"
	}
	for name := range projectFiles {
		if strings.HasPrefix(name, prefix) {
			matches = append(matches, name)
		}
	}
	sort.Strings(matches)
	return matches
}

func buildEmbedAssignment(name, typeText, kind string, data []byte, indent string, grouped bool, helperExpr string) string {
	value := helperExpr
	if value == "" {
		value = strconv.QuoteToASCII(string(data))
		if kind == "bytes" {
			value = "[]byte(" + value + ")"
		}
	}

	if grouped {
		return indent + name + " " + typeText + " = " + value
	}
	return indent + "var " + name + " " + typeText + " = " + value
}

func buildEmbedFSHelperSource(packageName, helperName string, matchedPaths []string, projectFiles map[string][]byte) string {
	var b strings.Builder
	b.WriteString("package ")
	b.WriteString(packageName)
	b.WriteString("\n\nimport \"embed\"\n\nfunc ")
	b.WriteString(helperName)
	b.WriteString("() embed.FS {\n")
	b.WriteString("\treturn embed.NewFS(map[string][]byte{\n")
	for _, name := range matchedPaths {
		b.WriteString("\t\t")
		b.WriteString(strconv.QuoteToASCII(name))
		b.WriteString(": []byte(")
		b.WriteString(strconv.QuoteToASCII(string(projectFiles[name])))
		b.WriteString("),\n")
	}
	b.WriteString("\t})\n")
	b.WriteString("}\n")
	return b.String()
}

func generatedEmbedHelperName(filename string, index int) string {
	base := strings.TrimSuffix(path.Base(filename), path.Ext(filename))
	base = sanitizeGeneratedIdentifier(base)
	return fmt.Sprintf("__yaegi_embed_%s_%d", base, index)
}

func generatedEmbedHelperFileName(filename string, index int) string {
	name := fmt.Sprintf("yaegi_embed_helper_%s_%d.go", sanitizeGeneratedIdentifier(strings.TrimSuffix(path.Base(filename), path.Ext(filename))), index)
	dir := path.Dir(filename)
	if dir == "." {
		return name
	}
	return path.Join(dir, name)
}

func sanitizeGeneratedIdentifier(s string) string {
	if s == "" {
		return "file"
	}

	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}

	out := b.String()
	if out == "" {
		out = "file"
	}
	if out[0] >= '0' && out[0] <= '9' {
		out = "_" + out
	}
	return out
}

func sourceSliceByPos(fset *token.FileSet, source string, start, end token.Pos) string {
	begin := fset.Position(start).Offset
	finish := fset.Position(end).Offset
	if begin < 0 || finish < 0 || begin > finish || finish > len(source) {
		return ""
	}
	return source[begin:finish]
}

func embedPreprocessError(fset *token.FileSet, doc *ast.CommentGroup, message string) error {
	line := 0
	if doc != nil {
		line = embedDirectiveLine(fset, doc)
	}
	if line > 0 {
		return fmt.Errorf("第 %d 行 embed 预处理失败: %s", line, message)
	}
	return fmt.Errorf("embed 预处理失败: %s", message)
}

func embedDirectiveLine(fset *token.FileSet, doc *ast.CommentGroup) int {
	if doc == nil {
		return 0
	}
	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//go:embed") {
			return fset.Position(comment.Slash).Line
		}
	}
	return fset.Position(doc.Pos()).Line
}

func leadingWhitespace(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return s[:i]
}
