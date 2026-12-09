package main

import (
 "bytes"
 "fmt"
 "os"
 "strconv"
 "strings"
 "time"
 "autogov.dev/goeval/yaegi/interp"
 "autogov.dev/goeval/yaegi/stdlib"
)

func main() {
 if len(os.Args)>1 && os.Args[1]=="--helper" {
  switch os.Args[2] {
  case "output": fmt.Print("exec-ok")
  case "combined": fmt.Print("out"); fmt.Fprint(os.Stderr,"err")
  case "exit": fmt.Fprint(os.Stderr,"expected-failure"); os.Exit(7)
  case "stdin": var data bytes.Buffer; data.ReadFrom(os.Stdin);fmt.Print(data.String())
  case "env": fmt.Print(os.Getenv("AUTOGO_EXEC_TEST"))
  case "sleep": time.Sleep(10*time.Second)
  }
  return
 }
 exe,_:=os.Executable();q:=strconv.Quote(exe)
 cases:=[]struct{name,body string}{
  {"output",`out,err:=exec.Command(`+q+`,"--helper","output").Output();if err!=nil||string(out)!="exec-ok" {panic(fmt.Sprint(string(out),err))}`},
  {"combined",`out,err:=exec.Command(`+q+`,"--helper","combined").CombinedOutput();if err!=nil||string(out)!="outerr" {panic(fmt.Sprint(string(out),err))}`},
  {"exit",`_,err:=exec.Command(`+q+`,"--helper","exit").Output();var failure *exec.ExitError;if !errors.As(err,&failure)||failure.ExitCode()!=7||string(failure.Stderr)!="expected-failure" {panic(fmt.Sprint(err))}`},
  {"stdin",`cmd:=exec.Command(`+q+`,"--helper","stdin");cmd.Stdin=strings.NewReader("pipe-data");out,err:=cmd.Output();if err!=nil||string(out)!="pipe-data" {panic(fmt.Sprint(string(out),err))}`},
  {"env",`cmd:=exec.Command(`+q+`,"--helper","env");cmd.Env=[]string{"AUTOGO_EXEC_TEST=value"};out,err:=cmd.Output();if err!=nil||string(out)!="value" {panic(fmt.Sprint(string(out),err))}`},
  {"start-wait",`cmd:=exec.Command(`+q+`,"--helper","output");var b bytes.Buffer;cmd.Stdout=&b;if err:=cmd.Start();err!=nil{panic(err)};if err:=cmd.Wait();err!=nil{panic(err)};if b.String()!="exec-ok" {panic(b.String())}`},
  {"pipe",`cmd:=exec.Command(`+q+`,"--helper","output");r,err:=cmd.StdoutPipe();if err!=nil{panic(err)};if err=cmd.Start();err!=nil{panic(err)};out,err:=io.ReadAll(r);if err!=nil{panic(err)};if err=cmd.Wait();err!=nil{panic(err)};if string(out)!="exec-ok"{panic(string(out))}`},
  {"lookpath",`if _,err:=exec.LookPath(`+q+`);err!=nil{panic(err)};_,err:=exec.LookPath("autogo-no-such-program-23771");if !errors.Is(err,exec.ErrNotFound){panic(fmt.Sprint(err))}`},
  {"context",`ctx,cancel:=context.WithTimeout(context.Background(),200*time.Millisecond);defer cancel();err:=exec.CommandContext(ctx,`+q+`,"--helper","sleep").Run();if err==nil||ctx.Err()==nil{panic("command was not cancelled")}`},
  {"symbols",`var c exec.Cmd;var e exec.Error;var x exec.ExitError;_ = c;_ = e;_ = x;if exec.ErrDot==nil||exec.ErrWaitDelay==nil{panic("missing modern exec errors")}`},
 }
 requested:="output";if len(os.Args)>1{requested=os.Args[1]}
 for _,tc:=range cases{
  if requested!="all"&&requested!=tc.name{continue}
  i:=interp.New(interp.Options{});if err:=i.Use(stdlib.Symbols);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(2)}
  imports:=[]string{`"os/exec"`,`"fmt"`}
  for _,p:=range []string{"bytes","errors","strings","io","context","time"}{if strings.Contains(tc.body,p+"."){imports=append(imports,strconv.Quote(p))}}
  src:="package main\nimport ("+strings.Join(imports,";")+")\nfunc main(){"+tc.body+"}\n"
  if _,err:=i.Eval(src);err!=nil{fmt.Fprintln(os.Stderr,tc.name+": "+err.Error());os.Exit(1)}
  fmt.Println(tc.name+": PASS")
 }
}
