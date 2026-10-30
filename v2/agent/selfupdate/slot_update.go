package selfupdate

import (
	"autogov1/v2/protocol"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 本文件是"双槽模式"的热更新实现。布局定义见 layout.go。
//
// 与原地替换的区别:
//   - 目标 = 【另一个槽】,当前槽一个字节都不动 → 回滚不需要 .bak,旧槽原封不动
//   - 落定 = 改 active 一个指针(原子),失败就是指针没变
//   - 支持文件(.so/模型)从当前槽复制一份过去,保证新槽自洽(ABI 配套)

// auxSuffixes 是热更新自己的临时/状态文件,复制槽时不能带过去。
var auxSuffixes = []string{".new", ".bak", ".pending", ".rollback", VersionSuffix}

func isAux(name string) bool {
	if name == BinName {
		return true
	}
	for _, suffix := range auxSuffixes {
		if strings.HasSuffix(name, suffix) && strings.HasPrefix(name, BinName) {
			return true
		}
	}
	return false
}

// copySupportFiles 把旧槽里除内核本体外的文件(bin 的 so、模型)复制到新槽。
//
// 【为什么必须复制】内核是 bin + 若干 .so 的一组文件,ABI 必须配套。新槽只放 bin、
// 让 LD_LIBRARY_PATH 指向新槽,就会"新 bin 找旧槽的 so"或干脆找不到 —— 段错误。
func copySupportFiles(fromDir, toDir string) error {
	entries, err := os.ReadDir(fromDir)
	if err != nil {
		return fmt.Errorf("读取当前槽失败: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || isAux(entry.Name()) {
			continue
		}
		src := filepath.Join(fromDir, entry.Name())
		dst := filepath.Join(toDir, entry.Name())
		if st, err := os.Stat(dst); err == nil {
			if srcInfo, err := entry.Info(); err == nil && st.Size() == srcInfo.Size() {
				continue // 大小一致就不重复拷(so/模型稳定,通常走这里)
			}
		}
		if err := copyFile(src, dst); err != nil {
			return fmt.Errorf("复制 %s 到备槽失败: %w", entry.Name(), err)
		}
	}
	return nil
}

// applyToSlot 把新内核写进【备槽】,成功后切 active。
func applyToSlot(ctx context.Context, p Pkg, curSlot string) (string, error) {
	next := OtherSlot(curSlot)
	dir := SlotDir(next)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建备槽失败: %w", err)
	}
	if err := copySupportFiles(BinDir(), dir); err != nil {
		return "", err
	}
	target := filepath.Join(dir, BinName)
	stage := target + ".new"
	defer os.Remove(stage)

	sum, err := downloadContext(ctx, p.URL, stage)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(sum, p.SHA256) {
		return "", fmt.Errorf("校验不通过(期望 %s,实际 %s),已丢弃", short(p.SHA256), short(sum))
	}
	if st, err := os.Stat(stage); err != nil || st.Size() == 0 {
		return "", fmt.Errorf("下载到的 bin 为空,拒绝替换")
	}
	if p.Arch != "" {
		if err := validateExecutable(stage, p.Arch); err != nil {
			return "", err
		}
	}
	if err := os.Chmod(stage, 0755); err != nil {
		return "", fmt.Errorf("agent.bin 加执行权限失败: %w", err)
	}

	// 先立在途标记再落盘:顺序反了的话,写入后没标记就断电,坏内核起不来也没人切回去。
	current := CurrentVersion()
	if BuildVersion != "" {
		current = BuildVersion
	}
	if err := writeSlotPending(curSlot, current); err != nil {
		return "", fmt.Errorf("写回滚标记失败,放弃更新: %w", err)
	}

	// 落到备槽(rename 原子;备槽本来没人跑,不会被占用)
	if err := os.Rename(stage, target); err != nil {
		_ = os.Remove(slotPendingPath())
		return "", fmt.Errorf("写入备槽失败: %w", err)
	}
	if err := syncUpdateDirectory(target); err != nil {
		_ = os.Remove(slotPendingPath())
		return "", err
	}
	if p.Version != "" {
		if err := writeState(filepath.Join(dir, BinName+VersionSuffix), []byte(p.Version), 0644); err != nil {
			return "", fmt.Errorf("内核已写入备槽但版本状态落盘失败，结果需核对: %w", err)
		}
	}
	// 切槽:这一步是"换一组文件"的原子点
	if err := WriteActive(next); err != nil {
		return "", fmt.Errorf("切换槽失败,仍用旧内核: %w", err)
	}
	return p.Version, nil
}

// writeSlotPending 记录在途更新:从哪个槽来、旧版本、尝试次数。
func writeSlotPending(fromSlot, fromVersion string) error {
	body := fmt.Sprintf("%s\n%s\n0\n%s", fromSlot, fromVersion, time.Now().Format(time.RFC3339))
	return writeState(slotPendingPath(), []byte(body), 0644)
}

// rollbackSlotIfPending 处理双槽模式的回滚。
//
// 语义与原地模式一致:给新内核 maxTries 次启动机会,连上服务端就 Confirm 清标记;
// 次数用尽还不行,就把 active 切回旧槽。
func rollbackSlotIfPending() (bool, string, error, bool) {
	body, err := os.ReadFile(slotPendingPath())
	if os.IsNotExist(err) {
		return false, "", nil, false
	}
	if err != nil {
		return false, "", err, true
	}
	lines := strings.Split(string(body), "\n")
	if len(lines) < 3 {
		return false, "", fmt.Errorf("槽回滚状态损坏，拒绝清除标记"), true
	}
	fromSlot := strings.TrimSpace(lines[0])
	fromVersion := strings.TrimSpace(lines[1])
	tries, err := strconv.Atoi(strings.TrimSpace(lines[2]))
	if err != nil || tries < 0 || (fromSlot != "a" && fromSlot != "b") {
		return false, "", fmt.Errorf("槽回滚计数损坏"), true
	}
	if tries < maxTries {
		next := fmt.Sprintf("%s\n%s\n%d\n%s", fromSlot, fromVersion, tries+1, time.Now().Format(time.RFC3339))
		return false, "", writeState(slotPendingPath(), []byte(next), 0644), true
	}
	if err := WriteActive(fromSlot); err != nil {
		return false, "", fmt.Errorf("切回旧槽失败，保留待处理标记: %w", err), true
	}
	if err := os.Remove(slotPendingPath()); err != nil && !os.IsNotExist(err) {
		return false, "", err, true
	}
	return true, fromVersion, syncUpdateDirectory(slotPendingPath()), true
}

// confirmSlot 清掉槽在途标记(新内核连上服务端后调用)。
func confirmSlot() error {
	err := os.Remove(slotPendingPath())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// validateVersionFormat 提取出来,给槽模式复用同一套版本校验规则。
func validateVersionFormat(version string) error {
	if version == "" {
		return nil
	}
	if len(version) > 96 {
		return fmt.Errorf("内核版本无效")
	}
	if _, err := protocol.CompareKernelVersions(version, version); err != nil {
		return err
	}
	return nil
}

var _ = sha256.Size
var _ = hex.DecodeString
