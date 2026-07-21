package main
import("encoding/json";"flag";"fmt";"time";"github.com/gorilla/websocket")
func main(){
  dev:=flag.String("dev","",""); url:=flag.String("url","",""); flag.Parse()
  c,_,err:=websocket.DefaultDialer.Dial("ws://127.0.0.1:9091/client",nil)
  if err!=nil{fmt.Println(err);return}; defer c.Close()
  go func(){for{_,d,e:=c.ReadMessage();if e!=nil{return}
    var m map[string]any; if json.Unmarshal(d,&m)==nil && m["type"]=="log" {
      if e,ok:=m["log"].(map[string]any);ok && e["deviceId"]==*dev {fmt.Printf("  [%v] %v\n",e["level"],e["text"])}}}}()
  time.Sleep(300*time.Millisecond)
  _=c.WriteJSON(map[string]any{"type":"open_url","deviceId":*dev,"val":*url})
  fmt.Printf("已发 open_url %s\n",*url)
  time.Sleep(5*time.Second)
}
