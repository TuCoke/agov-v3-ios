package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const sdkModule = "gomaton.dev/sdk"

type modPath struct{ Path, Version string }
type moduleInfo struct {
	Module  modPath
	Replace []struct{ Old, New modPath }
}

func readModule(e env, dir string) (moduleInfo, error) {
	var mod moduleInfo
	cmd := backgroundCommand(e.goBin, "mod", "edit", "-json", "go.mod")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	data, err := cmd.Output()
	if err != nil {
		return mod, fmt.Errorf("读取 %s 的 go.mod: %w", dir, err)
	}
	return mod, json.Unmarshal(data, &mod)
}

func sdkTreeHash(root string) (string, error) {
	sum := sha256.New()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("SDK 中存在非普通文件: %s", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(sum, "%s\x00%d\x00", filepath.ToSlash(rel), info.Size())
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(sum, f)
		return err
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sum.Sum(nil))[:16], nil
}

func cmdUpdateSDK(e env, args []string) error {
	if len(args) > 1 {
		return errors.New("用法: agov update-sdk [项目目录]")
	}
	project := "."
	if len(args) == 1 {
		project = args[0]
	}
	project, err := filepath.Abs(project)
	if err != nil {
		return err
	}
	if e.stub == "" || e.sdkReal == "" {
		return errors.New("工具链缺少 SDK 实现或补全桩")
	}
	projectModule, err := readModule(e, project)
	if err != nil {
		return err
	}
	linked := false
	for _, r := range projectModule.Replace {
		if r.Old.Path != sdkModule {
			continue
		}
		path := r.New.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(project, path)
		}
		if r.New.Version != "" || filepath.Clean(path) != filepath.Join(project, "sdk") {
			return errors.New("项目的 gomaton.dev/sdk 必须指向本项目 ./sdk")
		}
		linked = true
	}
	if !linked {
		return errors.New("当前项目未配置本地 SDK 补全桩")
	}
	stubHash, err := sdkTreeHash(e.stub)
	if err != nil {
		return err
	}
	runtimeMod, err := readModule(e, e.sdkReal)
	if err != nil {
		return err
	}
	if runtimeMod.Module.Path != sdkModule {
		return errors.New("工具链运行 SDK 模块名不匹配")
	}
	runtimeHash, err := sdkTreeHash(e.sdkReal)
	if err != nil {
		return err
	}

	// The staging directory and target share a volume for rename on Windows.
	lock := filepath.Join(project, ".agov-sdk-update")
	if err = os.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("创建 SDK 更新暂存目录 %s: %w", lock, err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(lock)
		}
	}()
	stage, target, backup := filepath.Join(lock, "new"), filepath.Join(project, "sdk"), filepath.Join(lock, "previous")
	exists := false
	if info, err := os.Lstat(target); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return errors.New("项目 sdk 必须是普通目录")
		}
		resolvedProject, pErr := filepath.EvalSymlinks(project)
		if pErr != nil {
			resolvedProject = project
		}
		if resolved, err := filepath.EvalSymlinks(target); err != nil || !sameDirectoryPath(resolved, filepath.Join(resolvedProject, "sdk")) {
			return errors.New("项目 sdk 必须是项目内的普通目录")
		}
		old, err := readModule(e, target)
		if err != nil {
			return err
		}
		if old.Module.Path != sdkModule {
			return errors.New("项目 sdk 目录属于其他模块")
		}
		exists = true
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = copyTree(e.stub, stage, nil); err != nil {
		return err
	}
	mod, err := readModule(e, stage)
	if err != nil {
		return err
	}
	if mod.Module.Path != sdkModule {
		return errors.New("工具链补全桩模块名不匹配")
	}
	stagedHash, err := sdkTreeHash(stage)
	if err != nil {
		return err
	}
	if stagedHash != stubHash {
		return errors.New("暂存补全桩校验失败")
	}
	if exists {
		if err = os.Rename(target, backup); err != nil {
			return fmt.Errorf("无法替换当前补全桩: %w", err)
		}
	}
	if err = os.Rename(stage, target); err != nil {
		if exists {
			if rollback := os.Rename(backup, target); rollback != nil {
				keep = true
				return fmt.Errorf("更新和回滚失败，原 SDK 保存在 %s: %w", backup, errors.Join(err, rollback))
			}
		}
		return fmt.Errorf("无法启用新版补全桩: %w", err)
	}
	fmt.Printf("已刷新项目 SDK 补全桩: %s\n补全桩版本: %s\n运行 SDK 版本: %s\n", target, stubHash, runtimeHash)
	return nil
}

func sameDirectoryPath(left, right string) bool {
	leftInfo, e := os.Stat(left)
	rightInfo, err := os.Stat(right)
	if e != nil || err != nil {
		return false
	}
	// Compare resolved path to reject junctions. SameFile also verifies identity.
	left, right = filepath.Clean(left), filepath.Clean(right)
	equal := left == right
	if runtime.GOOS == "windows" {
		equal = strings.EqualFold(left, right)
	}
	return equal && os.SameFile(leftInfo, rightInfo)
}
