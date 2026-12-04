//go:build ios && cgo

package main

import "C"
import (
	"fmt"
	_ "gomaton.dev/sdk/apkctl"
	"gomaton.dev/sdk/resource"
	"os"
	"path/filepath"
)

//export AGOVRun
func AGOVRun() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	override := filepath.Join(home, "Library", "Application Support", "agov-project.rc")
	for _, path := range []string{override, filepath.Join(filepath.Dir(exe), "project.rc")} {
		data, err := os.ReadFile(path)
		if err == nil && resource.UseArchive(data) {
			break
		}
	}
	main()
}

//export AGOVSyncResources
func AGOVSyncResources(address *C.char) *C.char {
	home, err := os.UserHomeDir()
	if err == nil {
		err = syncResourceSnapshot(C.GoString(address), filepath.Join(home, "Library", "Application Support", "agov-project.rc"))
	}
	if err != nil {
		return C.CString(fmt.Sprintf("同步失败：%v", err))
	}
	return C.CString("资源已更新。点「运行脚本」查看效果。")
}
