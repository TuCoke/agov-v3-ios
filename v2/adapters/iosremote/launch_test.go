package iosremote

import (
	"autogov1/v2/protocol"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLaunchChecksWithoutReplay(t *testing.T) {
	for _, match := range []bool{true, false} {
		t.Run(map[bool]string{true: "延迟确认", false: "未达标"}[match], func(t *testing.T) {
			launches, queries := 0, 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var q struct {
					Method string `json:"method"`
				}
				json.NewDecoder(r.Body).Decode(&q)
				var data any = map[string]any{}
				if q.Method == "app.launch" {
					launches++
				}
				if q.Method == "app.foreground" {
					queries++
					data = "com.apple.springboard"
					if match && queries > 1 {
						data = "com.apple.weather"
					}
				}
				json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": data})
			}))
			defer srv.Close()
			c, _ := New(srv.URL, "test")
			ctx, cancel := context.WithTimeout(context.Background(), 650*time.Millisecond)
			defer cancel()
			_, e := c.execute(ctx, protocol.Cmd{Cmd: "open_app", Pkg: "com.apple.weather"})
			if launches != 1 || queries < 2 {
				t.Fatalf("不能重放启动: launches=%d queries=%d", launches, queries)
			}
			if match && e != nil {
				t.Fatal(e)
			}
			if !match && (e == nil || unknown(e) || !strings.Contains(e.Error(), "com.apple.springboard")) {
				t.Fatalf("未达标必须明确失败且保留实际前台: %v", e)
			}
		})
	}
}
