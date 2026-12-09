package runtimeenv

import (
	"fmt"
	"os"
	"path/filepath"
)

// Prepare 以实际业务入口路径统一 Args[0] 和工作目录，不使用 Java 宿主的 Executable 路径。
func Prepare(entry string) error {
	if entry == "" {
		return fmt.Errorf("AutoGo: empty executable path")
	}
	absolute, err := filepath.Abs(entry)
	if err != nil {
		return fmt.Errorf("AutoGo: resolve executable: %w", err)
	}
	absolute, err = filepath.EvalSymlinks(absolute)
	if err != nil {
		return fmt.Errorf("AutoGo: resolve executable %q: %w", entry, err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return fmt.Errorf("AutoGo: stat executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("AutoGo: executable is not a regular file: %s", absolute)
	}
	if err := os.Chdir(filepath.Dir(absolute)); err != nil {
		return fmt.Errorf("AutoGo: change executable directory: %w", err)
	}
	if len(os.Args) == 0 {
		os.Args = []string{absolute}
	} else {
		os.Args[0] = absolute
	}
	return nil
}
