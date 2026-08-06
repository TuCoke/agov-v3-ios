---
name: apk-size-hotupdate
description: APK 170MB 过大且 agent 版本与 APK 焊死导致热更新不友好;方案=assets 全外置按需下载(已探讨未实施)
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-06T02:16:48.961Z
---

2026-08-06 探讨,**待实施**。AutoAgent APK 打到 170.9MB,且 agent 只能随 APK 整包重装,热更新不友好。

实测体积构成(assets 共 143.7MB):x86 **82.2MB** / arm64-v8a 45.3MB / models 16.2MB。
单文件大头:`libopencv_java4.so` x86 **39.5MB**、arm64 21.6MB;`libppocr.so` x86 15.6MB;`libyolo.so` x86 15.3MB。

三个关键事实:
1. **x86 占 57%,只服务模拟器** —— 出货真机的包里背着 82MB 永不执行的代码。
2. `libopencv_java4.so` 是 OpenCV **完整 Java 绑定包**,而我们是 cgo 直调 C++ API,那层 JNI 绑定完全用不到,还含 dnn/calib3d 等没碰的模块(实际只用 imgproc 的 matchTemplate)。
3. **strip 无效** —— 实测 OpenCV 早已 stripped(0 收益),自编的 libyolo/libppocr 各只省 0.7MB。这条路别再试。

方案(按收益/成本):
- **A** 按 ABI 分包(gradle flavor):170→~70MB,半天,**不解决热更新**
- **B** ⭐ assets 全外置 + 首次启动按需下载:170→~5MB,2-3 天,**天然解决热更新**
- **C** 自编 OpenCV 只留 core+imgproc:再省 20-30MB,1-2 天,不解决热更新

**Why:** 现在 agent 版本与 APK 版本焊死,改一行 agent 就要重打 170MB 并让每台设备重装;外置后两者解耦,改 agent 只需传 10MB 到服务端,设备比对清单自动拉。

**How to apply:** 走 B,但可先用 A 垫一脚缓解。B 的改动比想象局部——agent 仍在 `/data/local/tmp/` 跑,只是 `AgentDeployer.deploy()` 的数据源从 `copyAsset`+`Shell.su cp` 换成"下载+sha256 校验+写入";按 ABI(本机那套)和按能力(不用 OCR 就不下 libppocr+OCR 模型)两层裁剪。必须做 sha256 校验(下坏的 .so 会让 agent 直接崩)+ 断点续传;离线场景保留"完整包"构建变体。服务端已在跑,加静态分发端点+版本清单即可。

相关:[[apk-shell-plan]] [[backend-layering]]
