# src-tauri —— Tauri 壳(Rust 这层到底干了啥)

> 给不熟 Rust 的人看:**这一层几乎没有我们写的代码**,就是 Tauri 自动生成的一层"薄壳"。它的唯一职责:**开一个原生窗口,把 `../dist` 里的 React 前端装进系统 WebView 显示,并打包成 Windows exe / Android apk**。业务逻辑一行都不在这里——业务在 React 前端和 Go `server`/`agent` 里。

## 一句话原理

```
main.rs → lib.rs 启动 Tauri → 读 tauri.conf.json → 开原生窗口(系统 WebView)
        → 加载 ../dist 的 React 前端 → React 用 WebSocket 连 Go server(不变)
```

Rust 在这里**只当"外壳"**:不碰视频、不碰设备、不碰 WS 协议。所以你改功能基本都在 `src/`(前端 React)和 Go 后端,**很少动这里**。

## 每个文件是啥

| 文件/目录 | 作用 | 你要不要动 |
|---|---|---|
| **`tauri.conf.json`** | **最主要的配置**:窗口标题/大小、App 标识 `identifier`、`frontendDist`(=`../dist`,前端构建产物)、构建前跑 `npm run build`、图标、安卓配置 | ✅ 常改(窗口/标识) |
| `src/main.rs` | 桌面入口,就一句 `app_lib::run()` | ❌ 基本不动 |
| `src/lib.rs` | 真正入口(桌面+手机共用),~15 行:建 Tauri app、debug 下挂个日志插件、`run()`。**只有当你想加"JS 能调的原生命令"时才在这里写 Rust**——我们没这需求 | ❌ 基本不动 |
| `Cargo.toml` | Rust 的依赖清单(相当于 Rust 版 package.json):tauri / serde / log | ⚠️ 加 Tauri 插件时才动 |
| `Cargo.lock` | 依赖锁定(自动生成,入库保证可复现) | ❌ 自动 |
| `build.rs` | 构建脚本,跑 `tauri_build`(处理 conf + 权限) | ❌ 不动 |
| `capabilities/default.json` | **Tauri v2 权限白名单**:窗口/前端能调用哪些原生能力。默认 `core:default`。要用某些原生 API 才在这加 | ⚠️ 需要时动 |
| `icons/` | App 图标(各平台各尺寸) | 换 logo 时动 |
| `gen/`(不入库) | `tauri android/ios init` 生成的**平台工程**(Android gradle 工程等)+ 编出的 `libapp_lib.so`。换机重跑 init 生成 | ❌ 自动生成 |
| `target/`(不入库) | Rust 编译产物(几 GB) | ❌ 自动 |

## `tauri.conf.json` 关键字段(要改就改这)

```jsonc
"productName": "autogov-console",       // App 名
"identifier": "com.autogov.console",    // 包标识(安卓包名/桌面 App ID,不能是默认 com.tauri.dev)
"build": {
  "frontendDist": "../dist",            // 加载哪儿的前端(npm run build 出的 dist)
  "devUrl": "http://localhost:5173",    // tauri dev 时连 vite 开发服
  "beforeBuildCommand": "npm run build" // 构建前自动先构建前端
},
"app": { "windows": [{ "title": "...", "width": 1280, "height": 820 }] }
```

## 前端怎么找到 Go server

Rust 壳**不代理网络**;是 React 前端自己用 WS 连 server。见前端 `src/store.ts` 的 `serverBase()`:Tauri 里默认连 `ws://127.0.0.1:9091`,可在 App「⚙ 设置 → 服务端地址」改(手机填 PC/VPS 的 ip:port)。

## 构建/使用

见上级 [`../README.md`](../README.md)(桌面 `tauri build`、安卓 `tauri android build`、以及 Windows 符号链接 / MIUI 装 APK 两个坑的解法)。

## 注:crate 名叫 `app`

`Cargo.toml` 里 crate 名是 `app`,所以 `--no-bundle` 编出的可执行文件是 `app.exe`;正式产物名看 `tauri.conf.json` 的 `productName`(autogov-console)。想让 exe 直接叫 autogov-console 可改 crate 名,非必需。
