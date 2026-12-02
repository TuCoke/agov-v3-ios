package webui

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gorilla/websocket"
)

func TestBrowserEventRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var hidden bool
	done := make(chan (<-chan struct{}), 1)
	events := make(chan [2]string, 4)
	bind := func(p *Page) {
		done <- p.Done()
		p.On("save", "click", func(e *Event) {
			events <- [2]string{e.Value("field"), fmt.Sprint(e.Checked("on"))}
			if e.Value("field") == "accepted" {
				p.Close()
			}
		})
		p.SetText("title", "Hi")
		p.SetEnabled("save", true)
		p.SetVisible("field", true)
		p.SetValue("field", "draft")
		p.SetChecked("on", true)
		p.Focus("field")
	}
	show := func(entry string) error {
		u, err := url.Parse(entry)
		if err != nil {
			return err
		}
		h := http.Header{"Origin": []string{"http://" + u.Host}}
		endpoint := "ws://" + u.Host + "/__autogo/ws?token="
		_, resp, err := websocket.DefaultDialer.DialContext(ctx, endpoint+"wrong", h)
		if resp != nil {
			resp.Body.Close()
		}
		if err == nil || resp == nil || resp.StatusCode != 403 {
			return fmt.Errorf("bad token response: %v", resp)
		}
		ws, _, err := websocket.DefaultDialer.DialContext(ctx, endpoint+strings.TrimPrefix(u.Fragment, "autogo="), h)
		if err != nil {
			return err
		}
		defer ws.Close()
		deadline, _ := ctx.Deadline()
		ws.SetReadDeadline(deadline)
		ws.SetWriteDeadline(deadline)
		for _, want := range []outgoing{
			{Op: "set", ID: "title", Props: map[string]any{"text": "Hi"}, Revision: 1},
			{Op: "set", ID: "save", Props: map[string]any{"enabled": true}, Revision: 2},
			{Op: "set", ID: "field", Props: map[string]any{"visible": true}, Revision: 3},
			{Op: "set", ID: "field", Props: map[string]any{"value": "draft"}, Revision: 4},
			{Op: "set", ID: "on", Props: map[string]any{"checked": true}, Revision: 5},
			{Op: "focus", ID: "field"}, {Op: "init", Partial: true, Bindings: map[string][]string{"save": {"click"}}},
		} {
			var got outgoing
			if err := ws.ReadJSON(&got); err != nil {
				return err
			}
			if !reflect.DeepEqual(got, want) {
				return fmt.Errorf("packet %+v, want %+v", got, want)
			}
		}
		for _, msg := range []string{
			`{"component":"save","event":"click","seq":1,"applied":0,"values":{"field":"stale","on":false}}`,
			`{"component":"save","event":"click","seq":1,"applied":0}`,
			`{"component":"save","event":"click","seq":2,"applied":6}`,
			`{"component":"save","event":"click","seq":2,"applied":5,"values":{"field":"accepted","on":false}}`,
		} {
			if err := ws.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
				return err
			}
		}
		var closePacket outgoing
		if err := ws.ReadJSON(&closePacket); err != nil {
			return err
		}
		if closePacket.Op != "close" {
			return fmt.Errorf("expected close, got %+v", closePacket)
		}
		return nil
	}
	if err := RunContext(ctx, fstest.MapFS{}, bind, show, func() { hidden = true }); err != nil {
		t.Fatal(err)
	}
	if !hidden || len(events) != 2 {
		t.Fatalf("hidden=%t events=%d", hidden, len(events))
	}
	if a, b := <-events, <-events; a != [2]string{"draft", "true"} || b != [2]string{"accepted", "false"} {
		t.Fatal(a, b)
	}
	select {
	case <-<-done:
	case <-ctx.Done():
		t.Fatal("page context remained open")
	}
}
