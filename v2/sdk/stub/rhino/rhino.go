// Package rhino provides named JavaScript scopes.
package rhino

import (
	"gomaton.dev/sdk/js"
	"sync"
)

var scopes = struct {
	sync.Mutex
	values map[string]*js.Context
}{values: make(map[string]*js.Context)}

func Eval(contextID, source string) string { var r0 string; return r0 }

func EvalWithError(contextID, source string) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Close(contextID string) error { var r0 error; return r0 }
