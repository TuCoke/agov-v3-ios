# local-kernel —— 单机版本地内核

一台手机上自己跑完整条链:

```
用户一句话 → brain(决策)→ MCP(工具)→ hub → agent 能力 → 真机动作
```

和云控版的唯一区别:`hub / mcp / brain` 跑在**这台手机里**,不在服务器上。
截图和模型请求由手机**直连模型厂商**,不经我们的服务器(服务器只发授权票据)。

## 为什么是独立模块

`agent/` 是已经在真机上服务的东西,给它加 `-local` 分支就得改它的 main、go.mod、
构建脚本,任何一处失手都会影响正在跑的设备。这边只**引用**它:

- 能力靠 `agent/commands` 的 `init()` 自注册 → `_ "autogov1/agent/commands"` 一行拿到全部
- 主循环在 `core.Session.Run()` 里,不在 agent 的 main 里

所以自己写一个 main 就够,**`agent/` 一个字节没改**。依赖方向单向:
`local-kernel → agent(能力) + server(hub/mcp/brain)`,反向零依赖。

## 文件

| 文件 | 干什么 |
|---|---|
| `main.go` | 装配:hook 接线 → 单例锁 → 起本地服务 → 起 Session 连自己 |
| `kernel.go` | hub + MCP 装配,注入点填"全放行"(单机版没有租户/权限) |
| `agentws.go` | 本地 `/agent` WS —— server 那份 `handleAgent` 的单机版孪生 |
| `api.go` | 给 APK 的本地 API:`/status` `/task` `/task/pause` `/task/stop` `/events`(SSE) |
| `events.go` | brain 日志 → APK 要的 `step`/`acting`/`state` 事件 |
| `phrase.go` | 动作人话化(`tap_element{i:3}` → 「点击「WLAN」」) |
| `assets_dex.go` | 内嵌 utils.dex 并释放(dex 必须与二进制配套) |

## 构建

```powershell
powershell -ExecutionPolicy Bypass -File build.ps1 -Abi x86_64      # 雷电
powershell -ExecutionPolicy Bypass -File build.ps1 -Abi arm64-v8a   # 真机
```

材料和云控版完全一样(NDK r27c + OpenCV SDK + `agent/resources/libs/<abi>/{libyolo,libppocr}.so`)——
本模块 import 了 agent 的 cgo 能力包,链接参数必须一致。

两个必须给的编译参数(缺了都是静默/难查的失败):

- `-checklinkname=0` —— 依赖链里的 `anet` 用 `//go:linkname` 引了 `net.zoneCache`
- `-lppocr` —— agent 的 ppocr 包总是 cgo 链接它,少了报 `undefined ppocr_*`

## 跑

```bash
adb push kernel-amd64.bin /data/local/tmp/gk/
adb shell "cd /data/local/tmp/gk && LD_LIBRARY_PATH=/data/local/tmp/gk \
  nohup ./kernel.bin -id emu -apitoken <随机口令> </dev/null >kernel.log 2>&1 & exit"
```

**`</dev/null` 不能省** —— 省了 adb 会话不返回,而且那个会话一断就把内核带走
(真机上撞过:表现是"内核莫名消失")。

调试时从 PC 访问回环 API:`adb forward tcp:19099 tcp:9099`。

## 两条硬约束

1. **和云控 agent 互斥**。单例锁用的是**同一个名字** `@autogov1-agent` —— 两个内核在
   一台手机上会抢同一个 UiAutomation 槽位,抢输的那个控件树/粘贴/滚动全废,而投屏和
   点击照常工作,是最难查的一类故障。共用锁名让第二个内核**起不来并明确报错**。
2. **API 只绑回环 + 口令**。这个 API 能发任务、能拿截图。绑到 `0.0.0.0` 等于把手机交给
   同一个 WiFi 下的任何人;而只绑回环仍挡不住同机其它 App,所以 APK 启动内核时传一个
   随机口令(`-apitoken`),双方都有,别人没有。

## 模型配置为什么随任务下发

内核是 shell 身份,**读不到 App 的私有目录**;而把用户的 API Key 写到 shell 能读的
共享位置(`/data/local/tmp`)就等于半公开 —— 同机任何应用都能读走。

所以 `POST /task` 的 body 带 `base/key/model`,Key 只在回环 HTTP 里走一次,内核用完就扔,
**不落盘、不写日志**。

## 已验证(雷电 x86_64,Android 9,无 root / shell 身份)

- 内核起来:utils.dex 释放 → `/dev/input` 注入器就绪 → 框架桥就绪 → hub/MCP 监听 → API 监听 → Session 注册上线
- `GET /status` → `{"online":true,"busy":false}`;无口令访问被 403 挡住
- `POST /task`「打开设置,进入 WLAN 页面」→ **3 步完成**,截图确认真的停在「网络和互联网」页
- `GET /events` SSE → `state` / `step`(带人话动作 + 模型想法)/ `acting`(注入前信号)三种事件都按设计发出
- 单例互斥:第二次启动被挡,日志明确写「已有内核在运行」

## 真机测出来的两件事(产品层面)

**① 任务可以把自己的网络掐断。** 测「打开飞行模式」时,模型第 5 步真的点了飞行模式开关 →
网络断 → 后续决策 `no such host` → 任务失败。这不是 bug,是本地版的**固有风险**
(模型在云上,而任务能改本机网络)。要处理的话应该是:检测到断网时给一句人话
(「任务把网络关了,后面看不见了」),而不是甩一个 DNS 错误。

**② 坐标模型说不出"点了什么"。** `autoglm-phone` 走千分制坐标协议,给的是 `tap{x,y}`,
没有控件名 —— 悬浮窗上会连着好几条「点击屏幕」。已缓解:拿不到名字时按坐标给方位
(「点击屏幕右上」)。真正的解法是让模型走 `tap_element`(控件语义),那是另一种方言的事。

## APK 打包与自激活(2026-09-04 雷电验证)

`locaAgent/build-apk.ps1` 一条命令出成品:编内核 → 铺进 assets → 打 APK。

```powershell
powershell -ExecutionPolicy Bypass -File build-apk.ps1                       # arm64(真机)
powershell -ExecutionPolicy Bypass -File build-apk.ps1 -Abi x86_64 -Install  # 雷电,顺手装上
powershell -ExecutionPolicy Bypass -File build-apk.ps1 -Abi x86_64 -SkipKernel  # 内核没改,只重打 APK
```

产物 `Gomaton-<abi>.apk`(x86_64 实测 **61.5 MB**:内核 15MB + OpenCV 56MB + yolo/ppocr 32MB
+ 模型 16MB,APK 压缩后 61.5MB)。用户拿到的就是这一个文件 —— 内核、原生库、模型、
输入法全在里面,不需要电脑、不需要 adb、不用再下载任何东西。

**默认只打一个架构**:带全架构 170MB,而每台手机只用得上一份。

### APK 怎么把内核弄起来

三个身份互相看不见对方的地盘,所以要绕一圈(`activator/Deploy.java`):

```
APK(普通应用)→ 写到自己的外部私有目录 /sdcard/Android/data/<pkg>/files/gk
             → 生成 start-kernel.sh(带一个随机口令 -apitoken)
shell(adb/su)→ 执行那个脚本:cp 到 /data/local/tmp/gk + chmod +x + nohup 起来
```

- APK 写不了 `/data/local/tmp`(shell 的地盘)
- 内核要 shell 身份才能注入点击/读控件树
- `/sdcard` 挂了 noexec,放那儿的二进制不能直接执行

拿 shell 的三级阶梯(`activator/Activator.java`):**root → adb-tcp 已开 → 无线调试配对**。

### 已验证 / 未验证

**通了**(雷电 x86_64 / Android 9 / 无 root):
- 一键打包 → 61.5MB APK
- APK 自己铺资源 + 生成带随机口令的启动脚本
- 内核用那个脚本起来;口令校验生效(不带口令访问 `/status` 返回 403)
- App 显示「内核 运行中 / 模型 已配置」
- 从 App 界面点预设任务 + 开始执行 → 内核真跑(observe/控件树在走)
- 退出 App 后悬浮窗自动出现,一行显示进度 + 停止
- 「全部停止」真的把内核停掉(日志实证 `[api] 收到停止请求,内核退出`)

**没通 / 没验**:
- **adb-tcp 那一档在雷电上握手失败**(`Stream closed`)—— 雷电的 adbd 不接受 libadb 客户端。
  真机上这一档也很少用到(那是"以前用电脑开过 tcpip"的机器),**主路是无线调试,只能真机验**。
- 输入法(ADBKeyBoard)自动安装接进内核了,但这台没验到日志。
- 任务跑到第 4 步后模拟器 offline —— 雷电本身不稳还是任务动作导致的,**没有证据,不下结论**。

### 两个"改了才通"的坑

1. **Android 9+ 默认禁明文 HTTP,连 127.0.0.1 也拦。** 表现极其误导:App 显示"内核未连接",
   而内核明明在跑、从电脑 curl 也通。修法是 `res/xml/network_security_config.xml`
   只给回环开明文(不要图省事写 `usesCleartextTraffic="true"` —— 那是给整个 App 开全网明文)。
2. **口令要在每个碰内核的入口都设一次。** 只在看护服务里设的话,主界面自己探活时 token
   还是空的 → 内核回 403 → 界面误报"内核未连接"。现在 MainActivity / KernelService /
   OverlayService 三处都设。
