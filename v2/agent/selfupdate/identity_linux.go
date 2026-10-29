//go:build linux

package selfupdate

import "os"
import "path/filepath"

// proc/self/exe 指向进程实际执行的 inode，不能改读刚被替换的磁盘路径。
func openRunningBinary() (*os.File, error) { return os.Open("/proc/self/exe") }

func syncUpdateDirectory(path string) error {
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
