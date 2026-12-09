package interp

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

type sourceSteps struct {
	t      *testing.T
	dbg    *Debugger
	events chan *DebugEvent
	done   chan struct{}
	ctx    context.Context
	output *bytes.Buffer
}

func newSourceSteps(t *testing.T, source string, breakpoints ...int) *sourceSteps {
	t.Helper()
	out := new(bytes.Buffer)
	i := New(Options{Stdout: out, Stderr: out})
	if err := i.Use(Exports{"fmt/fmt": {"Println": reflect.ValueOf(fmt.Println)}}); err != nil {
		t.Fatal(err)
	}
	p, err := i.Compile(source)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	s := &sourceSteps{t: t, events: make(chan *DebugEvent, 64), done: make(chan struct{}), ctx: ctx, output: out}
	s.dbg = i.Debug(ctx, p, func(e *DebugEvent) {
		switch e.Reason() {
		case DebugBreak, DebugStepInto, DebugStepOver, DebugStepOut:
			s.events <- e
		case DebugTerminate:
			close(s.done)
		}
	}, &DebugOptions{GoRoutineStartAt1: true})
	t.Cleanup(func() { s.dbg.Terminate(); cancel() })
	var requests []BreakpointRequest
	for _, line := range breakpoints {
		requests = append(requests, LineBreakpoint(line))
	}
	results := s.dbg.SetBreakpoints(ProgramBreakpointTarget(p), requests...)
	for j, bp := range results {
		if !bp.Valid {
			t.Fatalf("breakpoint %d not verified", breakpoints[j])
		}
	}
	if err = s.dbg.Continue(1); err != nil {
		t.Fatal(err)
	}
	return s
}
func (s *sourceSteps) stop(line int, name string) *DebugEvent {
	s.t.Helper()
	select {
	case e := <-s.events:
		f := e.Frames(0, 1)
		if len(f) == 0 {
			s.t.Fatal("no user frame")
		}
		pos := f[0].Position()
		s.t.Logf("stop %s:%d depth=%d reason=%d stdout=%q", f[0].Name(), pos.Line, e.frame.debug.g.fDepth, e.Reason(), s.output.String())
		if pos.Line != line || name != "" && f[0].Name() != name {
			s.t.Fatalf("got %s:%d, want %s:%d", f[0].Name(), pos.Line, name, line)
		}
		return e
	case <-s.done:
		s.t.Fatal("terminated before expected stop")
	case <-s.ctx.Done():
		s.t.Fatal(s.ctx.Err())
	}
	return nil
}
func (s *sourceSteps) step(mode DebugEventReason) {
	s.t.Helper()
	if err := s.dbg.Step(1, mode); err != nil {
		s.t.Fatal(err)
	}
}
func (s *sourceSteps) finish(want string) {
	s.t.Helper()
	if err := s.dbg.Continue(1); err != nil {
		s.t.Fatal(err)
	}
	select {
	case <-s.done:
		_, err := s.dbg.Wait()
		if err != nil {
			s.t.Fatal(err)
		}
	case <-s.ctx.Done():
		s.t.Fatal(s.ctx.Err())
	}
	if s.output.String() != want {
		s.t.Fatalf("output %q, want %q", s.output.String(), want)
	}
}

const printStatements = "package main\n\nimport \"fmt\"\n\nfunc main() {\n fmt.Println(\"111\")\n fmt.Println(\"222\")\n fmt.Println(\"333\")\n fmt.Println(\"444\")\n fmt.Println(\"555\")\n}\n"

func TestStepPrintStatements(t *testing.T) {
	for _, mode := range []DebugEventReason{DebugStepOver, DebugStepInto} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			s := newSourceSteps(t, printStatements, 6)
			s.stop(6, "main")
			for line := 7; line <= 10; line++ {
				s.step(mode)
				s.stop(line, "main")
				want := strings.Join([]string{"111", "222", "333", "444"}[:line-6], "\n") + "\n"
				if s.output.String() != want {
					t.Fatalf("one step must execute exactly its println: %q want %q", s.output.String(), want)
				}
			}
			s.finish("111\n222\n333\n444\n555\n")
		})
	}
}
func TestStepWithBreakpointsOnEveryPrint(t *testing.T) {
	s := newSourceSteps(t, printStatements, 6, 7, 8, 9, 10)
	for line := 6; line <= 10; line++ {
		s.stop(line, "main")
		if line < 10 {
			s.step(DebugStepOver)
		}
	}
	s.finish("111\n222\n333\n444\n555\n")
}

const interpretedCall = "package main\nimport \"fmt\"\n\nfunc helper() int {\n\n n := 40\n n++\n return n\n}\nfunc main() {\n v := helper()\n fmt.Println(v)\n fmt.Println(\"done\")\n}\n"

func TestStepOverInterpretedCall(t *testing.T) {
	s := newSourceSteps(t, interpretedCall, 11)
	s.stop(11, "main")
	s.step(DebugStepOver)
	s.stop(12, "main")
	s.step(DebugStepInto)
	s.stop(13, "main")
	if s.output.String() != "41\n" {
		t.Fatal(s.output.String())
	}
	s.finish("41\ndone\n")
}
func TestStepIntoAndOutOfInterpretedCall(t *testing.T) {
	s := newSourceSteps(t, interpretedCall, 11)
	s.stop(11, "main")
	s.step(DebugStepInto)
	s.stop(6, "helper")
	s.step(DebugStepOver)
	s.stop(7, "helper")
	s.step(DebugStepOut)
	s.stop(11, "main")
	s.step(DebugStepOver)
	s.stop(12, "main")
	s.step(DebugStepInto)
	s.stop(13, "main")
	s.finish("41\ndone\n")
}
func TestStepOverStillHonorsCalleeBreakpoint(t *testing.T) {
	s := newSourceSteps(t, interpretedCall, 11, 6)
	s.stop(11, "main")
	s.step(DebugStepOver)
	e := s.stop(6, "helper")
	if e.Reason() != DebugBreak {
		t.Fatal("callee breakpoint was skipped")
	}
	s.step(DebugStepOut)
	s.stop(11, "main")
	s.step(DebugStepOver)
	s.stop(12, "main")
	s.finish("41\ndone\n")
}
func TestSameLineStatementsRemainSeparate(t *testing.T) {
	src := "package main\nimport \"fmt\"\nfunc main(){\n fmt.Println(\"a\");fmt.Println(\"b\")\n fmt.Println(\"done\")\n}\n"
	s := newSourceSteps(t, src, 4)
	s.stop(4, "main")
	s.step(DebugStepOver)
	s.stop(4, "main")
	if s.output.String() != "a\n" {
		t.Fatal(s.output.String())
	}
	s.step(DebugStepOver)
	s.stop(5, "main")
	if s.output.String() != "a\nb\n" {
		t.Fatal(s.output.String())
	}
	s.finish("a\nb\ndone\n")
}
func TestLoopOnOneLineDoesNotGetSkippedOrHang(t *testing.T) {
	src := "package main\nimport \"fmt\"\nfunc main(){\n for i:=0;i<3;i++ {fmt.Println(i)}\n fmt.Println(\"done\")\n}\n"
	s := newSourceSteps(t, src, 4)
	s.stop(4, "main")
	for count := 0; count < 20; count++ {
		s.step(DebugStepOver)
		select {
		case e := <-s.events:
			line := e.Frames(0, 1)[0].Position().Line
			t.Log("loop stop", line)
			if line == 5 {
				if s.output.String() != "0\n1\n2\n" {
					t.Fatal(s.output.String())
				}
				s.finish("0\n1\n2\ndone\n")
				return
			}
			if line != 4 {
				t.Fatal(line)
			}
		case <-s.ctx.Done():
			t.Fatal("same-line loop hung")
		}
	}
	t.Fatal("too many internal stops")
}
func TestStepOutUnwindsOneRecursiveFrame(t *testing.T) {
	src := "package main\nimport \"fmt\"\nfunc rec(n int)int{\n if n==0{return 0}\n return rec(n-1)+1\n}\nfunc main(){\n v:=rec(2)\n fmt.Println(v)\n}\n"
	s := newSourceSteps(t, src, 8)
	s.stop(8, "main")
	s.step(DebugStepInto)
	s.stop(4, "rec")
	s.step(DebugStepOver)
	s.stop(5, "rec")
	s.step(DebugStepInto)
	s.stop(4, "rec")
	s.step(DebugStepOut)
	e := s.stop(5, "rec")
	if e.frame.debug.g.fDepth != 2 {
		t.Fatal("step out skipped a recursive frame", e.frame.debug.g.fDepth)
	}
	s.step(DebugStepOut)
	s.stop(8, "main")
	s.step(DebugStepOver)
	s.stop(9, "main")
	s.finish("2\n")
}

func TestStepOutOfMainTerminates(t *testing.T) {
	s := newSourceSteps(t, printStatements, 6)
	s.stop(6, "main")
	s.step(DebugStepOut)
	select {
	case <-s.done:
		if _, err := s.dbg.Wait(); err != nil {
			t.Fatal(err)
		}
	case <-s.ctx.Done():
		t.Fatal("step out of main did not finish")
	}
	if s.output.String() != "111\n222\n333\n444\n555\n" {
		t.Fatal(s.output.String())
	}
}

func TestStepSkipsUntakenCallBranches(t *testing.T) {
	const src = `package main
import "fmt"
func main() {
 ok := true
 if !ok {
  fmt.Println("wrong first branch")
  return
 }
 fmt.Println("start")
 fmt.Println("middle")
 if !ok {
  fmt.Println("wrong second branch")
  return
 }
 fmt.Println("end")
 fmt.Println("done")
}`
	for _, mode := range []DebugEventReason{DebugStepOver, DebugStepInto, debugRun} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			s := newSourceSteps(t, src, 5, 9, 10, 15, 16)
			s.stop(5, "main")
			for _, line := range []int{9, 10, 11, 15, 16} {
				if mode == debugRun {
					if line == 11 {
						continue
					}
					if err := s.dbg.Continue(1); err != nil {
						t.Fatal(err)
					}
				} else {
					s.step(mode)
				}
				e := s.stop(line, "main")
				if line != 11 && e.Reason() != DebugBreak {
					t.Fatalf("missed breakpoint at %d", line)
				}
			}
			s.finish("start\nmiddle\nend\ndone\n")
		})
	}
}

func TestBreakpointRepeatedAfterBranch(t *testing.T) {
	const source = `package main
import "fmt"
func main() {
 for i := 0; i < 4; i++ {
  if i%2 == 0 {
   fmt.Println("even")
  } else {
   fmt.Println("odd")
  }
 }
 fmt.Println("done")
}`
	s := newSourceSteps(t, source, 6, 8, 11)
	for j, line := range []int{6, 8, 6, 8, 11} {
		if j > 0 {
			if err := s.dbg.Continue(1); err != nil {
				t.Fatal(err)
			}
		}
		if s.stop(line, "main").Reason() != DebugBreak {
			t.Fatalf("missed breakpoint at %d", line)
		}
	}
	s.finish("even\nodd\neven\nodd\ndone\n")
}

func TestStepOutThroughNestedBranchCalls(t *testing.T) {
	const src = `package main
import "fmt"
func inner(n int) int {
 if n < 0 { fmt.Println("negative") }
 return n + 1
}
func outer(n int) int {
 v := inner(n)
 v++
 return v
}
func main() {
 result := outer(40)
 fmt.Println(result)
 fmt.Println("done")
}`
	s := newSourceSteps(t, src, 13)
	s.stop(13, "main")
	s.step(DebugStepInto)
	s.stop(8, "outer")
	s.step(DebugStepInto)
	s.stop(4, "inner")
	s.step(DebugStepOver)
	s.stop(5, "inner")
	s.step(DebugStepOut)
	s.stop(8, "outer")
	s.step(DebugStepOver)
	s.stop(9, "outer")
	s.step(DebugStepOut)
	s.stop(13, "main")
	s.step(DebugStepOver)
	s.stop(14, "main")
	s.finish("42\ndone\n")
}
