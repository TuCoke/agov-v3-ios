package interp

import (
	"fmt"
	"go/token"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sync"
)

type sourceOutputWriter struct {
	interp   *Interpreter
	position token.Position
	category string
}

func (w sourceOutputWriter) Write(p []byte) (int, error) {
	w.interp.sourceOutput(w.position, w.category, string(p))
	return len(p), nil
}
func (interp *Interpreter) sourceWriter(n *node, category string, fallback io.Writer) io.Writer {
	if interp.sourceOutput == nil {
		return fallback
	}
	return sourceOutputWriter{interp, interp.fset.Position(n.pos), category}
}
func sameOutput(a, b io.Writer) bool {
	t := reflect.TypeOf(a)
	return t != nil && t == reflect.TypeOf(b) && t.Comparable() && a == b
}
func (interp *Interpreter) outputCategory(w io.Writer) string {
	if sameOutput(w, interp.stdout) || sameOutput(w, os.Stdout) {
		return "stdout"
	}
	if sameOutput(w, interp.stderr) || sameOutput(w, os.Stderr) {
		return "stderr"
	}
	return ""
}

// Capture the call node, not a process-global last line: aliases, defer and go
// calls retain their own position without tracing every statement.
func (interp *Interpreter) outputValue(n *node, original func(*frame) reflect.Value) func(*frame) reflect.Value {
	if interp.sourceOutput == nil {
		return original
	}
	var cache sync.Map
	return func(f *frame) reflect.Value {
		v := original(f)
		if !v.IsValid() || v.IsNil() {
			return v
		}
		factory := interp.outputCalls[v.Pointer()]
		if factory == nil {
			return v
		}
		if cached, ok := cache.Load(v.Pointer()); ok {
			return cached.(reflect.Value)
		}
		wrapped := factory(interp.fset.Position(n.pos))
		cached, _ := cache.LoadOrStore(v.Pointer(), wrapped)
		return cached.(reflect.Value)
	}
}
func (interp *Interpreter) registerOutput(p map[string]reflect.Value, name string, factory func(token.Position) reflect.Value) {
	if interp.sourceOutput == nil || !p[name].IsValid() {
		return
	}
	interp.outputCalls[p[name].Pointer()] = factory
}
func (interp *Interpreter) fixOutputCalls(logger *log.Logger) {
	if interp.sourceOutput == nil {
		return
	}
	p := interp.binPkg["fmt"]
	writer := func(pos token.Position, category string) io.Writer { return sourceOutputWriter{interp, pos, category} }
	interp.registerOutput(p, "Print", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(a ...any) (int, error) { return fmt.Fprint(writer(pos, "stdout"), a...) })
	})
	interp.registerOutput(p, "Printf", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(format string, a ...any) (int, error) { return fmt.Fprintf(writer(pos, "stdout"), format, a...) })
	})
	interp.registerOutput(p, "Println", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(a ...any) (int, error) { return fmt.Fprintln(writer(pos, "stdout"), a...) })
	})
	interp.registerOutput(p, "Fprint", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(w io.Writer, a ...any) (int, error) {
			if category := interp.outputCategory(w); category != "" {
				w = writer(pos, category)
			}
			return fmt.Fprint(w, a...)
		})
	})
	interp.registerOutput(p, "Fprintf", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(w io.Writer, format string, a ...any) (int, error) {
			if category := interp.outputCategory(w); category != "" {
				w = writer(pos, category)
			}
			return fmt.Fprintf(w, format, a...)
		})
	})
	interp.registerOutput(p, "Fprintln", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(w io.Writer, a ...any) (int, error) {
			if category := interp.outputCategory(w); category != "" {
				w = writer(pos, category)
			}
			return fmt.Fprintln(w, a...)
		})
	})
	if logger == nil {
		return
	}
	p = interp.binPkg["log"]
	emit := func(pos token.Position, message string) error {
		out := logger.Writer()
		category := interp.outputCategory(out)
		if category == "" {
			return logger.Output(2, message)
		}
		flags, prefix := logger.Flags(), logger.Prefix()
        // The IDE supplies the default time header; redirected files retain log semantics.
        if flags == log.LstdFlags { flags = 0 }
		file := ""
		if flags&(log.Lshortfile|log.Llongfile) != 0 {
			file = pos.Filename
			if flags&log.Lshortfile != 0 {
				file = filepath.Base(file)
			}
			file = fmt.Sprintf("%s:%d: ", file, pos.Line)
		}
		if flags&log.Lmsgprefix != 0 {
			message = file + prefix + message
			prefix = ""
		} else {
			message = file + message
		}
		l := log.New(writer(pos, category), prefix, flags&^(log.Lshortfile|log.Llongfile|log.Lmsgprefix))
		return l.Output(2, message)
	}
	for _, name := range []string{"Print", "Println", "Printf", "Panic", "Panicln", "Panicf", "Fatal", "Fatalln", "Fatalf"} {
		name := name
		interp.registerOutput(p, name, func(pos token.Position) reflect.Value {
			write := func(message string) {
				_ = emit(pos, message)
				if name[0] == 'P' || name[0] == 'F' {
					if name != "Print" && name != "Printf" && name != "Println" {
						panic(message)
					}
				}
			}
			switch name {
			case "Printf", "Panicf", "Fatalf":
				return reflect.ValueOf(func(format string, a ...any) { write(fmt.Sprintf(format, a...)) })
			case "Println", "Panicln", "Fatalln":
				return reflect.ValueOf(func(a ...any) { write(fmt.Sprintln(a...)) })
			default:
				return reflect.ValueOf(func(a ...any) { write(fmt.Sprint(a...)) })
			}
		})
	}
	interp.registerOutput(p, "Output", func(pos token.Position) reflect.Value {
		return reflect.ValueOf(func(_ int, s string) error { return emit(pos, s) })
	})
}
