package protocol

import "testing"

// 升级通道必须绕开"新版本才有的能力"门槛,否则旧内核永远升不上来。
// 线上实测过这个死锁:设备能连、能投屏,但 self_update 也被
// "设备未声明写入栅栏能力" 拒掉,整批 v1 内核因此无法升级。
func TestIsAgentMaintenance(t *testing.T) {
	if !IsAgentMaintenance(Cmd{Cmd: "self_update"}) {
		t.Fatal("self_update 必须被认作维护命令:它是把设备带到新版本的唯一通道")
	}
	for _, name := range []string{"tap", "swipe", "key", "text", "touch", "shell", "ime_on", "kernel_info", ""} {
		if IsAgentMaintenance(Cmd{Cmd: name}) {
			t.Fatalf("%q 不应被当作维护命令:它没有「装完就不回来」的语义", name)
		}
	}
}

// 维护命令和输入帧是两类不同的例外,不能互相吞并:
// 前者绕开能力门槛,后者绕开回执与排队。
func TestMaintenanceIsNotInputFrame(t *testing.T) {
	if IsInputFrame(Cmd{Cmd: "self_update"}) {
		t.Fatal("self_update 不是输入帧")
	}
	if IsAgentMaintenance(Cmd{Cmd: "touch"}) {
		t.Fatal("touch 不是维护命令")
	}
}
