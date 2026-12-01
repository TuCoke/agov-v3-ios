package vdisplay

import (
	"bytes"
	"testing"
)

func TestPreviewStderr(t *testing.T) {
	var out bytes.Buffer
	w := previewStderr{out: &out}
	const input = "java.io.FileNotFoundException: /data/system/theme_config/theme_compatibility.xml: open failed: ENOENT (No such file or directory)\r\n\tat theme.load()\nCaused by: android.system.ErrnoException: open failed: ENOENT (No such file or directory)\n\tat io.open()\n\t... 21 more\njava.lang.SecurityException: INJECT_EVENTS\n\tat input.send()"
	for _, b := range []byte(input) {
		if _, err := w.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.flush(); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "[MIUI] 系统主题兼容配置缺失，继续初始化预览。\njava.lang.SecurityException: INJECT_EVENTS\n\tat input.send()" {
		t.Fatalf("%q", got)
	}
}
