//go:build android

package core

import (
	_ "embed"
	"os"
	"path/filepath"
	"sync"
)

//go:embed rhino.dex
var rhinoDex []byte
var rhinoOnce sync.Once

// RhinoPrepare 供 rhino 和 uiacc 共用原有解释器初始化，只执行一次。
func RhinoPrepare() {
	rhinoOnce.Do(func() {
		path := filepath.Dir(os.Args[0]) + "/rhino.dex"
		_ = os.WriteFile(path, rhinoDex, 0755)
		RhingInit(path)
		_ = os.Remove(path)
	})
}
