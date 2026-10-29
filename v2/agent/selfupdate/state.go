package selfupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// writeState 先同步临时文件，再原子替换状态，不能在断电时留下半份回滚计数。
func writeState(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".update-state-*")
	if err != nil {
		return err
	}
	temporary := f.Name()
	defer os.Remove(temporary)
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		return err
	}
	return syncUpdateDirectory(path)
}

// StartPendingDeadline 防止新版进程仍活着却始终连不上服务端，导致启动计数永远不增加。
// 回调只请求重新启动；回滚仍由持久计数和备份检查决定。
func StartPendingDeadline(timeout time.Duration, expired func()) (func(), error) {
	if timeout <= 0 || expired == nil {
		return nil, fmt.Errorf("更新确认期限无效")
	}
	if _, err := os.Stat(pendingPath()); os.IsNotExist(err) {
		return func() {}, nil
	} else if err != nil {
		return nil, err
	}
	stop := make(chan struct{})
	var once sync.Once
	go func() {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		select {
		case <-stop:
			return
		case <-timer.C:
		}
		if _, err := os.Stat(pendingPath()); err == nil {
			expired()
		}
	}()
	return func() { once.Do(func() { close(stop) }) }, nil
}
