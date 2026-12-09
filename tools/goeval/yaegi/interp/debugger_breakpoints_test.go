package interp

import (
	"autogov.dev/goeval/yaegi/stdlib"
	"context"
	"strings"
	"testing"
	"time"
)

func TestDebuggerBreakpointsWithNonExecutableTypes(t *testing.T) {
	for _, decl := range []string{
		"type Panel struct { next time.Time }",
		"type Times []time.Time",
		"type Pointer struct { next *time.Time }",
		"func unused[T any](v T) T { return v }",
		"type Box[T any] struct { Value T }; func (b Box[T]) Get() T { return b.Value }",
		"type Clock map[string]time.Time",
		"type Stamp = time.Time",
		"func identity(v time.Time) time.Time { return v }",
	} {
		t.Run(decl, func(t *testing.T) {
			src := "package main\nimport \"time\"\n" + decl + "\nfunc main() {\n println(42) // breakpoint\n}\n"
			i := New(Options{})
			if err := i.Use(stdlib.Symbols); err != nil {
				t.Fatal(err)
			}
			program, err := i.Compile(src)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			events := make(chan *DebugEvent, 32)
			debugger := i.Debug(ctx, program, func(e *DebugEvent) { events <- e }, nil)
			defer debugger.Terminate()
			line := strings.Count(src[:strings.Index(src, " println(42)")], "\n") + 1
			result := debugger.SetBreakpoints(ProgramBreakpointTarget(program), LineBreakpoint(line))
			if len(result) != 1 || !result[0].Valid || result[0].Position.Line != line {
				t.Fatalf("breakpoint not verified: %+v", result)
			}
			if strings.HasPrefix(decl, "type ") || strings.HasPrefix(decl, "func unused[") {
				types := debugger.SetBreakpoints(ProgramBreakpointTarget(program), LineBreakpoint(3), LineBreakpoint(line))
				if types[0].Valid || !types[1].Valid {
					t.Fatalf("type/generic declaration accepted as executable: %+v", types)
				}
			}
			if err := debugger.Continue(0); err != nil {
				t.Fatal(err)
			}
			stopped := false
			for !stopped {
				select {
				case event := <-events:
					if event.Reason() == DebugBreak {
						frames := event.Frames(0, 1)
						if len(frames) == 0 || frames[0].Position().Line != line {
							t.Fatalf("wrong stop: %+v", frames)
						}
						stopped = true
					} else if event.Reason() == DebugTerminate {
						t.Fatal("program ended without hitting breakpoint")
					}
				case <-ctx.Done():
					t.Fatal("breakpoint not hit", ctx.Err())
				}
			}
			if err := debugger.Continue(0); err != nil {
				t.Fatal(err)
			}
			if _, err := debugger.Wait(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
