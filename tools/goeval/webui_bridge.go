package main

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"reflect"
	"strings"
	"sync/atomic"
	"testing/fstest"

	"autogov.dev/goeval/yaegi/interp"

	webui "autogov.dev/goeval/webui/runtime"
)

const debugWebUIPackage = "autogo.local/webuibridge"

type uiEvent struct {
	id, name string
	handled  chan struct{}
}

type debugWebUI struct {
	context  context.Context
	assets   fs.FS
	show     func(string) error
	hide     func()
	page     atomic.Pointer[webui.Page]
	keys     [][2]string
	events   chan uiEvent
	result   chan error
	previous chan struct{}
}

func debugWebUIExports(ctx context.Context, files fs.FS) interp.Exports {
	if _, err := fs.Stat(files, "webui/ui.html"); err != nil {
		return nil
	}
	assets, err := fs.Sub(files, "webui")
	if err != nil {
		return nil
	}
	show, hide := debugWebUIWindow()
	b := &debugWebUI{context: ctx, assets: assets, show: show, hide: hide, events: make(chan uiEvent), result: make(chan error, 1)}
	return interp.Exports{debugWebUIPackage + "/webuibridge": {
		"Register": reflect.ValueOf(b.register),
		"Open":     reflect.ValueOf(b.open),
		"Next":     reflect.ValueOf(b.next),
		"Value": reflect.ValueOf(func(id string) string {
			if p := b.activePage(); p != nil {
				return p.Value(id)
			}
			return ""
		}),
		"Checked": reflect.ValueOf(func(id string) bool {
			if p := b.activePage(); p != nil {
				return p.Checked(id)
			}
			return false
		}),
		"SetText": reflect.ValueOf(func(id, v string) {
			if p := b.activePage(); p != nil {
				p.SetText(id, v)
			}
		}),
		"SetEnabled": reflect.ValueOf(func(id string, v bool) {
			if p := b.activePage(); p != nil {
				p.SetEnabled(id, v)
			}
		}),
		"SetVisible": reflect.ValueOf(func(id string, v bool) {
			if p := b.activePage(); p != nil {
				p.SetVisible(id, v)
			}
		}),
		"SetValue": reflect.ValueOf(func(id, v string) {
			if p := b.activePage(); p != nil {
				p.SetValue(id, v)
			}
		}),
		"SetChecked": reflect.ValueOf(func(id string, v bool) {
			if p := b.activePage(); p != nil {
				p.SetChecked(id, v)
			}
		}),
		"Focus": reflect.ValueOf(func(id string) {
			if p := b.activePage(); p != nil {
				p.Focus(id)
			}
		}),
		"Close": reflect.ValueOf(func() {
			if p := b.activePage(); p != nil {
				p.Close()
			}
		}),
		"Done": reflect.ValueOf(ctx.Done),
	}}
}

func (b *debugWebUI) activePage() *webui.Page {
	p := b.page.Load()
	if p == nil {
		return nil
	}
	select {
	case <-p.Done():
		return nil
	default:
		return p
	}
}

func (b *debugWebUI) register(id, name string) { b.keys = append(b.keys, [2]string{id, name}) }

func (b *debugWebUI) open() {
	go func() {
		b.result <- webui.RunContext(b.context, b.assets, func(p *webui.Page) {
			b.page.Store(p)
			for _, key := range b.keys {
				p.On(key[0], key[1], b.deliver)
			}
		}, b.show, b.hide)
	}()
}

// Keep all interpreted handlers on the interpreter's own thread. The network
// reader waits until the handler returns so a breakpoint cannot advance its form state.
func (b *debugWebUI) deliver(event *webui.Event) {
	reply := uiEvent{id: event.Component, name: event.Name, handled: make(chan struct{})}
	select {
	case b.events <- reply:
	case <-event.Page.Done():
		return
	}
	select {
	case <-reply.handled:
	case <-event.Page.Done():
	}
}

func (b *debugWebUI) next() (string, string, error) {
	if b.previous != nil {
		close(b.previous)
		b.previous = nil
	}
	select {
	case event := <-b.events:
		b.previous = event.handled
		return event.id, event.name, nil
	case err := <-b.result:
		if errors.Is(err, context.Canceled) {
			err = nil
		}
		return "", "", err
	case <-b.context.Done():
		return "", "", nil
	}
}

func addWebUIProject(files fstest.MapFS, contents map[string][]byte) error {
	if _, ok := contents["webui/ui.html"]; !ok {
		return nil
	}
	hasBind := false
	for name, data := range contents {
		if name == "webui/ui.html" || strings.HasPrefix(name, "webui/static/") {
			if fs.ValidPath(name) {
				files[name] = &fstest.MapFile{Data: data}
			}
			continue
		}
		base := path.Base(name)
		if path.Dir(name) != "webui" || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") ||
			!strings.HasSuffix(base, ".go") || strings.HasSuffix(base, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, data, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "Bind" {
				hasBind = true
			}
		}
	}
	source := debugWebUIEntrypoint
	if hasBind {
		source = strings.ReplaceAll(source, "// AUTOGO_PROJECT_BIND", debugWebUIProjectBind)
	} else {
		source = strings.Replace(source, `projectUI "autogov.dev/goeval/webui"`, "", 1)
	}
	files["src/app/autogo_webui_debug_.go"] = &fstest.MapFile{Data: []byte(source)}
	return nil
}

const debugWebUIProjectBind = `projectUI.Bind(debugPage{}, func(id, event string, fn func()) {
	handlers[[2]string{id, event}] = fn
	bridge.Register(id, event)
})`

const debugWebUIEntrypoint = `package main

import (
	"fmt"
	"os"
	projectUI "autogov.dev/goeval/webui"
	bridge "autogo.local/webuibridge"
)

type debugPage struct{}
func (debugPage) Value(id string) string { return bridge.Value(id) }
func (debugPage) Checked(id string) bool { return bridge.Checked(id) }
func (debugPage) SetText(id, value string) { bridge.SetText(id,value) }
func (debugPage) SetEnabled(id string, value bool) { bridge.SetEnabled(id,value) }
func (debugPage) SetVisible(id string, value bool) { bridge.SetVisible(id,value) }
func (debugPage) SetValue(id, value string) { bridge.SetValue(id,value) }
func (debugPage) SetChecked(id string, value bool) { bridge.SetChecked(id,value) }
func (debugPage) Focus(id string) { bridge.Focus(id) }
func (debugPage) Close() { bridge.Close() }
func (debugPage) Done() <-chan struct{} { return bridge.Done() }

func init() {
	handlers := map[[2]string]func(){}
	// AUTOGO_PROJECT_BIND
	bridge.Open()
	for {
		id, event, err := bridge.Next()
		if err != nil { fmt.Fprintln(os.Stderr, "AutoGo WebUI:", err); return }
		if id == "" { return }
		if fn := handlers[[2]string{id, event}]; fn != nil { fn() }
	}
}
`
