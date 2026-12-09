package interp

import (
	"go/constant"
	"go/token"
	"reflect"
)

func inferExtremumType(interp *Interpreter, sc *scope, n *node, seen []*node) (*itype, error) {
	for _, arg := range n.child[1:] {
		typ, err := nodeType2(interp, sc, arg, seen)
		if err != nil {
			return nil, err
		}
		if !typ.isComplete() {
			return &itype{incomplete: true}, nil
		}
		arg.typ = typ
		if len(n.child) == 2 && isCall(arg) {
			if arg.child[0].typ, err = nodeType2(interp, sc, arg.child[0], seen); err != nil {
				return nil, err
			}
		}
	}
	check := typecheck{scope: sc}
	return extremumType(n, check.unpackParams(n.child[1:]))
}

func extremumType(n *node, args []param) (*itype, error) {
	name := n.child[0].ident
	var typ *itype
	for _, arg := range args {
		t := arg.Type()
		if t == nil || !t.ordered() {
			return nil, arg.nod.cfgErrorf("invalid argument to %s: %v is not ordered", name, t)
		}
		switch {
		case typ == nil, typ.untyped && !t.untyped:
			typ = t
		case !typ.untyped && !t.untyped:
			if !typ.equals(t) {
				return nil, arg.nod.cfgErrorf("invalid argument to %s: mismatched types %s and %s", name, typ.id(), t.id())
			}
		case typ.untyped && t.untyped:
			if isString(typ.TypeOf()) != isString(t.TypeOf()) {
				return nil, arg.nod.cfgErrorf("invalid argument to %s: mismatched types %s and %s", name, typ.id(), t.id())
			}
			// Untyped numeric kinds grow from int to rune to float.
			if isFloat(t.TypeOf()) || !isFloat(typ.TypeOf()) && t.cat == int32T {
				typ = t
			}
		}
	}
	if typ == nil {
		return nil, n.cfgErrorf("not enough arguments in call to %s", name)
	}
	return typ, nil
}

func (check typecheck) extremum(n *node, args []param) error {
	name := n.child[0].ident
	if n.anc.kind == goStmt || n.anc.kind == deferStmt {
		return n.cfgErrorf("%s discards result of %s", n.anc.kind, name)
	}
	for _, arg := range args {
		if arg.typ == nil && arg.nod.isType(check.scope) {
			return arg.nod.cfgErrorf("invalid argument to %s: need a value, not a type", name)
		}
	}
	typ, err := extremumType(n, args)
	if err != nil {
		return err
	}
	if !typ.untyped {
		rt := typ.TypeOf()
		for _, arg := range args {
			if !arg.Type().untyped {
				continue
			}
			if v := arg.nod.rval; v.IsValid() {
				if c := orderedConstant(v); c != nil && !fitsExtremumConstant(c, rt) {
					return arg.nod.cfgErrorf("cannot use %s as %s in %s", c.ExactString(), typ.id(), name)
				}
			}
			if err := check.convertUntyped(arg.nod, typ); err != nil {
				return err
			}
		}
	}
	n.typ = typ
	return nil
}

func fitsExtremumConstant(c constant.Value, t reflect.Type) bool {
	switch {
	case isUint(t):
		v, ok := constant.Uint64Val(constant.ToInt(c))
		return ok && !reflect.Zero(t).OverflowUint(v)
	case isInt(t):
		v, ok := constant.Int64Val(constant.ToInt(c))
		return ok && !reflect.Zero(t).OverflowInt(v)
	default:
		return representableConst(c, t)
	}
}

func orderedConstant(v reflect.Value) constant.Value {
	if !v.IsValid() || v.CanSet() {
		return nil
	}
	if c := vConstantValue(v); c != nil {
		switch c.Kind() {
		case constant.Int, constant.Float, constant.String:
			return c
		}
		return nil
	}
	switch t := v.Type(); {
	case isUint(t):
		return constant.MakeUint64(v.Uint())
	case isInt(t):
		return constant.MakeInt64(v.Int())
	case isFloat(t):
		return constant.MakeFloat64(v.Float())
	case isString(t):
		return constant.MakeString(v.String())
	}
	return nil
}

func foldExtremum(n *node, least bool) {
	var best constant.Value
	op := token.GTR
	if least {
		op = token.LSS
	}
	for _, arg := range n.child[1:] {
		c := orderedConstant(arg.rval)
		if c == nil || c.Kind() == constant.Unknown {
			return
		}
		if best == nil || constant.Compare(c, op, best) {
			best = c
		}
	}
	rt := n.typ.TypeOf()
	if n.typ.untyped {
		if isFloat(rt) {
			best = constant.ToFloat(best)
		}
		n.rval = reflect.ValueOf(best)
	} else {
		n.rval, _ = (typecheck{}).convertConst(reflect.ValueOf(best), rt)
		if n.rval.Type() != rt {
			n.rval = n.rval.Convert(rt)
		}
	}
	n.gen = nop
	n.findex = notInFrame
}

func _extremum(n *node) {
	typ := n.typ.TypeOf()
	least := n.child[0].ident == bltnMin
	dest := genValueOutput(n, typ)
	next := getExec(n.tnext)
	args := n.child[1:]
	values := make([]func(*frame) reflect.Value, 0, len(args))
	for _, arg := range args {
		if len(args) == 1 && isCall(arg) && arg.child[0].typ.numOut() > 1 {
			for i := 0; i < arg.child[0].typ.numOut(); i++ {
				values = append(values, valueGenerator(arg, arg.findex+i))
			}
		} else {
			convertLiteralValue(arg, typ)
			values = append(values, genValue(arg))
		}
	}
	if isFloat(typ) {
		n.exec = func(f *frame) bltn {
			best := values[0](f).Float()
			for _, value := range values[1:] {
				if least {
					best = min(best, value(f).Float())
				} else {
					best = max(best, value(f).Float())
				}
			}
			r := dest(f)
			if r.Kind() == reflect.Interface {
				v := reflect.New(typ).Elem()
				v.SetFloat(best)
				r.Set(v)
			} else {
				r.SetFloat(best)
			}
			return next
		}
		return
	}
	var less func(reflect.Value, reflect.Value) bool
	switch {
	case isString(typ):
		less = func(a, b reflect.Value) bool { return a.String() < b.String() }
	case isUint(typ):
		less = func(a, b reflect.Value) bool { return a.Uint() < b.Uint() }
	default:
		less = func(a, b reflect.Value) bool { return a.Int() < b.Int() }
	}
	n.exec = func(f *frame) bltn {
		best := values[0](f)
		for _, value := range values[1:] {
			v := value(f)
			if least && less(v, best) || !least && less(best, v) {
				best = v
			}
		}
		dest(f).Set(best)
		return next
	}
}

func _clear(n *node) {
	value := genValue(n.child[1])
	next := getExec(n.tnext)
	// Capture the collection header before starting the goroutine or registering the defer.
	snapshot := func(f *frame) reflect.Value {
		v := value(f)
		copy := reflect.New(v.Type()).Elem()
		copy.Set(v)
		return copy
	}
	switch n.anc.kind {
	case goStmt:
		n.exec = func(f *frame) bltn {
			go snapshot(f).Clear()
			return next
		}
	case deferStmt:
		genBuiltinDeferWrapper(n, []func(*frame) reflect.Value{snapshot}, nil, func(args []reflect.Value) []reflect.Value {
			args[0].Clear()
			return nil
		})
	default:
		n.exec = func(f *frame) bltn {
			value(f).Clear()
			return next
		}
	}
}
