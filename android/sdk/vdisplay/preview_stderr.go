//go:build android

package vdisplay

import (
	"bytes"
	"io"
	"strings"
)

// previewStderr receives writes from os/exec's single stderr copy goroutine.
type previewStderr struct {
	out        io.Writer
	pending    bytes.Buffer
	themeTrace bool
}

func (w *previewStderr) Write(data []byte) (int, error) {
	size := len(data)
	for len(data) > 0 {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			w.pending.Write(data)
			break
		}
		w.pending.Write(data[:i+1])
		if err := w.flush(); err != nil {
			return size - len(data), err
		}
		data = data[i+1:]
	}
	return size, nil
}

func (w *previewStderr) flush() error {
	if w.pending.Len() == 0 {
		return nil
	}
	raw := w.pending.String()
	w.pending.Reset()
	line := strings.TrimSpace(raw)
	const missingTheme = "java.io.FileNotFoundException: /data/system/theme_config/theme_compatibility.xml: open failed: ENOENT (No such file or directory)"
	if line == missingTheme {
		w.themeTrace = true
		_, err := io.WriteString(w.out, "[MIUI] 系统主题兼容配置缺失，继续初始化预览。\n")
		return err
	}
	if w.themeTrace && (strings.HasPrefix(line, "at ") || line == "Caused by: android.system.ErrnoException: open failed: ENOENT (No such file or directory)" || (strings.HasPrefix(line, "... ") && strings.HasSuffix(line, " more"))) {
		return nil
	}
	w.themeTrace = false
	_, err := io.WriteString(w.out, raw)
	return err
}
