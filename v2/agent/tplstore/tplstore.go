// Package tplstore 把"要找的图"(模板)按内容指纹缓存在设备上，供盯图循环反复使用。
//
// 【为什么需要缓存】盯图循环每 200ms 就要比一次，模板如果每次都跟着请求传，
// 一条命令就是几十 KB，手机端还要反复 base64 解码。按 sha1 存一次、之后只传
// 40 字节的指纹，命令体积和解析开销都可以忽略。
//
// 【为什么用内容指纹而不是文件名】同名不同图会串（比如"福袋.png"换了一版），
// 而 sha1 天然区分内容：图一变指纹就变，永远不会拿旧图去比。
//
// 【为什么单独一个包】它只依赖 layout（纯 Go）。放在 commands 包里会被 cgo 拖累，
// 宿主机上连单测都跑不了 —— 而"指纹/校验/清理"恰恰是最该有单测的部分。
package tplstore

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"autogov1/v2/device/android/layout"
)

const (
	// MaxTemplateBytes 单张模板上限。模板就是屏上一个小图标，512KB 很宽裕；
	// 再大基本是把整屏截图当模板了，那种匹配又慢又容易误命中。
	MaxTemplateBytes = 512 << 10
	// MaxCacheBytes 缓存总量上限。模板不会主动删除，必须有硬上限兜底，
	// 超了按"最久没用"清理。
	MaxCacheBytes = 32 << 20
)

// rootForTest 仅供单测把缓存指到临时目录。
// 生产路径永远是 layout.File("tpl")（跟内核同目录），见 layout 包的"唯一布局规则"。
var rootForTest string

// Dir 返回模板缓存目录。
func Dir() string {
	if rootForTest != "" {
		return rootForTest
	}
	return layout.File("tpl")
}

// SetRootForTest 把缓存目录指到临时路径，返回恢复函数。只给单测用。
func SetRootForTest(dir string) func() {
	old := rootForTest
	rootForTest = dir
	return func() { rootForTest = old }
}

// Fingerprint 算内容指纹（40 位小写十六进制）。
func Fingerprint(b []byte) string {
	sum := sha1.Sum(b)
	return hex.EncodeToString(sum[:])
}

// ValidFingerprint 校验指纹格式。
// 不校验的话，调用方传 "../../system/x" 之类的字符串就能把文件写到任意路径去。
func ValidFingerprint(sha string) bool {
	if len(sha) != 40 {
		return false
	}
	for _, c := range sha {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func path(sha string) string { return filepath.Join(Dir(), sha+".png") }

// Store 落盘一张模板（b64 是 base64 的 PNG/JPEG），返回指纹。
//
// 已存在且校验通过就直接返回（不重写）—— 这是"第二次只传指纹"能成立的前提。
func Store(b64 string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) == 0 {
		return "", fmt.Errorf("模板不是合法的 base64")
	}
	if len(raw) > MaxTemplateBytes {
		return "", fmt.Errorf("模板过大(%d 字节,上限 %d)", len(raw), MaxTemplateBytes)
	}
	sha := Fingerprint(raw)
	p := path(sha)
	if st, err := os.Stat(p); err == nil && st.Size() == int64(len(raw)) {
		// 大小一致还不够：磁盘写坏/被人替换过都要发现，所以读出来再算一遍指纹。
		if cur, err := os.ReadFile(p); err == nil && Fingerprint(cur) == sha {
			touch(p)
			return sha, nil
		}
	}
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return "", fmt.Errorf("建模板目录失败: %w", err)
	}
	// 先写 .tmp 再 rename：写一半被打断也不会留下"名字对、内容错"的文件。
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return "", fmt.Errorf("写模板失败: %w", err)
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("落盘模板失败: %w", err)
	}
	Evict()
	return sha, nil
}

// Load 按指纹取模板内容，并校验指纹（不符说明文件坏了或被改过）。
func Load(sha string) ([]byte, error) {
	if !ValidFingerprint(sha) {
		return nil, fmt.Errorf("模板指纹非法: %q", sha)
	}
	p := path(sha)
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("模板未上传: %s", sha)
		}
		return nil, fmt.Errorf("读模板失败: %w", err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("模板为空: %s", sha)
	}
	if got := Fingerprint(raw); got != sha {
		// 坏文件留着会一直匹配失败，而且日志里看不出原因 —— 直接删掉，下次调用会重传。
		_ = os.Remove(p)
		return nil, fmt.Errorf("模板校验失败(%s 期望 %s 实际 %s,已删除请重传)", sha, sha, got)
	}
	touch(p)
	return raw, nil
}

// Evict 超过总量上限时按"最久未使用"清理，降到上限的 3/4。
// 一次清到 3/4 而不是刚好等于上限：避免每存一张就触发一轮清理。
func Evict() {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return
	}
	type fileInfo struct {
		path string
		size int64
		mod  int64
	}
	var files []fileInfo
	var total int64
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, fileInfo{filepath.Join(Dir(), e.Name()), info.Size(), info.ModTime().UnixNano()})
		total += info.Size()
	}
	if total <= MaxCacheBytes {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod < files[j].mod })
	target := int64(MaxCacheBytes / 4 * 3)
	for _, f := range files {
		if total <= target {
			break
		}
		if err := os.Remove(f.path); err == nil {
			total -= f.size
		}
	}
}

// Stats 返回缓存文件数与总字节数（自检/日志用）。
func Stats() (int, int64) {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return 0, 0
	}
	var n int
	var total int64
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			continue
		}
		if info, err := e.Info(); err == nil {
			n++
			total += info.Size()
		}
	}
	return n, total
}

// touch 更新访问时间，供 LRU 判断"谁最久没用"。
// 失败无所谓：时间只是清理时的参考，不影响正确性。
func touch(p string) {
	now := time.Now()
	_ = os.Chtimes(p, now, now)
}
