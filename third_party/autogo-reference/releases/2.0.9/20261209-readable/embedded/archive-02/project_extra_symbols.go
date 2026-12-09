package main

import "reflect"

// Symbols is the extension table used by project-specific yaegi extract files.
var Symbols = map[string]map[string]reflect.Value{}

func getProjectExtraSymbols() map[string]map[string]reflect.Value {
	return Symbols
}
