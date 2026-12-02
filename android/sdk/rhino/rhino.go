//go:build android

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

func Eval(contextID, source string) string {
	value, err := EvalWithError(contextID, source)
	if err != nil {
		return "err " + err.Error()
	}
	return value
}

func EvalWithError(contextID, source string) (string, error) {
	scopes.Lock()
	defer scopes.Unlock()
	scope := scopes.values[contextID]
	if scope == nil {
		id := contextID
		if id == "" {
			id = "default"
		}
		var err error
		scope, err = js.OpenContext(id)
		if err != nil {
			return "", err
		}
		scopes.values[contextID] = scope
	}
	return scope.Eval(source)
}

func Close(contextID string) error {
	scopes.Lock()
	defer scopes.Unlock()
	scope := scopes.values[contextID]
	delete(scopes.values, contextID)
	if scope == nil {
		return nil
	}
	return scope.Close()
}
