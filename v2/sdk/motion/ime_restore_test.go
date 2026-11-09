package motion

import (
	"errors"
	"strings"
	"testing"
)

func TestRestoreIMEVerifiesActualSetting(t *testing.T) {
	const previous = "com.example.keyboard/.InputService"
	for _, test := range []struct {
		name                                          string
		setWorks, fallbackWorks, readFails, wantError bool
		wantFallback                                  int
	}{
		{name: "正常切回后不重复写设置", setWorks: true},
		{name: "仍是ADB输入法时必须执行兜底", fallbackWorks: true, wantFallback: 1},
		{name: "两路都假成功不能确认恢复", wantError: true, wantFallback: 1},
		{name: "读不到实际值不能确认恢复", readFails: true, wantError: true, wantFallback: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			current, fallback := adbIMEID, 0
			err := restoreIME(previous, func(command string) (string, error) {
				switch {
				case strings.HasPrefix(command, "ime set "):
					if test.setWorks {
						current = previous
					}
				case strings.HasPrefix(command, "settings put "):
					fallback++
					if test.fallbackWorks {
						current = previous
					}
				default:
					if test.readFails {
						return "", errors.New("读取失败")
					}
					return current + "\n", nil
				}
				return "命令返回成功", nil
			})
			if (err != nil) != test.wantError || fallback != test.wantFallback {
				t.Fatal("实际输入法没有正确核对", err, fallback)
			}
		})
	}
}
