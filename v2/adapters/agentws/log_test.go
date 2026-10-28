package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"autogov1/v2/core/identity/access"
	"autogov1/v2/protocol/compat"
)

func logScope(t *testing.T, resolve func(string) (string, string)) {
	t.Helper()
	oldScope, oldTenant := DeviceScopeResolver, TenantResolver
	DeviceScopeResolver = resolve
	TenantResolver = func(id string) string { tenant, _ := resolve(id); return tenant }
	t.Cleanup(func() { DeviceScopeResolver, TenantResolver = oldScope, oldTenant })
}

func reader(tenant, user string, scope perm.Scope, groups ...string) *Client {
	return &Client{tenantID: tenant, identity: perm.Identity{
		TenantID: tenant, UserID: user, Role: perm.RoleViewer, Scope: scope, Groups: groups,
	}}
}

func TestLogVisibility(t *testing.T) {
	logScope(t, func(id string) (string, string) {
		if id == "phone" {
			return "a", "sales"
		}
		return "", ""
	})
	deviceLog := proto.LogEntry{TenantID: "a", DeviceID: "phone"}
	for _, tc := range []struct {
		name   string
		client *Client
		entry  proto.LogEntry
		want   bool
	}{
		{"same tenant", reader("a", "alice", perm.ScopeAll), deviceLog, true},
		{"other tenant", reader("b", "bob", perm.ScopeAll), deviceLog, false},
		{"allowed group", reader("a", "alice", perm.ScopeGroup, "sales"), deviceLog, true},
		{"other group", reader("a", "alice", perm.ScopeGroup, "finance"), deviceLog, false},
		{"unknown owner", reader("a", "alice", perm.ScopeAll), proto.LogEntry{DeviceID: "phone"}, false},
		{"deleted device", reader("a", "alice", perm.ScopeAll), proto.LogEntry{TenantID: "a", DeviceID: "deleted"}, false},
		{"system log", reader("a", "alice", perm.ScopeAll), proto.LogEntry{}, false},
		{"tenant event", reader("a", "alice", perm.ScopeAll), proto.LogEntry{TenantID: "a"}, true},
		{"tenant event restricted", reader("a", "alice", perm.ScopeGroup, "sales"), proto.LogEntry{TenantID: "a"}, false},
		{"own event", reader("a", "alice", perm.ScopeGroup, "sales"), proto.LogEntry{TenantID: "a", ActorID: "alice"}, true},
		{"other user event", reader("a", "bob", perm.ScopeAll), proto.LogEntry{TenantID: "a", ActorID: "alice"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.client.visibleLog(tc.entry); got != tc.want {
				t.Fatalf("visible=%v want %v", got, tc.want)
			}
		})
	}
}

func TestHistoryRetainsOriginalTenantAfterTransfer(t *testing.T) {
	owner := "a"
	logScope(t, func(string) (string, string) { return owner, "sales" })
	h := New()
	h.Logf("phone", "info", "old tenant content")
	if got := len(h.logsFor(reader("a", "alice", perm.ScopeAll))); got != 1 {
		t.Fatalf("initial history=%d", got)
	}
	owner = "b"
	for _, tenant := range []string{"a", "b"} {
		if got := len(h.logsFor(reader(tenant, "user", perm.ScopeAll))); got != 0 {
			t.Fatalf("tenant %s received %d old events", tenant, got)
		}
	}
	h.Logf("phone", "info", "new tenant content")
	logs := h.logsFor(reader("b", "bob", perm.ScopeAll))
	if len(logs) != 1 || logs[0].Text != "new tenant content" {
		t.Fatalf("unexpected history: %+v", logs)
	}
}

func TestHistoryFiltersAndKeepsBufferBounded(t *testing.T) {
	logScope(t, func(string) (string, string) { return "a", "sales" })
	h := New()
	for i := 0; i < logBufMax+2; i++ {
		h.Logf("phone", "info", "event %d", i)
	}
	if len(h.logBuf) != logBufMax {
		t.Fatalf("buffer=%d", len(h.logBuf))
	}
	if got := len(h.logsFor(reader("b", "bob", perm.ScopeAll))); got != 0 {
		t.Fatalf("cross-tenant history=%d", got)
	}
	if got := len(h.logsFor(reader("a", "alice", perm.ScopeGroup, "finance"))); got != 0 {
		t.Fatalf("cross-group history=%d", got)
	}
}

func TestLogMetadataDoesNotChangeWirePayload(t *testing.T) {
	b, err := json.Marshal(proto.LogEntry{TenantID: "secret-tenant", ActorID: "secret-user", Text: "hello", Level: "info", Time: "12:00:00"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "secret") {
		t.Fatalf("internal metadata leaked: %s", b)
	}
	var decoded proto.LogEntry
	if err := json.Unmarshal([]byte(`{"tenantId":"forged","actorId":"forged","text":"hello"}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.TenantID != "" || decoded.ActorID != "" {
		t.Fatal("untrusted payload supplied delivery metadata")
	}
}

func TestDeviceVisibilityFailsClosedWithoutResolvers(t *testing.T) {
	oldScope, oldTenant := DeviceScopeResolver, TenantResolver
	DeviceScopeResolver, TenantResolver = nil, nil
	t.Cleanup(func() { DeviceScopeResolver, TenantResolver = oldScope, oldTenant })
	if reader("a", "alice", perm.ScopeAll).visibleTo("phone") {
		t.Fatal("device visible without resolver")
	}
}

func TestLiveAndReplayUseSameAuthorization(t *testing.T) {
	logScope(t, func(string) (string, string) { return "a", "sales" })
	for _, tc := range []struct {
		name    string
		client  *Client
		allowed bool
	}{
		{"owner", reader("a", "alice", perm.ScopeAll), true},
		{"other tenant", reader("b", "bob", perm.ScopeAll), false},
		{"other group", reader("a", "charlie", perm.ScopeGroup, "finance"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			peers := make(chan *websocket.Conn, 1)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err == nil {
					peers <- conn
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
			tc.client.conn = NewSafeConn(peer)
			h := New()
			h.clients[tc.client] = true
			// 每次发送后追加标记，确定性检查被拒绝的消息没有发出，
			// 避免依靠读取超时来判断隔离是否生效。
			for _, replay := range []bool{false, true} {
				if replay {
					h.sendLogsTo(tc.client)
				} else {
					h.Logf("phone", "info", "private content")
				}
				if err := tc.client.Send(proto.ServerMsg{Type: "marker"}); err != nil {
					t.Fatal(err)
				}
				if err := wire.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
					t.Fatal(err)
				}
				var msg proto.ServerMsg
				if err := wire.ReadJSON(&msg); err != nil {
					t.Fatal(err)
				}
				if !tc.allowed {
					if msg.Type != "marker" {
						t.Fatalf("unauthorized payload: %+v", msg)
					}
					continue
				}
				want := "log"
				if replay {
					want = "logs"
				}
				if msg.Type != want {
					t.Fatalf("message=%s want %s", msg.Type, want)
				}
				if err := wire.ReadJSON(&msg); err != nil {
					t.Fatal(err)
				}
				if msg.Type != "marker" {
					t.Fatalf("unexpected extra payload: %+v", msg)
				}
			}
		})
	}
}
