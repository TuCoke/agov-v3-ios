//go:build android

package js

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"gomaton.dev/sdk/internal/bridge"
)

// Context is an isolated Rhino scope tied to the bridge connection that created it.
type Context struct {
	id         string
	generation uint32
}

// OpenContext creates a fresh scope. The supplied ID identifies the caller's context.
func OpenContext(id string) (*Context, error) {
	if !utf8.ValidString(id) || id == "" || len(id) > 512 || len(utf16.Encode([]rune(id))) > 128 {
		return nil, fmt.Errorf("js: invalid context ID")
	}
	encodedID := base64.StdEncoding.EncodeToString([]byte(id))
	reply, generation, ok := bridge.ExecAt("js.open.scope "+encodedID, 0)
	if !ok {
		return nil, scopeError(reply)
	}
	key := strings.TrimPrefix(reply, "ok ")
	if token, err := strconv.ParseUint(key, 10, 64); err != nil || token == 0 || generation == 0 {
		return nil, fmt.Errorf("js: invalid scope reply %q", reply)
	}
	return &Context{id: key, generation: generation}, nil
}

// Eval evaluates source in the scope and preserves globals for subsequent calls.
func (c *Context) Eval(source string) (string, error) {
	if c == nil || c.generation == 0 {
		return "", fmt.Errorf("js: invalid context")
	}
	reply, _, ok := bridge.ExecAt("js.eval.scope "+c.id+" "+base64.StdEncoding.EncodeToString([]byte(source)), c.generation)
	if !ok {
		return "", scopeError(reply)
	}
	return strings.TrimPrefix(reply, "ok "), nil
}

// Close removes the scope. A new context with the same ID starts with fresh globals.
func (c *Context) Close() error {
	if c == nil || c.generation == 0 {
		return fmt.Errorf("js: invalid context")
	}
	reply, _, ok := bridge.ExecAt("js.close.scope "+c.id, c.generation)
	if !ok {
		return scopeError(reply)
	}
	return nil
}

func scopeError(reply string) error {
	if reply == "" {
		reply = "bridge unavailable"
	}
	return fmt.Errorf("js: %s", strings.TrimPrefix(reply, "err "))
}
