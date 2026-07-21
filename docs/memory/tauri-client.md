---
name: tauri-client
description: "控制台客户端改用 Tauri v2(复用React前端,一套码出Win+安卓);Go server/agent不变;顺手解决手机视频(本地源=安全上下文)"
metadata: 
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-21T16:14:11.321Z
---

**决策(用户 2026-07-21):控制台/客户端用 [[react-console]] 的 React 前端 + Tauri v2 壳重构,一套码出 Windows exe + Android apk。** 之前纠结的核心事实:没有单一方案能同时 {Go写壳 + 复用React + 出手机},三选二——Wails=Go+React但只桌面;Fyne/Gio=纯Go但弃React;**Tauri=React+手机,壳是Rust(但基本不写Rust,自动生成模板)**。用户选 Tauri(一套码通吃,省一个壳)。

**关键澄清(用户一度以为"用Rust写前端"):前端仍是 React/TS 不变;Go server/agent 完全不变;Rust 只是 Tauri 那层看不见的薄壳(开窗口+装WebView+可启动Go server sidecar),基本零 Rust 代码。**

**为什么 Tauri**:①包小(用系统 WebView,不打包浏览器,~3-10MB;Electron 才大);②社区活跃(Tauri 基金会/Working Group,Rust 生态 star 最高之一);③**顺手解决手机视频黑屏**——Tauri 从本地源加载前端=安全上下文,WebCodecs 在桌面和安卓 WebView 都能解(对照 [[video-static-idr-hold]] 的"局域网HTTP黑屏")。

**架构**:`[Go server(不变,hub/WS/router)] ←WS← [Tauri App: React 控制台]`。桌面:server 作 Tauri **sidecar** 随 App 启动 = server+UI 合体;VPS:server 照样单独跑;手机:Tauri App 当客户端连远程 server。**agent 完全不动。**

**风险/待验**:①Tauri v2 **手机(Android/iOS)是 2024.10 才 GA**,比桌面新,案例少;②**安卓 WebView 的 WebCodecs 要在真机验**(现代机 WebView 支持,别假设);③Win 终端用户可能要 WebView2 运行时(Win10/11 基本自带);④新增 Rust + Tauri 构建链(Android 构建复用已装的 SDK/NDK/JDK,见 [[apk-shell-plan]])。

**落地步骤**:①装 Rust(rustup)+ Tauri v2 CLI;②在 server/webapp(现有 Vite+React)里 `tauri init`;③配 frontendDist/devUrl,前端连 `ws://localhost:9091`;④先编 Windows 桌面版跑通(server 作 sidecar);⑤`tauri android` 上安卓,真机验 WebCodecs 视频。**server+agent 逻辑一行不重写。**

**进展(2026-07-22)**:装了 Rust 1.97 + Tauri CLI 2.11;`tauri init`(identifier `com.autogov.console`,窗口 1280x820)。前端接了 Mantine + `useMediaQuery` 响应式 + canvas 触摸事件(手机点屏)+ `serverUrl` 设置(store.ts `serverBase()`:Tauri 默认连 127.0.0.1:9091、可填 ip:port;浏览器仍用 location.host)。**✅ Windows 桌面已验证**:`tauri build --no-bundle` 出 `app.exe`(**8.3MB**),开窗 + WebView 连上 9091。**✅ 安卓 APK 已构建**(arm64 debug 130MB,.so 未裁)。构建/使用细节 + 两个 Windows/MIUI 坑的解法见 `server/webapp/README.md`。**两个环境坑(非代码问题)**:①Win 编安卓要**符号链接权限**(开发者模式/管理员;免管理员绕法=拷 .so 进 jniLibs + `gradlew assembleArm64Debug -x rustBuildArm64Debug`);②MIUI 装 APK 被拦(那是"USB安装"开关≠注入的"USB安全设置"),只能手动装。**待办**:真机装 Tauri APK 验 WebView 的 WebCodecs 视频;桌面 server 作 sidecar;release 瘦身;UI 按 [[ui-ux-principles]] 用 Mantine 完善(减少人工操作)。x86 agent + APK assets 的 touch 回退 bug 同源待重编([[agent-connection-robustness]] 里 motion touch 修复)。
