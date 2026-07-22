---
name: architecture-scope
description: "定档架构:不要虚拟屏/一机一实例,自研薄栈不绑AutoGo闭源核,识别混合(端上纯Go找图已验证)"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-22T06:59:26.770Z
---

**2026-07-19 锁定的架构决策:**

1. **不要虚拟屏(一机多开)** —— 用户明确不需要。这去掉了 AutoGo 唯一真正难复刻的护城河。形态 = **N 台物理手机,每台跑 1 个实例**(经典手机农场群控)。

2. **自研薄栈,不绑 AutoGo 闭源核** —— 之所以离开 AutoGo,就是它 1.16.2 把 H.264 core 关了(闭源、作者说关就关);为找图/CV 再回去依赖它 = 请回同样风险,且商用授权不明。既然不要虚拟屏,AutoGo 已无不可替代之处。

3. **手机端(每台/单实例,纯 Go 二进制,已跑通)**:采集(screencap/screenrecord,低延迟可上 scrcpy)+ 注入(root 走 /dev/input;无 root 走 adb,看 ROM)+ 找图 + 唤醒(svc power)。

4. **识别混合**:高频"找图→点击"紧循环放**端上**(纯 Go 模板匹配已真机验证:1440×3200 找 200×200 图标,F=8 匹配 50ms + raw 截图 150ms,置信 1.0);疑难/语义交**服务端 LLM**。找图**不需要 Java**,是纯计算(C/Go/服务端皆可);需要更强/多尺度再自己链**开源 OpenCV**(不经 AutoGo)。

5. **只自研差异化**:编排服务端 + Web 控制台(含自定义操作面板)+ LLM 决策 + 多设备多用户管理。投屏/注入/CV/穿透尽量用成熟开源(scrcpy/OpenCV/frp/Caddy),不造轮子。

6. **远程**:公网服务端 + TLS(WebCodecs 需安全上下文,见 [[video-static-idr-hold]]);手机端 root-agent + Magisk 开机自启拨公网。

**可行性:高** —— 难的注入/投屏/传输/离线检测/找图这轮都真机验证过,剩下是产品化(鉴权/TLS/编排/低延迟)。相关:[[injection-no-root-needed]] [[autogo-core-video-disabled]] [[compat-first-requirement]]

**2026-07-22 明确"分层照抄 AutoGo"原则(用户:完全参考它、少踩坑)**:把"设备能力层"和"产品拓扑层"分开——
- **设备能力层 = 完全照抄 AutoGo(成熟、避坑)**:注入=`injectInputEvent`;**控件树=`UiAutomation`(不是无障碍!AutoGo APK 无 a11y 声明,libAutoGo.so 里 UiAutomation 出现23次)**;剪贴板/中文=ime(IClipboard/IME);ROM 兼容兜底照抄。见 [[autogo-reference]]。
- **产品拓扑层 = 我们自己的,绝不抄**:云端中心 server + LLM+MCP 编排 + React/Tauri 多设备控制台(AutoGo 是手机上 gin/rhino/imgui 自跑被连,那是它的形态,不是我们的)。
- **实现载体**:凡 Go(shell uid,adb 起,天生免 privshell)干不了的 **Java 框架能力**(injectInputEvent/UiAutomation/剪贴板/中文/通知/SMS),统一放进**一个常驻 Java 助手,命名 `utils`**(`com.autogov.utils`,app_process 起,agent 用管道驱动;= 我们版的 AutoGo shell.dex,但省掉它的提权+binder回传)。Go agent 负责编排 + 能自己做的 `pm/am/settings/dumpsys` + native(OCR/CV/YOLO/截屏/投屏)。
- **落地顺序**:①注入(injectInputEvent)②控件树(UiAutomation,最该补)③剪贴板/中文。每块动手前先读 AutoGo 对应实现。**我们没考虑到的缺口**:控件树自动化(最大)、injectInputEvent 打不了字(中文须走IME/剪贴板)、通知读取、Helper生命周期、旋转/多分辨率坐标、隐藏API跨版本(安卓14 InputManagerGlobal)。见 [[apk-shell-plan]]、[[motion-inject-c-32bit]]。
