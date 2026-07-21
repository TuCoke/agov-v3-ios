---
name: backend-layering
description: "前后端都已分层重构(P1/P2/P3);agent=core/commands/能力包,server=proto/hub/automation/router 包DAG"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-20T04:14:04.732Z
---

框架分层已落地(2026-07-20,仿 AutoGo 薄核心思路,加能力只加文件不改核心):

- **P1 agent**:`core`(会话+命令注册表+Dispatch+Ctx)/ `commands`(桥接:命令名→能力调用,各 init() 里 Register)/ 能力包(motion/images/capture/device/app/yolo/uiacc,纯净)。main.go 88 行只装配。加命令 = commands 里 `core.Register(名,handler)`。

- **P2 server**:Go 包 DAG `proto ← hub ← automation ← router ← main`(module autogov1/server)。proto=纯类型+KeyName;hub=状态中枢(hub/conn/log/video/shot/reaper/forward,DRY 出 broadcast);automation=识别器+RunTask/RunAgent(**改成收 *hub.Hub 的函数**,经 c.Send 回客户端)+apps.ResolvePackage;router=Router{h}.Dispatch+registerAll(fanout 群发)。main 只 hub.New→router.New→两个 WS 端点。**真机验证 launch/ui_dump 行为不变**。

- **P3 native**:cgo 的 C 必须留在其 Go 包目录(inject.c 在 motion/、match.cpp 在 images/,编进 agent.bin,不能集中);独立 .so 源码在 agent/yolo/native/;运行时 .so 全归 `agent/resources/libs/<abi>/`,模型在 resources/models/。**magisk 模块已同步**新 agent+libyolo+libopencv+libc++_shared+yolov8n 模型,service.sh 开机拷模型到 /data/local/tmp 再 LD_LIBRARY_PATH=$MODDIR 拉起,zip 已重打包。

相关 [[agent-framework]] [[yolo-ncnn-own-so]] [[motion-inject-c-32bit]]。详见 HANDOFF §3.1/3.2/3.3。

**Bug 复查(2026-07-20,子代理扫+已修)**:① **HIGH 重连竞态**——`RemoveDevice` 原按 id 删,旧连接的 defer 会误删刚重连顶替上来的活设备(表现:设备莫名下线);修=按 `*Device` 实例身份校验 `devices[id]==dev` 才删(main defer + reaper 都传 dev)。② 并发截图串味/丢帧 → `OnScreenshot` 改 FIFO 只发最老一个 waiter + 超时摘除自己。③ agent 同步命令阻塞读循环 → `core.Session.Run` 加命令 worker 队列(读只入队、worker 顺序执行、保序不阻塞读)。④ H264 Start/Stop 竞态漏杀 screenrecord → loop 赋值 s.cmd 时复查 running 补杀。⑤ images `&slice[0]` 空缓冲加守卫。⑥ `motion.Text` 走 sh 有注入 → 单引号包裹转义。⑦ `fanout` 同设备重复下发 → 批量跳过等于主设备的 id。已确认无数据竞争/NAL越界/cgo 结构体错位。未修(设计广度):屏幕旋转坐标、fgApp 恒空、截图无 req-id 精确匹配。
