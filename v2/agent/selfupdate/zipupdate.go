package selfupdate

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ZipPkg 一个"导入式"更新包（对标 AutoGo 的 zip 更新包：不卸载、可回滚、可切版本）。
//
// 包内约定：
//
//	agent.bin            内核可执行文件（必需）
//	libs/…               与 bin 配套的 .so（可选，ABI 必须一致）
//	bridge/utils.dex     桥（可选）
//
// 版本号取自 ZipPkg.Version（不由包内文件决定，避免包内容自证）。
type ZipPkg struct {
	Path    string // zip 文件路径
	Version string // 版本号（时间戳或语义化版本）
	SHA256  string // 整包校验和（可选；给了就必须匹配）
	Require string // 设备 ABI（可选；包内若含 libs/<abi> 则必须匹配）
}

// ZipManifest 记录一次 zip 安装，写在根目录 update.pending（确认前用于回滚）。
type ZipManifest struct {
	FromSlot    string `json:"fromSlot"`
	FromVersion string `json:"fromVersion"`
	ToSlot      string `json:"toSlot"`
	Version     string `json:"version"`
	InstalledAt int64  `json:"installedAt"`
}

// ApplyZip 把 zip 安装到【备槽】，然后切 active。失败时 active 不变。
func ApplyZip(p ZipPkg) (string, error) {
	if p.Path == "" || p.Version == "" {
		return "", fmt.Errorf("更新包路径/版本不能为空")
	}
	if err := validateVersionFormat(p.Version); err != nil {
		return "", err
	}
	if p.SHA256 != "" {
		sum, err := fileSHA256(p.Path)
		if err != nil {
			return "", err
		}
		if !strings.EqualFold(sum, p.SHA256) {
			return "", fmt.Errorf("zip 校验和不匹配: 期望 %s 实际 %s", p.SHA256, sum)
		}
	}
	// 当前槽以 active 指针为准（测试/无 active 时按 a 起步）
	cur := ReadActive()
	if cur != "a" && cur != "b" {
		cur = "a"
		if err := WriteActive(cur); err != nil {
			return "", err
		}
	}
	next := OtherSlot(cur)
	dir := SlotDir(next)
	// 备槽整体重建：保证不会残留上一版的文件
	if err := os.RemoveAll(dir); err != nil {
		return "", fmt.Errorf("清空备槽失败: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建备槽失败: %w", err)
	}
	if err := unzipTo(p.Path, dir); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	if st, err := os.Stat(filepath.Join(dir, BinName)); err != nil || st.IsDir() {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("zip 内缺少 %s", BinName)
	}
	if err := os.Chmod(filepath.Join(dir, BinName), 0o755); err != nil {
		return "", err
	}
	if p.Require != "" {
		abiDir := filepath.Join(dir, "libs", p.Require)
		if entries, err := os.ReadDir(filepath.Join(dir, "libs")); err == nil && len(entries) > 0 {
			if st, err := os.Stat(abiDir); err != nil || !st.IsDir() {
				_ = os.RemoveAll(dir)
				return "", fmt.Errorf("包内 libs 不含目标 ABI %s", p.Require)
			}
		}
	}
	// 版本文件（与现有 .ver 约定一致）
	if err := os.WriteFile(filepath.Join(dir, BinName+VersionSuffix), []byte(p.Version), 0o644); err != nil {
		return "", err
	}
	man := ZipManifest{
		FromSlot:    cur,
		FromVersion: slotVersion(cur),
		ToSlot:      next,
		Version:     p.Version,
		InstalledAt: time.Now().Unix(),
	}
	b, _ := json.Marshal(man)
	if err := os.WriteFile(slotPendingPath(), b, 0o644); err != nil {
		return "", err
	}
	if err := WriteActive(next); err != nil {
		_ = os.Remove(slotPendingPath())
		return "", err
	}
	return p.Version, nil
}

// PendingZip 读在途安装记录（确认/回滚用）。
func PendingZip() (*ZipManifest, error) {
	b, err := os.ReadFile(slotPendingPath())
	if err != nil {
		return nil, err
	}
	var m ZipManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// ConfirmZip 确认新版本可用（清掉在途标记，旧槽保留作为回滚点）。
func ConfirmZip() error { return os.Remove(slotPendingPath()) }

// RollbackZip 回滚到安装前的槽（在途标记存在时有效）。
func RollbackZip() (string, error) {
	m, err := PendingZip()
	if err != nil {
		return "", err
	}
	if err := WriteActive(m.FromSlot); err != nil {
		return "", err
	}
	_ = os.Remove(slotPendingPath())
	return m.FromVersion, nil
}

// VersionInfo 一个已安装版本。
type VersionInfo struct {
	Slot    string `json:"slot"`
	Version string `json:"version"`
	Active  bool   `json:"active"`
	Size    int64  `json:"size"`
}

// InstalledVersions 列出槽内已安装版本（用于"随意切换版本"）。
func InstalledVersions() []VersionInfo {
	active := ReadActive()
	out := make([]VersionInfo, 0, 2)
	for _, slot := range []string{"a", "b"} {
		dir := SlotDir(slot)
		bin := filepath.Join(dir, BinName)
		st, err := os.Stat(bin)
		if err != nil || st.IsDir() {
			continue
		}
		ver := ""
		if b, err := os.ReadFile(bin + VersionSuffix); err == nil {
			ver = strings.TrimSpace(string(b))
		}
		out = append(out, VersionInfo{Slot: slot, Version: ver, Active: slot == active, Size: st.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out
}

// SwitchSlot 把 active 切到指定槽（版本切换；不重新下载）。
func SwitchSlot(slot string) error {
	if slot != "a" && slot != "b" {
		return fmt.Errorf("槽位只能是 a/b")
	}
	bin := filepath.Join(SlotDir(slot), BinName)
	if st, err := os.Stat(bin); err != nil || st.IsDir() {
		return fmt.Errorf("槽 %s 没有可执行文件", slot)
	}
	return WriteActive(slot)
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// unzipTo 解压到 dst，拒绝绝对路径 / 目录穿越 / 符号链接。
func unzipTo(src, dst string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("打开 zip 失败: %w", err)
	}
	defer zr.Close()
	root := filepath.Clean(dst)
	for _, f := range zr.File {
		name := filepath.Clean(f.Name)
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("zip 内非法路径: %s", f.Name)
		}
		if f.FileInfo().Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("zip 内不允许符号链接: %s", f.Name)
		}
		target := filepath.Join(root, name)
		if !strings.HasPrefix(target, root+string(os.PathSeparator)) && target != root {
			return fmt.Errorf("zip 内路径越界: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode().Perm())
		if err != nil {
			rc.Close()
			return err
		}
		if _, err := io.Copy(out, rc); err != nil {
			out.Close()
			rc.Close()
			return err
		}
		out.Close()
		rc.Close()
	}
	return nil
}
// slotVersion 读某槽自己的版本文件（不依赖当前进程的 BinPath）。
func slotVersion(slot string) string {
	b, err := os.ReadFile(filepath.Join(SlotDir(slot), BinName+VersionSuffix))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}