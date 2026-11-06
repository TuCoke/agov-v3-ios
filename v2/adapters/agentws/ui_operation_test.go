package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	proto "autogov1/v2/protocol/compat"
	"github.com/gorilla/websocket"
)

// Operation 与 MCP 使用同一条设备连接，但各自的请求只能消费匹配 ID 的控件树。
func TestUIDumpOperationAndMCPCaptureDoNotConsumeEachOther(t *testing.T) {
	peers := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err == nil {
			peers <- peer
		}
	}))
	defer srv.Close()
	wire, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer wire.Close()
	peer := <-peers
	defer peer.Close()
	h := New()
	d := &Device{ID: "phone", conn: NewSafeConn(peer)}
	h.devices[d.ID] = d
	queryDone := make(chan OpReply, 1)
	queryErr := make(chan error, 1)
	go func() {
		reply, err := h.QueryContext(context.Background(), d.ID, &proto.Cmd{Cmd: "ui_dump"}, 3*time.Second)
		queryDone <- reply
		queryErr <- err
	}()
	_ = wire.SetReadDeadline(time.Now().Add(3 * time.Second))
	var query proto.Cmd
	if err := wire.ReadJSON(&query); err != nil {
		t.Fatal(err)
	}
	captureDone := make(chan json.RawMessage, 1)
	captureErr := make(chan error, 1)
	go func() { nodes, err := h.CaptureUITree(d.ID, 3*time.Second); captureDone <- nodes; captureErr <- err }()
	var capture proto.Cmd
	if err := wire.ReadJSON(&capture); err != nil {
		t.Fatal(err)
	}
	captureNodes := json.RawMessage(`[{"text":"MCP"}]`)
	if h.DeliverOpResult(d, capture.ID, true, "控件树", captureNodes, "returned") {
		t.Fatal("操作消费了 MCP 的回执")
	}
	if !h.OnUITree(d.ID, capture.ID, captureNodes) {
		t.Fatal("MCP 没有收到自己的回执")
	}
	queryNodes := json.RawMessage(`[{"text":"JS"}]`)
	if !h.DeliverOpResult(d, query.ID, true, "控件树", queryNodes, "returned") {
		t.Fatal("JS 操作的 ui_result 未能匹配")
	}
	if err := <-queryErr; err != nil {
		t.Fatal(err)
	}
	if reply := <-queryDone; !reply.OK || string(reply.Data) != string(queryNodes) {
		t.Fatal("操作控件树内容不正确")
	}
	if err := <-captureErr; err != nil {
		t.Fatal(err)
	}
	if nodes := <-captureDone; string(nodes) != string(captureNodes) {
		t.Fatal("MCP 控件树内容不正确")
	}
}
