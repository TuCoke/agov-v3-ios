---
name: agent-framework
description: 设备端框架 agent/ 按能力分包(仿AutoGo);cgo-OpenCV找图+ /dev/input点击真机闭环已通
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T09:00:37.861Z
---

**2026-07-19 重构:把散乱探针(findimg/visioncv/root-agent/adbagent)收敛成一个按能力分包的框架 `E:\Code\autogov1\agent\`(module `autogov1/agent`),仿 AutoGo 的分包风格,便于后续对齐 AutoGo + 加自研功能。**

**包结构:**
- `shell/` — 统一 `sh -c` 执行(input/svc/wm 是脚本,必须走 sh -c)
- `device/` — Size/Model/Serial/Battery/AndroidVersion/Wake/Sleep/Foreground
- `motion/` — 注入:Tap/Swipe/TouchDown-Move-Up/Key/Text(归一化 0..1)。injector.go 直写 /dev/input(协议B);无注入器回退 `input` 命令
- `images/` — 找图:FindImage/FindImageMultiScale(**cgo 调 OpenCV**,match.cpp 里 cv_match_pyramid 金字塔 + cv_match_multiscale)。找图=纯计算,不要 root/Java
- `capture/` — ScreencapGray(raw→灰度,找图用)/ Thumbnail/Screenshot(JPEG)/ H264Stream(screenrecord,含空闲刷新解决静止黑屏)
- `transport/` — WS 线程安全写 + 二进制分帧(BinVideo/Thumbnail/Screenshot)
- `main.go` — WS agent:注册/心跳/缩略图/命令分发(tap/swipe/touch/key/text/wake/sleep/screenshot/video_start/stop/**findtap**);另有本地 `-find <tpl> -tap` 模式直接验证闭环

**真机闭环已通(MI 5X root)**:`-find tpl_store.png -tap` → 截图930ms(老机慢)+ OpenCV找图55ms 置信1.0 + /dev/input点击 → 前台变 com.xiaomi.market(应用商店真的打开)。

**构建(cgo 交叉编译,必须):** NDK r27c(`C:\Users\Public\android-ndk-r27c`)+ OpenCV Android SDK(`C:\Users\Public\OpenCV-android-sdk`)。
`CC/CXX=<ndk>/.../aarch64-linux-android21-clang(++).cmd`,`CGO_ENABLED=1 GOOS=android GOARCH=arm64`,`CGO_CXXFLAGS=-I<opencv>/jni/include`,`CGO_LDFLAGS=-L<opencv>/libs/arm64-v8a -lopencv_java4 -llog`。
**运行时随包带**:agent.bin + libopencv_java4.so(22MB)+ libc++_shared.so(NDK sysroot),`LD_LIBRARY_PATH=/data/local/tmp`。

**启动/自启(2026-07-19 已完成)**:
- `run.bat`:root 走 cgo 交叉编译 agent(NDK+OpenCV,`%OCV:\=/%` 转正斜杠路径)→ 推 agent.bin + libopencv_java4.so + libc++_shared.so 到 /data/local/tmp → adb reverse → su 运行(LD_LIBRARY_PATH=/data/local/tmp);无 root 回退 adbagent。agent 启动即 device.Wake()。
- `magisk-module/`(v0.2.0):开机自启新 agent。bundle: agent + libopencv_java4.so + libc++_shared.so;service.sh 里 `svc power stayon true`(唤醒常亮)+ `LD_LIBRARY_PATH=$MODDIR` 守护重启;server.txt 填服务端(局域网IP或wss域名)。已打包 `autogo-agent-magisk.zip`(14M,Magisk 刷入)。.sh 必须 LF。
- 清理:已删 findimg/visioncv/旧 zip。

**扩展方式(对齐 AutoGo)**:在对应包加函数(images 加找色/OCR/YOLO、motion 加多指、device 加更多信息),或加新包。**待办**:①WS `findtap` 控制台接线(agent 侧已实现,还差服务端 handleClient/handleAgent 转发 + 网页上传模板 UI;protocol.go 的 Cmd/ClientMsg/ServerMsg 字段已加);②删 android-agent(294M,AutoGo副本)+ root-agent(被 agent 取代,删后 run.bat/magisk 已不引用它)。相关:[[architecture-scope]] [[video-static-idr-hold]] [[injection-no-root-needed]]
