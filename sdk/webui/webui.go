package webui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type eventKey struct{ id, name string }

type incoming struct {
	Component string                     `json:"component"`
	Event     string                     `json:"event"`
	Sequence  uint64                     `json:"seq"`
	Partial   bool                       `json:"partial"`
	Applied   uint64                     `json:"applied"`
	Values    map[string]json.RawMessage `json:"values"`
}

type outgoing struct {
	Op       string              `json:"op"`
	ID       string              `json:"id,omitempty"`
	Props    map[string]any      `json:"props,omitempty"`
	Bindings map[string][]string `json:"bindings,omitempty"`
	Partial  bool                `json:"partial,omitempty"`
	Revision uint64              `json:"rev,omitempty"`
}

// Event contains the form values at the time of this interaction.
type Event struct {
	Page      *Page
	Component string
	Name      string
	values    map[string]json.RawMessage
}

func (e *Event) Value(id string) string { return decode[string](e.values[id]) }
func (e *Event) Checked(id string) bool { return decode[bool](e.values[id]) }

type Page struct {
	ctx      context.Context
	out      chan outgoing
	mu       sync.RWMutex
	handlers map[eventKey]func(*Event)
	values   map[string]json.RawMessage
	pending  map[string]uint64
	seq      uint64
	applied  uint64
	revision uint64
	closing  bool
}

func newPage(ctx context.Context) *Page {
	return &Page{
		ctx: ctx, out: make(chan outgoing, 64), handlers: make(map[eventKey]func(*Event)),
		values: make(map[string]json.RawMessage), pending: make(map[string]uint64),
	}
}

func decode[T any](raw json.RawMessage) (value T) {
	_ = json.Unmarshal(raw, &value)
	return
}

// On binds a component event. Register handlers in the project's Bind function.
func (p *Page) On(id, event string, handler func(*Event)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers[eventKey{id, event}] = handler
}

func (p *Page) Value(id string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return decode[string](p.values[id])
}

func (p *Page) Checked(id string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return decode[bool](p.values[id])
}

// Done is closed when the page disconnects or is closed.
func (p *Page) Done() <-chan struct{} { return p.ctx.Done() }

func (p *Page) SetText(id, text string)            { p.set(id, "text", text, false) }
func (p *Page) SetEnabled(id string, enabled bool) { p.set(id, "enabled", enabled, false) }
func (p *Page) SetVisible(id string, visible bool) { p.set(id, "visible", visible, false) }
func (p *Page) SetValue(id, value string)          { p.set(id, "value", value, true) }
func (p *Page) SetChecked(id string, checked bool) { p.set(id, "checked", checked, true) }

func (p *Page) set(id, key string, value any, updatesValue bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closing {
		return
	}
	p.revision++
	if updatesValue {
		p.values[id], _ = json.Marshal(value)
		p.pending[id] = p.revision
	}
	p.enqueue(outgoing{Op: "set", ID: id, Props: map[string]any{key: value}, Revision: p.revision})
}

func (p *Page) Focus(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closing {
		p.enqueue(outgoing{Op: "focus", ID: id})
	}
}

// Close ends the WebUI phase and allows the script's main to run.
func (p *Page) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closing {
		p.closing = true
		p.enqueue(outgoing{Op: "close"})
	}
}
func (p *Page) enqueue(m outgoing) {
	select {
	case p.out <- m:
	case <-p.ctx.Done():
	}
}

func (p *Page) receive(m incoming) {
	p.mu.Lock()
	if m.Sequence <= p.seq || m.Applied < p.applied || m.Applied > p.revision || p.closing {
		p.mu.Unlock()
		return
	}
	p.seq, p.applied = m.Sequence, m.Applied
	for id, rev := range p.pending {
		if rev <= m.Applied {
			delete(p.pending, id)
		}
	}
	if !m.Partial {
		for id := range p.values {
			if p.pending[id] == 0 {
				delete(p.values, id)
			}
		}
	}
	for id, v := range m.Values {
		if p.pending[id] == 0 {
			p.values[id] = v
		}
	}
	handler := p.handlers[eventKey{m.Component, m.Event}]
	var values map[string]json.RawMessage
	if handler != nil {
		values = make(map[string]json.RawMessage, len(p.values))
		for id, value := range p.values {
			values[id] = value
		}
	}
	p.mu.Unlock()
	if handler != nil {
		handler(&Event{Page: p, Component: m.Component, Name: m.Event, values: values})
	}
}

func (p *Page) announce() {
	p.mu.Lock()
	defer p.mu.Unlock()
	bindings := make(map[string][]string)
	for k, h := range p.handlers {
		if h != nil {
			bindings[k.id] = append(bindings[k.id], k.name)
		}
	}
	p.enqueue(outgoing{Op: "init", Bindings: bindings, Partial: true})
}

// Run serves embedded assets and the event bridge on one loopback port.
func Run(assets fs.FS, bind func(*Page), show func(string) error, hide func()) error {
	return RunContext(context.Background(), assets, bind, show, hide)
}

// RunContext also closes the page and listener when its owning debug session stops.
func RunContext(parent context.Context, assets fs.FS, bind func(*Page), show func(string) error, hide func()) error {
	address := "127.0.0.1:0"
	appEntry := runtime.GOOS == "ios"
	if appEntry {
		address = "127.0.0.1:65005"
	}
	return runContext(parent, assets, bind, show, hide, address, appEntry)
}

func runContext(parent context.Context, assets fs.FS, bind func(*Page), show func(string) error, hide func(), address string, appEntry bool) error {
	listener, err := net.Listen("tcp4", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	host := listener.Addr().String()
	origin := "http://" + host
	_, port, _ := net.SplitHostPort(host)
	appHost := net.JoinHostPort("localhost", port)
	var key [24]byte
	if _, err := rand.Read(key[:]); err != nil {
		return err
	}
	token := hex.EncodeToString(key[:])
	entryURL := origin + "/ui.html#autogo=" + token
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	var active atomic.Bool
	finished := make(chan struct{})
	var finishOnce sync.Once
	finish := func() { finishOnce.Do(func() { close(finished) }) }
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == origin },
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))
	mux.HandleFunc("/__autogo/ws", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("token")), []byte(token)) != 1 {
			http.Error(w, "Invalid WebUI session", http.StatusForbidden)
			return
		}
		if !active.CompareAndSwap(false, true) {
			http.Error(w, "WebUI is already open", http.StatusConflict)
			return
		}
		defer active.Store(false)
		socket, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer socket.Close()
		socket.SetReadLimit(256 * 1024)
		pageCtx, pageCancel := context.WithCancel(ctx)
		defer pageCancel()
		stop := context.AfterFunc(pageCtx, func() { _ = socket.Close() })
		defer stop()
		page := newPage(pageCtx)
		go func() {
			defer pageCancel()
			for {
				select {
				case <-pageCtx.Done():
					return
				case message := <-page.out:
					_ = socket.SetWriteDeadline(time.Now().Add(4 * time.Second))
					err := socket.WriteJSON(message)
					if message.Op == "close" {
						_ = socket.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
						finish()
						_ = socket.Close()
						return
					}
					if err != nil {
						return
					}
				}
			}
		}()
		bind(page)
		page.announce()
		for {
			var message incoming
			if err := socket.ReadJSON(&message); err != nil {
				return
			}
			page.receive(message)
		}
	})
	server := http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			// The iOS App opens this fixed URL when it receives the show notification.
			if appEntry && r.URL.Path == "/index.html" && (r.Host == host || r.Host == appHost) &&
				(r.Method == http.MethodGet || r.Method == http.MethodHead) {
				http.Redirect(w, r, entryURL, http.StatusFound)
				return
			}
			if r.Host != host {
				http.Error(w, "Invalid WebUI host", http.StatusForbidden)
				return
			}
			mux.ServeHTTP(w, r)
		}),
	}
	defer server.Close()
	serverError := make(chan error, 1)
	go func() { serverError <- server.Serve(listener) }()
	defer hide()
	if err := show(entryURL); err != nil {
		return err
	}
	select {
	case <-finished:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case err := <-serverError:
		return fmt.Errorf("WebUI server: %w", err)
	}
}
