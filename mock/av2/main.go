package main
import("encoding/json";"flag";"fmt";"time";"github.com/gorilla/websocket")
func main(){
  dev:=flag.String("dev","",""); task:=flag.String("task","打开设置",""); wait:=flag.Int("wait",120,""); flag.Parse()
  c,_,err:=websocket.DefaultDialer.Dial("ws://127.0.0.1:9091/client",nil); if err!=nil{fmt.Println(err);return}; defer c.Close()
  go func(){for{_,d,e:=c.ReadMessage();if e!=nil{return}
    var m map[string]any; if json.Unmarshal(d,&m)!=nil{continue}
    if m["type"]=="log"{ if e,ok:=m["log"].(map[string]any);ok && e["deviceId"]==*dev { fmt.Printf("  %v [%v] %v\n",e["time"],e["level"],e["text"]) } }
    if m["type"]=="agentv2_result"{ fmt.Printf(">>> 结果 ok=%v %v\n",m["ok"],m["msg"]) }
  }}()
  time.Sleep(300*time.Millisecond)
  _=c.WriteJSON(map[string]any{"type":"agentv2","deviceId":*dev,"instruction":*task})
  fmt.Printf("已发 agentv2: %q\n",*task)
  time.Sleep(time.Duration(*wait)*time.Second)
}
