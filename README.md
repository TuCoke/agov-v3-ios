# AutoGo 云控(安卓,WebSocket + frp)

安卓群控 / 远程投屏。**传输用 WebSocket(不用 WebRTC),跨网用 frp 内网穿透。**
三端:**设备端 Agent(手机)** ↔ **服务端 Server(PC/云)** ↔ **控制端 Web(浏览器)**。
设计文档见 [design/](design/),入口读 [design/framework-overview.md](design/framework-overview.md)。

## 目录

```
android-agent/    设备端 Agent —— AutoGo 插件工程(module app),经 GoLand 插件 Run 部署到手机
  main.go         WS 客户端:拨出连服务端 + 注册 + 断线重连(默认服务端地址在此,部署前必改)
  commands.go     执行命令:touch/tap/swipe/key/text/video_start/video_stop(motion/ime)
  tasks.go        心跳 + 低频缩略图上报(images.CaptureScreen)
  conn.go         线程安全 WS 写
  protocol.go     消息协议
  AutoGo/         AutoGo SDK(含 core 桩;真实 H.264 实现由手机上的 com.auto.go 运行时提供)
  resources/      libs/*.so + assets + META-INF/Android.toml(插件打包用)
server/           服务端 —— 纯 Go,直接编译运行
  hub.go          设备注册表、订阅式视频、命令路由、二进制中转
  main.go         /agent(设备)+ /client(浏览器)两个 WS 端点 + 静态网页
  web/index.html  控制端网页:设备网格 + 详情(WebCodecs 解 H.264)+ 点击回传
mock/e2e/         纯 Go 端到端自检(无需真机,验证服务端链路)
```

## H.264 投屏链路(WebSocket)

```
手机: core 硬编码 H.264(Annex-B) ──[0x00]+帧──> WS ──> Server
Server ──[0x00][idLen][id]+帧──> 浏览器 ──> WebCodecs VideoDecoder ──> Canvas
浏览器点击画面 ──归一化坐标──> Server ──> 手机 motion 注入
```
- 网格态:手机每 2s 上报一张低质量 JPEG 缩略图([0x01]),省流量。
- 详情态:浏览器订阅某台 → Server 通知手机 `video_start` 开 H.264,退出 → `video_stop` 停。

## 真机部署(按用户选择:AutoGo 插件 Run)

**前置**:手机已装 `com.auto.go`,已用激活命令确认可运行:
`adb shell sh /sdcard/Android/data/com.auto.go/files/run.sh`

1. **同一局域网**:PC 和手机连同一个 WiFi(手机现在在 `192.168.10.x`)。用 `ipconfig` 查 PC 的局域网 IP。
   > 注意:关掉 Clash/代理的 TUN 模式,否则局域网直连会被代理劫持。
2. **改服务端地址**:编辑 [android-agent/main.go](android-agent/main.go) 顶部
   `const defaultServer = "ws://<PC的局域网IP>:9091/agent"`。
3. **启动服务端**(PC 上):
   ```bash
   cd server && go build -o ags.exe . && ./ags.exe -addr :9091 -web ./web
   ```
4. **GoLand 里 Run**:用 AutoGo 插件打开 `android-agent` 工程 → 连接设备(adb 已识别 63dfa249)→ 点插件 **Run**。
   插件会交叉编译 arm64 并经 `com.auto.go/run.sh` 部署+启动 agent。
5. **看投屏**:浏览器打开 `http://<PC的局域网IP>:9091/` → 设备出现在网格 → 点开看实时 H.264,画面上可点击操控。

## frp 内网穿透(跨网远程时)

服务端在内网时,用一台公网 VPS 跑 frps,PC 上 frpc 把 9091 映射出去:

```ini
# frpc.ini(PC 侧)
[common]
server_addr = <VPS公网IP>
server_port = 7000
token = <你的token>

[autogo-cloud]
type = tcp
local_ip = 127.0.0.1
local_port = 9091
remote_port = 9091
```
然后:agent 的 `defaultServer` 改成 `ws://<VPS公网IP>:9091/agent`;浏览器访问 `http://<VPS公网IP>:9091/`。
WebSocket 走 TCP,frp 直接透传,无需额外配置。生产务必加 token + 鉴权 + wss。

## 本地自检(无需真机)

```bash
cd server && go build -o ags.exe . && ./ags.exe &      # 启动服务端
cd mock/e2e && go run . -server 127.0.0.1:9091          # 期望: 6 通过, 0 失败
```

## 已验证 / 待真机确认

- ✅ 服务端控制平面(注册、设备列表、订阅式 video_start/stop、命令路由、缩略图/视频中转)—— e2e 6/6。
- ✅ android-agent 主机编译 + android/arm64 交叉编译均通过。
- ⏳ 真机:插件 Run 部署后,H.264 端到端投屏 + 点击操控(需 PC/手机同网 + 改好 IP)。
