//go:build android

package system

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Standalone scripts launched at boot use the same shell identity as an ADB run.
// Only the explicitly selected executable gets an entry. The boot manager owns the directory.
func setStandaloneBoot(enable bool) error {
	if os.Getuid() != 0 {
		return errors.New("standalone boot registration requires a managed root installation")
	}
	dir := "/data/adb/service.d"
	if info, err := os.Stat("/data/adb/modules"); err != nil || !info.IsDir() {
		return errors.New("Magisk boot manager unavailable")
	}
	path, err := filepath.Abs(os.Args[0])
	if err != nil {
		return err
	}
	key := sha256.Sum256([]byte(path))
	entry := filepath.Join(dir, fmt.Sprintf("agov-%x.sh", key[:12]))
	if !enable {
		err = os.Remove(entry)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	f, err := os.CreateTemp(dir, ".agov-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	command := "cd " + quote(filepath.Dir(path)) + " && exec " + quote(path) + " -bootstart=1"
	_, err = fmt.Fprintf(f, "#!/system/bin/sh\nwhile [ \"$(/system/bin/getprop sys.boot_completed)\" != 1 ]; do sleep 1; done\nexec su 2000 -c %s\n", quote(command))
	if err == nil {
		err = f.Chmod(0700)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), entry)
}
