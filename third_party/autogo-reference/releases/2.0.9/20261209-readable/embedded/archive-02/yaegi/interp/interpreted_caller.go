package interp

import (
	"reflect"
	"runtime"
)

// isRuntimeCallerFunc reports whether v is the standard library runtime.Caller.
func isRuntimeCallerFunc(v reflect.Value) bool {
	if !v.IsValid() || v.Kind() != reflect.Func {
		return false
	}
	return v.Pointer() == reflect.ValueOf(runtime.Caller).Pointer()
}

func posFromNode(interp *Interpreter, n *node) (uintptr, string, int, bool) {
	if n == nil || interp == nil {
		return 0, "", 0, false
	}
	p := interp.fset.Position(n.pos)
	if !p.IsValid() {
		return 0, "", 0, false
	}
	return 0, p.Filename, p.Line, true
}

// interpretedCallerPos emulates runtime.Caller for interpreted code.
// f is the caller's frame (the function containing the runtime.Caller invocation).
// callNode is the AST node of the runtime.Caller(...) call (skip 0).
func interpretedCallerPos(f *frame, skip int, callNode *node, interp *Interpreter) (uintptr, string, int, bool) {
	if skip < 0 {
		return 0, "", 0, false
	}
	if skip == 0 {
		return posFromNode(interp, callNode)
	}
	fr := f
	for i := 1; i < skip; i++ {
		if fr == nil {
			return 0, "", 0, false
		}
		fr = fr.anc
	}
	if fr == nil || fr.callSite == nil {
		return 0, "", 0, false
	}
	return posFromNode(interp, fr.callSite)
}

// binCallOrInterpretedCaller runs a binary call, or emulates runtime.Caller using the interpreted stack.
func binCallOrInterpretedCaller(f *frame, n *node, c0 *node, value func(*frame) reflect.Value, values []func(*frame) reflect.Value, l int, getMapType func(*itype) reflect.Type, callFn func(reflect.Value, []reflect.Value) []reflect.Value) []reflect.Value {
	in := make([]reflect.Value, l)
	for i, v := range values {
		in[i] = getBinValue(getMapType, v, f)
	}
	if c0.typ == nil || c0.typ.rtype == nil {
		return callFn(value(f), in)
	}
	ft := c0.typ.rtype
	if isRuntimeCallerFunc(c0.rval) && l == 1 && ft.NumIn() == 1 && ft.NumOut() == 4 {
		skip := int(in[0].Int())
		pc, file, line, ok := interpretedCallerPos(f, skip, n, n.interp)
		return []reflect.Value{reflect.ValueOf(pc), reflect.ValueOf(file), reflect.ValueOf(line), reflect.ValueOf(ok)}
	}
	return callFn(value(f), in)
}
