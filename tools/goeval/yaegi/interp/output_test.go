package interp

import (
	"bytes"
	"go/token"
	"strings"
	"sync"
	"testing"

	"autogov.dev/goeval/yaegi/stdlib"
)

func TestSourceOutput(t *testing.T) {
	var fallback bytes.Buffer
	type output struct {
		pos            token.Position
		category, text string
	}
	var lock sync.Mutex
	var outputs []output
	i := New(Options{Stdout: &fallback, Stderr: &fallback, SourceOutput: func(pos token.Position, category, text string) {
		lock.Lock()
		defer lock.Unlock()
		outputs = append(outputs, output{pos, category, text})
	}})
	if err := i.Use(stdlib.Symbols); err != nil {
		t.Fatal(err)
	}
	source := `package main
import("fmt";"log";"strings";"sync";"os")
func worker(id int) { fmt.Printf("WORKER_%d\n",id) }
func main(){
 fmt.Println("MAIN")
 alias:=fmt.Println
 alias("ALIAS")
 defer fmt.Println("DEFER")
 fmt.Print("PART")
 fmt.Printf("IAL\n")
 println("BUILTIN")
 log.SetFlags(0)
 log.Print("LOG")
 log.SetFlags(log.Lshortfile)
 log.Println("LOG_FILE")
 var b strings.Builder
 fmt.Fprint(&b,"FILE_ONLY")
 if b.String()!="FILE_ONLY"{panic("file redirect")}
 log.SetFlags(0);log.SetOutput(&b)
 log.Print("FILE_LOG")
 if b.String()!="FILE_ONLYFILE_LOG\n"{panic("log redirect")}
 fmt.Fprintln(os.Stderr,"STDERR")
 var wg sync.WaitGroup
 for j:=0;j<8;j++{wg.Add(1);go func(id int){defer wg.Done();worker(id)}(j)}
 wg.Wait()
}
`
	if _, err := i.Eval(source); err != nil {
		t.Fatal(err)
	}
	joined := ""
	workers := 0
	for _, o := range outputs {
		joined += o.text
		if !o.pos.IsValid() {
			t.Fatalf("no source: %+v", o)
		}
		if strings.Contains(o.text, "WORKER_") {
			workers++
			if o.pos.Line != 3 {
				t.Fatalf("concurrent wrong line: %+v", o)
			}
		}
		for marker, line := range map[string]int{"MAIN": 5, "ALIAS": 7, "DEFER": 8, "PART": 9, "IAL": 10, "BUILTIN": 11, "LOG\n": 13, "LOG_FILE": 15, "STDERR": 22} {
			if strings.Contains(o.text, marker) && o.pos.Line != line {
				t.Fatalf("%s expected line %d got %+v", marker, line, o)
			}
		}
	}
	if workers != 8 {
		t.Fatal(workers, joined)
	}
	for _, marker := range []string{"MAIN", "ALIAS", "DEFER", "PARTIAL", "BUILTIN", "LOG", "LOG_FILE", "STDERR"} {
		if !strings.Contains(joined, marker) {
			t.Fatal(marker, joined, fallback.String())
		}
	}
	if strings.Contains(joined, "FILE_ONLY") || strings.Contains(joined, "FILE_LOG") {
		t.Fatal(joined)
	}
	if fallback.Len() != 0 {
		t.Fatalf("escaped output %s", fallback.String())
	}
}

func TestSourceOutputDisabled(t *testing.T) {
	var out bytes.Buffer
	i := New(Options{Stdout: &out, Stderr: &out})
	if err := i.Use(stdlib.Symbols); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Eval(`package main;import "fmt";func main(){fmt.Println("normal");println("builtin")}`); err != nil {
		t.Fatal(err)
	}
	if out.String() != "normal\nbuiltin\n" {
		t.Fatal(out.String())
	}
}

func TestSourceOutputPreservesLogFileDefaults(t *testing.T) {
 var fallback bytes.Buffer
 i:=New(Options{Stdout:&fallback,Stderr:&fallback,SourceOutput:func(_ token.Position,_,_ string){t.Fatal("redirected file must not be a console event")}})
 if err:=i.Use(stdlib.Symbols);err!=nil{t.Fatal(err)}
 if _,err:=i.Eval(`package main;import("log";"strings");func main(){
 if log.Flags()!=log.LstdFlags{panic("changed default flags")}
 var b strings.Builder;log.SetOutput(&b);log.Print("stored")
 if !strings.HasSuffix(b.String()," stored\n")||!strings.Contains(b.String(),"/"){panic(b.String())}
 }`);err!=nil{t.Fatal(err)}
}
