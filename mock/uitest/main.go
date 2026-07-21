package main
import("encoding/json";"flag";"fmt";"time";"github.com/gorilla/websocket")
func main(){
  dev:=flag.String("dev","","deviceId"); typ:=flag.String("t","ui_dump","ui_dump|ui_click")
  by:=flag.String("by","text",""); val:=flag.String("val","",""); flag.Parse()
  c,_,err:=websocket.DefaultDialer.Dial("ws://127.0.0.1:9091/client",nil)
  if err!=nil{fmt.Println("连接失败:",err);return}
  defer c.Close()
  go func(){for{_,d,e:=c.ReadMessage();if e!=nil{return}
    var m map[string]any; if json.Unmarshal(d,&m)!=nil{continue}
    if m["type"]=="ui_result"{
      fmt.Printf("ui ok=%v msg=%v\n",m["ok"],m["msg"])
      if ns,ok:=m["nodes"].([]any);ok{
        for i,x:=range ns { if i>=25{fmt.Println("  ...");break}
          n:=x.(map[string]any)
          fmt.Printf("  text=%q desc=%q id=%q click=%v\n",n["text"],n["desc"],n["id"],n["clickable"])
        }
      }
    }}}()
  time.Sleep(300*time.Millisecond)
  _=c.WriteJSON(map[string]any{"type":*typ,"deviceId":*dev,"by":*by,"val":*val})
  fmt.Printf("已发 %s by=%s val=%q\n",*typ,*by,*val)
  time.Sleep(6*time.Second)
}
