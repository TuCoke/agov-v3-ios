package interp

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestGo121Builtins(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      any
	}{
		{"constants", `const x = min(7, 9, 3); const y = max(x, 2.5); var a [x]int; func run() float64 { return y + float64(len(a)) }`, 6.0},
		{"float32 literal", `func run() float32 { x := float32(5); return min(x, x + 1, 3) }`, float32(3)},
		{"int assignment", `func run() int { x := 3; x = min(x+1, 7); return x }`, 4},
		{"named", `type Size float32; func run() Size { var x Size = 4; return max(x, 6, x+1) }`, float32(6)},
		{"string", `func run() string { x := "ab"; return max(x, "aa", "af") }`, "af"},
		{"uint64", `func run() uint64 { x := uint64(1) << 63; return max(x, x+3) }`, uint64(1)<<63 | 3},
		{"tuple", `func bounds() (int, int) { return 6, 2 }; func run() int { return min(bounds()) }`, 2},
		{"package varahead", `var x = min(bounds()); func bounds() (int, int) { return 6, 2 }; func run() int { return x }`, 2},
		{"shadow", `func run() int { min := func(a, b int) int { return a + b }; return min(4, 8) }`, 12},
		{"generic", `func limit[T ~int | ~float32](x, y T) T { return min(x, y) }; func run() float32 { return limit(float32(9), float32(3)) }`, float32(3)},
		{"clear map", `func run() int { type M map[float64]int; m := M{0: 3}; m[math.NaN()] = 5; alias := m; clear(m); var nilMap M; clear(nilMap); return len(alias) }`, 0},
		{"clear slice", `func run() int { a := []int{1,2,3}; clear(a[:2]); var s []int; clear(s); return 100*a[0] + 10*a[1] + a[2] }`, 3},
		{"deferred clear", `func delayed(a, b []int) { defer clear(a); a = b }; func run() int { a, b := []int{3}, []int{4}; delayed(a,b); return 10*a[0]+b[0] }`, 4},
		{"clear generic", `func reset[T ~[]int | ~map[int]int](x T) { clear(x) }; func run() int { x := []int{5}; reset(x); return x[0] }`, 0},
		{"evaluation order", `func run() int { n := 0; next := func() int { n++; return n }; x := min(next(), next(), next()); return x * 10 + n }`, 13},
		{"signed zero", `func run() bool { x := math.Copysign(0, -1); return math.Signbit(min(0, x)) && !math.Signbit(max(x, 0)) }`, true},
		{"NaN", `func run() bool { n := math.NaN(); return math.IsNaN(min(n, math.Inf(-1))) && math.IsNaN(max(math.Inf(1), n)) }`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := New(Options{})
			if err := i.Use(Exports{"math/math": {
				"NaN": reflect.ValueOf(math.NaN), "IsNaN": reflect.ValueOf(math.IsNaN),
				"Signbit": reflect.ValueOf(math.Signbit), "Copysign": reflect.ValueOf(math.Copysign),
				"Inf": reflect.ValueOf(math.Inf),
			}}); err != nil {
				t.Fatal(err)
			}
			if _, err := i.Eval("package main\nimport \"math\"\nvar _ = math.Inf\n" + tc.src); err != nil {
				t.Fatal(err)
			}
			got, err := i.Eval("run()")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Interface(), tc.want) {
				t.Fatalf("got %v (%T); want %v (%T)", got.Interface(), got.Interface(), tc.want, tc.want)
			}
		})
	}
}

func TestGo121BuiltinErrors(t *testing.T) {
	for src, want := range map[string]string{
		"min(int)":                     "need a value, not a type",
		"min()":                        "not enough arguments",
		"max(true, false)":             "not ordered",
		"min(1, \"x\")":                "mismatched types",
		"max(int32(1), int64(2))":      "mismatched types",
		"max(int8(1), 128)":            "cannot use",
		"min(float32(1), 1e100)":       "cannot use",
		"min([]int{1, 2}...)":          "invalid use of ...",
		"clear()":                      "not enough arguments",
		"clear(1)":                     "must be map or slice",
		"clear(nil)":                   "must be map or slice",
		"clear([1]int{})":              "must be map or slice",
		"clear([]int{}, []int{})":      "too many arguments",
		"func f() { defer min(1, 2) }": "discards result",
	} {
		t.Run(src, func(t *testing.T) {
			_, err := New(Options{}).Eval(src)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("got %v, want %q", err, want)
			}
		})
	}
}
