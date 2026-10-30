package protocol

import "testing"

// 升级必须经过正常写入准入，不能被分到输入帧、观察或控制信令快车道。
func TestSelfUpdateUsesWriteAdmission(t *testing.T) {
	cmd := Cmd{Cmd: "self_update"}
	if IsInputFrame(cmd) || IsObservation(cmd) || IsControlSignal(cmd.Cmd) {
		t.Fatal("self_update 不能绕过设备写入准入")
	}
}
