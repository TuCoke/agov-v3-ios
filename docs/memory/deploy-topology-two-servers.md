---
name: deploy-topology-two-servers
description: "两台服务端并存(真机在本地/模拟器+手机控制台在VPS),本地改动到不了VPS,反复踩"
metadata: 
  node_type: memory
  type: project
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-27T11:21:08.577Z
---

设备/控制台分在**两台服务端**上,这一点查了半天才确认,别再假设"就一台":

- **本机服务端**(server.exe 在 `E:\Code\autogov1\server`,192.168.1.2:9091,HTTP)——**真机 63dfa249 连这台**,桌面 `http://localhost:9091` 控制台也是这台。启动 env 见下。
- **VPS 那台**(经 `frpc.api-y.cn` 到达,内网像 10.0.16.8=腾讯云 49.235.187.13)——**模拟器 00107067 连这台**,**手机浏览器的 HTTPS 控制台也是这台**(本机只有 HTTP,手机能显示"连接视频中"=安全上下文=HTTPS=不是本机)。

判据:①本机**没有 frpc 进程**,所以 `frpc.api-y.cn` 不是转发到本机;②本机 `:9091` 只有 127.0.0.1 的连接;③本机 server 日志只有 63dfa249、没有 00107067;④headless 打本地(127.0.0.1)订阅模拟器=0 包,打公网(wss://frpc.api-y.cn)才有。

**后果(反复踩)**:我在本机 build+重启服务端 / build webapp 到 `server/web`,**只影响本机这台(真机)**;模拟器和手机控制台都在 VPS,**看不到本机的任何改动**。要治手机/模拟器上的问题,**必须部署到 VPS**。

**截至 2026-08-27 攒着没上 VPS 的修复**:①闲置重连(server Go)②手机触摸重绑(webapp)③手机"连接视频中"竞态(webapp)④WebRTC 撕裂(webapp+server,见 [[webrtc-tearing-pframe-drop]])。**卡在没有上 VPS 的通道**——每次要先问用户:是不是 49.235.187.13、SSH 能上还是给替换包(Linux server 二进制 + web/ 目录)。

本机 server 重启 env(密钥走 `data/token.key` 文件、DSN 无参数版 store 会自动补 parseTime,所以只要设这几个即可):`AUTOGO_MYSQL_DSN`(root@49.235.187.13/autogov)、`AUTOGO_WEBRTC_IP=192.168.1.2`、`AUTOGO_WEBRTC_UDP=10000`、`AUTOGO_TURN_URL/USER/PASS`。命令行 `-addr :9091 -web E:\Code\autogov1\server\web`,WorkingDirectory=server。**没设 AUTOGO_STRICT**(本地宽松、落首个租户)。相关:[[conn-switch-endpoints]] [[frp-tunnel-todo]]
