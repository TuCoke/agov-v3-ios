package app

import "testing"

func TestLaunchDoesNotQuarantineNextSession(t *testing.T) {
	for _, cmd := range []string{"open_app", "device.open_app"} {
		if !selfCorrectingCommand(cmd) {
			t.Fatalf("%s 不应永久隔离下一会话", cmd)
		}
	}
	for _, cmd := range []string{"tap", "text", "open_url", "device.tap", "device.text"} {
		if selfCorrectingCommand(cmd) {
			t.Fatalf("%s 不能放开重复业务写保护", cmd)
		}
	}
}
