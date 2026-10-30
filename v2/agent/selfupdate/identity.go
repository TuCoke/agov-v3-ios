package selfupdate

import (
	"autogov1/v2/protocol"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"runtime"
	"sync"
)

// BuildVersion 由统一构建器写入，优先于可变的磁盘版本文件。
var BuildVersion string

var identityOnce sync.Once
var runningIdentity protocol.KernelIdentity

// RunningIdentity 在启动早期缓存实际进程映像；更新磁盘文件后也不能冒称已运行新版。
func RunningIdentity() protocol.KernelIdentity {
	identityOnce.Do(func() {
		version := CurrentVersion()
		if BuildVersion != "" {
			version = BuildVersion
		}
		f, err := openRunningBinary()
		if err != nil {
			return
		}
		defer f.Close()
		h := sha256.New()
		n, err := io.Copy(h, io.LimitReader(f, (256<<20)+1))
		if err != nil || n < 1 || n > 256<<20 {
			return
		}
		runningIdentity = protocol.KernelIdentity{Version: version, SHA256: hex.EncodeToString(h.Sum(nil)), Size: n, Arch: runtime.GOARCH}
	})
	return runningIdentity
}
