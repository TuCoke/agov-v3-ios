package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type resourceFile struct {
	local, relative string
}

func resourceFiles(root string) ([]resourceFile, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("resources 不是普通目录")
	}
	var files []resourceFile
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch strings.ToLower(entry.Name()) {
		case ".git", ".gitconfig", ".git-credentials", ".gitmodules", ".gitignore", ".gitattributes":
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("不支持的资源文件：%s", file)
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		files = append(files, resourceFile{file, filepath.ToSlash(relative)})
		return nil
	})
	return files, err
}

func cmdSyncResources(e env, args []string) error {
	o := parseOpts(args)
	if o.serial == "" {
		devices := onlineSerials(e)
		if len(devices) != 1 {
			return fmt.Errorf("请用 -s 指定要同步的在线设备")
		}
		o.serial = devices[0]
	}
	files, err := resourceFiles(filepath.Join(o.proj, "resources"))
	if err != nil {
		return fmt.Errorf("读取项目资源：%w", err)
	}
	runADB := func(args ...string) error { return stream(backgroundCommand(e.adb, o.adbArgs(args...)...)) }
	return syncResources(files, "/data/local/tmp/"+filepath.Base(o.proj)+"/resources", runADB)
}

func syncResources(files []resourceFile, root string, runADB func(...string) error) error {
	fmt.Fprintf(progress, "== 同步 %d 个资源文件到 %s\n", len(files), root)
	if len(files) == 0 {
		return nil
	}
	suffix := fmt.Sprintf(".agov-sync-%d", time.Now().UnixNano())
	var activeDir string
	for index, file := range files {
		destination := root + "/" + file.relative
		directory := path.Dir(destination)
		if directory != activeDir {
			if err := runADB("shell", "mkdir -p "+shellQuote(directory)); err != nil {
				return fmt.Errorf("创建设备资源目录：%w", err)
			}
			activeDir = directory
		}
		fmt.Fprintf(progress, "[%d/%d] %s\n", index+1, len(files), file.relative)
		temporary := destination + suffix
		// ADB writes to a temporary sibling. Replacement is atomic at file granularity.
		if err := runADB("push", file.local, temporary); err != nil {
			_ = runADB("shell", "rm -f "+shellQuote(temporary))
			return fmt.Errorf("推送资源 %s：%w", file.relative, err)
		}
		quoted := shellQuote(destination)
		if err := runADB("shell", "test ! -d "+quoted+" && mv -f "+shellQuote(temporary)+" "+quoted); err != nil {
			_ = runADB("shell", "rm -f "+shellQuote(temporary))
			return fmt.Errorf("启用资源 %s：%w", file.relative, err)
		}
	}
	return nil
}
