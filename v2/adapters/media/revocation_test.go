package webrtc

import "testing"

// 撤销后的旧流回调不能删除同设备的新流；无需真实网络即可表达这一不变量。
// 本批仅编写，不运行。
func TestRetiredStreamCannotDeleteReplacement(t *testing.T) {
	old := &deviceStream{deviceID: "phone", subs: make(map[Viewer]*subscriber)}
	g := &Gateway{streams: map[string]*deviceStream{"phone": old}}
	g.RevokeDevice("phone")
	if !old.retired {
		t.Fatal("旧流未失效")
	}
	replacement := &deviceStream{deviceID: "phone", subs: make(map[Viewer]*subscriber)}
	g.streams["phone"] = replacement
	g.dropStreamIfEmpty(old)
	if g.streams["phone"] != replacement {
		t.Fatal("旧关闭回调删除了新流")
	}
}
