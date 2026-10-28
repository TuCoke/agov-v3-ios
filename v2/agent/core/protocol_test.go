package core

import (
	"encoding/json"
	"reflect"
	"testing"

	"autogov1/v2/protocol"
)

func TestLegacyCommandCompatibility(t *testing.T) {
	// 保留老端的零值输入、嵌套 Intent 与信令字段，并允许服务端增加未知字段。
	legacy := []byte(`{"type":"cmd","id":"request1","cmd":"start_activity","x":0,"y":0,"on":false,"intent":{"action":"android.intent.action.VIEW","data":"https://example.org","cats":["DEFAULT"],"extras":{"source":"控制台"},"flags":["NEW_TASK"]},"iceServers":[{"urls":["stun:example.org"]}],"ice":{"candidate":"candidate1"},"futureField":{"version":2}}`)
	var decoded Cmd
	if err := json.Unmarshal(legacy, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ID != "request1" || decoded.Cmd != "start_activity" || decoded.X != 0 || decoded.On || decoded.Intent == nil || decoded.Intent.Extras["source"] != "控制台" || len(decoded.ICEServers) != 1 {
		t.Fatalf("老协议字段发生变化: %+v", decoded)
	}
	// 直接赋值确保类型真正共享，而非继续维护两个相似结构。
	var shared protocol.Cmd = decoded
	encoded, err := json.Marshal(shared)
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip Cmd
	if err := json.Unmarshal(encoded, &roundTrip); err != nil || !reflect.DeepEqual(decoded, roundTrip) {
		t.Fatal("共享协议往返丢字段", err)
	}
}
