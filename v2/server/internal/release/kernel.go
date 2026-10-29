// Package kernel —— 内核包(裸 agent.bin)的分发。
//
// 热更新只换 agent.bin 一个文件(.so/模型稳定、不随热更走),所以"内核包"就是一个
// 裸 agent.bin(strip 后 ~7MB)。设备侧下载它、校验 sha256、原子替换 + .bak 回滚
// (见 agent/selfupdate)。
//
// 服务端这边只负责三件事:列出有哪些版本、算校验和、把 bin 发出去。
// 不做增量(bsdiff):补丁能把体积再压小,但打补丁时内存峰值是文件大小的好几倍,
// 而我们的 agent 已经被 LMK 杀过一次 —— 省流量换 OOM 不划算。等真成问题再说。
package kernel

import (
	"autogov1/v2/protocol"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Info 描述一个可分发的内核包。
type Info struct {
	Version string `json:"version"`
	Arch    string `json:"arch"` // arm64 | x86
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
	File    string `json:"-"` // 服务端本地路径,不外传
}

var (
	mu  sync.RWMutex
	dir = "./data/kernels"
	// 校验和按「路径+大小+修改时间」缓存:10MB 文件算一次 sha256 要几十毫秒,
	// 而控制台每次刷新设备列表都会问一遍最新版本。
	sumCache = map[string]string{}
)

// SetDir 设置内核包存放目录。
func SetDir(d string) { mu.Lock(); dir = d; mu.Unlock() }

// Dir 返回当前目录。
func Dir() string { mu.RLock(); defer mu.RUnlock(); return dir }

// 包文件名约定:kernel-<版本>-<架构>.bin(裸 agent.bin)
// 版本和架构直接从文件名解析 —— 不额外维护一份索引文件,
// 那种设计总会出现"文件在索引里但磁盘上没有"或者反过来的情况。
const prefix = "kernel-"
const suffix = ".bin"

// List 列出所有可用内核包,按版本倒序(新的在前)。
func List() ([]Info, error) {
	d := Dir()
	ents, err := os.ReadDir(d)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // 目录还没建 = 一个包都没有,不是错误
		}
		return nil, err
	}
	var out []Info
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		ver, arch, ok := parseName(e.Name())
		if !ok {
			continue
		}
		full := filepath.Join(d, e.Name())
		st, err := e.Info()
		if err != nil {
			continue
		}
		sum, err := sumOf(full, st.Size(), st.ModTime().UnixNano())
		if err != nil {
			continue
		}
		out = append(out, Info{Version: ver, Arch: arch, Size: st.Size(), SHA256: sum, File: full})
	}
	sort.Slice(out, func(i, j int) bool {
		compared, err := protocol.CompareKernelVersions(out[i].Version, out[j].Version)
		if err != nil {
			family := func(value string) int {
				if _, e := protocol.CompareKernelVersions(value, "20000101"); e == nil {
					return 2
				}
				if _, e := protocol.CompareKernelVersions(value, value); e == nil {
					return 1
				}
				return 0
			}
			left, right := family(out[i].Version), family(out[j].Version)
			if left != right {
				return left > right
			}
			return out[i].Version > out[j].Version
		}
		return compared > 0
	})
	return out, nil
}

// Latest 返回指定架构的最新包;没有则返回 false。
func Latest(arch string) (Info, bool) {
	all, err := List()
	if err != nil {
		return Info{}, false
	}
	var latest Info
	found := false
	for _, candidate := range all {
		if candidate.Arch != arch {
			continue
		}
		if _, err := protocol.CompareKernelVersions(candidate.Version, candidate.Version); err != nil {
			return Info{}, false
		}
		if !found {
			latest = candidate
			found = true
			continue
		}
		compared, err := protocol.CompareKernelVersions(candidate.Version, latest.Version)
		if err != nil {
			return Info{}, false
		}
		if compared > 0 {
			latest = candidate
		}
	}
	return latest, found
}

// Get 按版本+架构取包。
func Get(version, arch string) (Info, bool) {
	all, err := List()
	if err != nil {
		return Info{}, false
	}
	for _, k := range all {
		if k.Version == version && k.Arch == arch {
			return k, true
		}
	}
	return Info{}, false
}

// parseName 从 kernel-1.2.3-arm64.tar.gz 解出版本和架构。
func parseName(name string) (version, arch string, ok bool) {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return "", "", false
	}
	mid := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
	i := strings.LastIndex(mid, "-")
	if i <= 0 || i == len(mid)-1 {
		return "", "", false
	}
	return mid[:i], mid[i+1:], true
}

func sumOf(path string, size, mtime int64) (string, error) {
	key := fmt.Sprintf("%s|%d|%d", path, size, mtime)
	mu.RLock()
	if s, ok := sumCache[key]; ok {
		mu.RUnlock()
		return s, nil
	}
	mu.RUnlock()

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	s := hex.EncodeToString(h.Sum(nil))
	mu.Lock()
	sumCache[key] = s
	mu.Unlock()
	return s, nil
}
