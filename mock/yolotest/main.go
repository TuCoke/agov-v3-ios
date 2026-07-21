package main
import ("encoding/json";"flag";"fmt";"time";"github.com/gorilla/websocket")
func main(){
  dev:=flag.String("dev","","deviceId"); flag.Parse()
  c,_,err:=websocket.DefaultDialer.Dial("ws://127.0.0.1:9091/client",nil)
  if err!=nil{fmt.Println("连接失败:",err);return}
  defer c.Close()
  go func(){for{_,d,e:=c.ReadMessage();if e!=nil{return}
    var m map[string]any; if json.Unmarshal(d,&m)!=nil{continue}
    if m["type"]=="yolo_result"{
      b,_:=json.MarshalIndent(m["boxes"],"","  ")
      fmt.Printf("YOLO ok=%v msg=%v\nboxes=%s\n",m["ok"],m["msg"],string(b))
    }}}()
  time.Sleep(300*time.Millisecond)
  _=c.WriteJSON(map[string]any{"type":"yolo","deviceId":*dev})
  fmt.Println("已发 yolo 检测")
  time.Sleep(8*time.Second)
}
