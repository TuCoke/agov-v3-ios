// AutoGo goeval hosts a single DAP session; stdout here is a dedicated protocol pipe.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"io"
	"path"
	"reflect"
	"strconv"
	"strings"
	"testing/fstest"
	"time"

	"autogov.dev/goeval/yaegi/interp"
)

type dapBody = map[string]any

type dapRequest struct {
	Seq  int             `json:"seq"`
	Type string          `json:"type"`
	Cmd  string          `json:"command"`
	Args json.RawMessage `json:"arguments"`
}

func readDAP(r *bufio.Reader) (dapRequest, error) {
	var q dapRequest
	n := 0
	for headers := 0; headers < 8; headers++ {
		b, err := r.ReadSlice('\n')
		if err != nil {
			return q, err
		}
		line := strings.TrimSpace(string(b))
		if line == "" {
			if n < 1 || n > 1<<20 {
				return q, errors.New("invalid DAP frame size")
			}
			frame := make([]byte, n)
			if _, err := io.ReadFull(r, frame); err != nil {
				return q, err
			}
			if err := json.Unmarshal(frame, &q); err != nil || q.Type != "request" || q.Seq <= 0 || q.Cmd == "" {
				return q, errors.New("invalid DAP request")
			}
			return q, nil
		}
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(k, "Content-Length") {
			n, err = strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return q, err
			}
		}
	}
	return q, errors.New("DAP header limit exceeded")
}

type dapSession struct {
	write      io.Writer
	seq        int
	sendError  error
	zipPath    string
	root       string
	files      fstest.MapFS
	debugger   *interp.Debugger
	started    bool
	outputs    chan dapBody
	events     chan *interp.DebugEvent
	stops      map[int]*stoppedThread
	references int
	frames     map[int]*interp.DebugFrame
	scopes     map[int]*interp.DebugFrameScope
}

type stoppedThread struct {
	frames []dapBody
	refs   []int
}

func (s *dapSession) emit(m dapBody) {
	if s.sendError != nil {
		return
	}
	s.seq++
	m["seq"] = s.seq
	b, err := json.Marshal(m)
	if err == nil {
		_, err = fmt.Fprintf(s.write, "Content-Length: %d\r\n\r\n", len(b))
	}
	if err == nil {
		_, err = s.write.Write(b)
	}
	s.sendError = err
}

func (s *dapSession) event(name string, body any) {
	s.emit(dapBody{"type": "event", "event": name, "body": body})
}

func runDAP(ctx context.Context, in io.Reader, out io.Writer, zipPath string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s := &dapSession{
		write: out, zipPath: zipPath, outputs: make(chan dapBody, 256), events: make(chan *interp.DebugEvent, 32),
		stops: make(map[int]*stoppedThread), frames: make(map[int]*interp.DebugFrame), scopes: make(map[int]*interp.DebugFrameScope),
	}
	input := make(chan dapRequest)
	inputError := make(chan error, 1)
	go func() {
		defer close(input)
		r := bufio.NewReaderSize(in, 8192)
		for {
			q, err := readDAP(r)
			if err != nil {
				if !errors.Is(err, io.EOF) {
					inputError <- err
				}
				return
			}
			select {
			case input <- q:
			case <-ctx.Done():
				return
			}
		}
	}()
	for s.sendError == nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case q, ok := <-input:
			if !ok {
				select {
				case err := <-inputError:
					return err
				default:
					return nil
				}
			}
			body, err := s.handle(ctx, q)
			msg := dapBody{"type": "response", "request_seq": q.Seq, "command": q.Cmd, "success": err == nil}
			if err != nil {
				msg["message"] = err.Error()
			} else if body != nil {
				msg["body"] = body
			}
			s.emit(msg)
			if err == nil && q.Cmd == "launch" {
				s.event("initialized", nil)
			}
			if err == nil && (q.Cmd == "disconnect" || q.Cmd == "terminate") {
				s.event("terminated", nil)
				return s.sendError
			}
		case output := <-s.outputs:
			s.event("output", output)
		case e := <-s.events:
			if e.Reason() == interp.DebugTerminate {
				_, err := s.debugger.Wait()
				for len(s.outputs) > 0 {
					s.event("output", <-s.outputs)
				}
				exit := 0
				if err != nil {
					exit = 1
					s.event("output", dapBody{"category": "stderr", "output": err.Error() + "\n"})
				}
				s.event("exited", dapBody{"exitCode": exit})
				s.event("terminated", nil)
				return s.sendError
			}
			s.stopped(e)
		}
	}
	return s.sendError
}

func (s *dapSession) handle(ctx context.Context, q dapRequest) (any, error) {
	switch q.Cmd {
	case "initialize":
		return dapBody{"supportsConfigurationDoneRequest": true, "supportsTerminateRequest": true}, nil
	case "launch":
		if s.debugger != nil {
			return nil, errors.New("one program is supported per debug session")
		}
		var args struct {
			Cwd string `json:"cwd"`
		}
		if err := json.Unmarshal(q.Args, &args); err != nil || args.Cwd == "" {
			return nil, errors.New("launch requires the desktop project root")
		}
		s.root = strings.TrimRight(strings.ReplaceAll(args.Cwd, "\\", "/"), "/")
		files, err := loadZipProject(s.zipPath)
		if err != nil {
			return nil, err
		}
		s.files = files
		emitOutput := func(pos token.Position, category, text string) {
			if text == "" {
				return
			}
			body := dapBody{"category": category, "output": text, "data": dapBody{"autogoTimestamp": time.Now().Format(time.RFC3339Nano)}}
			if source := s.source(pos.Filename); source != nil && pos.Line > 0 {
				body["source"] = source
				body["line"] = pos.Line
				body["column"] = pos.Column
			}
			select {
			case s.outputs <- body:
			case <-ctx.Done():
			}
		}
		i := interp.New(interp.Options{GoPath: ".", SourcecodeFilesystem: files, SourceOutput: emitOutput,
			Stdout: &debugOutputWriter{emitOutput, "stdout"}, Stderr: &debugOutputWriter{emitOutput, "stderr"}})
		if err := i.Use(mergeAllSymbols()); err != nil {
			return nil, err
		}
		if err := i.Use(debugWebUIExports(ctx, files)); err != nil {
			return nil, err
		}
		prog, err := i.CompileEntryPackage("app")
		if err != nil {
			return nil, err
		}
		s.debugger = i.Debug(ctx, prog, func(e *interp.DebugEvent) {
			switch e.Reason() {
			case interp.DebugBreak, interp.DebugStepInto, interp.DebugStepOver, interp.DebugStepOut, interp.DebugTerminate:
				select {
				case s.events <- e:
				case <-ctx.Done():
				}
			}
		}, &interp.DebugOptions{GoRoutineStartAt1: true})
		return nil, nil
	case "disconnect", "terminate", "setExceptionBreakpoints":
		return nil, nil
	}
	if s.debugger == nil {
		return nil, errors.New("project is not loaded")
	}
	var args struct {
		ThreadID           int `json:"threadId"`
		FrameID            int `json:"frameId"`
		VariablesReference int `json:"variablesReference"`
		StartFrame         int `json:"startFrame"`
		Levels             int `json:"levels"`
		Source             struct {
			Path string `json:"path"`
		} `json:"source"`
		Breakpoints []struct {
			Line         int    `json:"line"`
			Condition    string `json:"condition"`
			HitCondition string `json:"hitCondition"`
			LogMessage   string `json:"logMessage"`
		} `json:"breakpoints"`
	}
	if len(q.Args) > 0 {
		if err := json.Unmarshal(q.Args, &args); err != nil {
			return nil, err
		}
	}
	switch q.Cmd {
	case "configurationDone":
		if s.started {
			return nil, errors.New("program is already running")
		}
		s.started = true
		return nil, s.debugger.Continue(1)
	case "setBreakpoints":
		bps := make([]dapBody, len(args.Breakpoints))
		name := s.runtimePath(args.Source.Path)
		requests := make([]interp.BreakpointRequest, 0, len(bps))
		indices := make([]int, 0, len(bps))
		for j, bp := range args.Breakpoints {
			bps[j] = dapBody{"verified": false, "line": bp.Line}
			if bp.Line > 0 && bp.Condition == "" && bp.HitCondition == "" && bp.LogMessage == "" && name != "" {
				requests = append(requests, interp.LineBreakpoint(bp.Line))
				indices = append(indices, j)
			}
		}
		if name != "" {
			// Yaegi clears its previous marks only if given at least one line request.
			if len(requests) == 0 {
				requests = append(requests, interp.LineBreakpoint(-1))
			}
			matches := s.debugger.SetBreakpoints(interp.PathBreakpointTarget(name), requests...)
			for j, index := range indices {
				if m := matches[j]; m.Valid {
					bps[index] = dapBody{"verified": true, "line": m.Position.Line, "source": s.source(m.Position.Filename)}
				}
			}
		}
		return dapBody{"breakpoints": bps}, nil
	case "threads":
		threads := []dapBody{}
		for _, g := range s.debugger.GoRoutines() {
			threads = append(threads, dapBody{"id": g.ID(), "name": g.Name()})
		}
		return dapBody{"threads": threads}, nil
	case "stackTrace":
		t := s.stops[args.ThreadID]
		if t == nil {
			return dapBody{"stackFrames": []dapBody{}, "totalFrames": 0}, nil
		}
		offset := min(max(args.StartFrame, 0), len(t.frames))
		end := len(t.frames)
		if args.Levels > 0 && args.Levels < end-offset {
			end = offset + args.Levels
		}
		return dapBody{"stackFrames": t.frames[offset:end], "totalFrames": len(t.frames)}, nil
	case "scopes":
		t := s.frames[args.FrameID]
		if t == nil {
			return nil, errors.New("stack frame is no longer stopped")
		}
		scopes := []dapBody{}
		for _, v := range t.Scopes() {
			s.references++
			s.scopes[s.references] = v
			label := "Locals"
			if v.IsClosure() {
				label = "Closure"
			}
			scopes = append(scopes, dapBody{"name": label, "variablesReference": s.references, "expensive": false})
		}
		return dapBody{"scopes": scopes}, nil
	case "variables":
		sc := s.scopes[args.VariablesReference]
		if sc == nil {
			return nil, errors.New("scope is no longer stopped")
		}
		variables := []dapBody{}
		for _, v := range sc.Variables() {
			if v.Value.IsValid() {
				variables = append(variables, dapBody{"name": v.Name, "value": debugValue(v.Value), "type": v.Value.Type().String(), "variablesReference": 0})
			}
		}
		return dapBody{"variables": variables}, nil
	case "continue", "next", "stepIn", "stepOut":
		t := s.stops[args.ThreadID]
		if t == nil {
			return nil, errors.New("thread is not stopped")
		}
		for _, id := range t.refs {
			delete(s.frames, id)
		}
		clear(s.scopes)
		delete(s.stops, args.ThreadID)
		if q.Cmd == "continue" {
			return dapBody{"allThreadsContinued": false}, s.debugger.Continue(args.ThreadID)
		}
		step := map[string]interp.DebugEventReason{"next": interp.DebugStepOver, "stepIn": interp.DebugStepInto, "stepOut": interp.DebugStepOut}
		return nil, s.debugger.Step(args.ThreadID, step[q.Cmd])
	default:
		return nil, fmt.Errorf("unsupported AutoGo debug request: %s", q.Cmd)
	}
}

func debugValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		// No Stringer calls or expression evaluation inside a stopped debuggee.
		return strconv.Quote(strings.ToValidUTF8(v.String()[:min(len(v.String()), 4096)], "�"))
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits())
	case reflect.Complex64, reflect.Complex128:
		return strconv.FormatComplex(v.Complex(), 'g', -1, v.Type().Bits())
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return "nil"
		}
	}
	return "<" + v.Type().String() + ">"
}

const sourcePrefix = "src/app/"

func (s *dapSession) runtimePath(hostPath string) string {
	p := strings.ReplaceAll(hostPath, "\\", "/")
	if !strings.HasPrefix(p, s.root+"/") {
		return ""
	}
	rel := strings.TrimPrefix(p, s.root+"/")
	name := sourcePrefix + rel
	if !strings.HasSuffix(rel, ".go") || path.Clean(rel) != rel || s.files[name] == nil {
		return ""
	}
	return name
}

func (s *dapSession) source(runtime string) dapBody {
	if !strings.HasPrefix(runtime, sourcePrefix) || s.files[runtime] == nil {
		return nil
	}
	return dapBody{"name": path.Base(runtime), "path": s.root + "/" + strings.TrimPrefix(runtime, sourcePrefix)}
}

func (s *dapSession) stopped(e *interp.DebugEvent) {
	t := &stoppedThread{frames: []dapBody{}}
	for _, f := range e.Frames(0, min(e.FrameDepth(), 512)) {
		s.references++
		t.refs = append(t.refs, s.references)
		s.frames[s.references] = f
		pos := f.Position()
		frame := dapBody{"id": s.references, "name": f.Name(), "line": max(1, pos.Line), "column": 1}
		if source := s.source(pos.Filename); source != nil {
			frame["source"] = source
		}
		t.frames = append(t.frames, frame)
	}
	thread := e.GoRoutine()
	s.stops[thread] = t
	reason := "step"
	if e.Reason() == interp.DebugBreak {
		reason = "breakpoint"
	}
	s.event("stopped", dapBody{"reason": reason, "threadId": thread, "allThreadsStopped": false})
}

// Streams without a known interpreted call site still carry their emission time.
type debugOutputWriter struct {
	emit     func(token.Position, string, string)
	category string
}

func (w debugOutputWriter) Write(p []byte) (int, error) {
	w.emit(token.Position{}, w.category, string(p))
	return len(p), nil
}
