package js

// Context is an isolated Rhino scope tied to the bridge connection that created it.
type Context struct {
	id         string
	generation uint32
}

// OpenContext creates a fresh scope. The supplied ID identifies the caller's context.
func OpenContext(id string) (*Context, error) { var r0 *Context; var r1 error; return r0, r1 }

// Eval evaluates source in the scope and preserves globals for subsequent calls.
func (c *Context) Eval(source string) (string, error) { var r0 string; var r1 error; return r0, r1 }

// Close removes the scope. A new context with the same ID starts with fresh globals.
func (c *Context) Close() error { var r0 error; return r0 }
