---
name: ide-openidea-build
description: 基于 openidea 构建 AutoAgent IDE 的实际步骤与踩坑（构建、品牌、便携工具链、agov 集成）
metadata:
  node_type: memory
  type: project
  originSessionId: ide-openidea-build
  modified: 2026-11-21T19:40:00.000Z
---

2026-11-21 实做记录：基于 openidea 0.1.49 fork 出 AutoAgent IDE，便携工具链 + agov 构建器。

## 1. 仓库与产物

```
E:\Code\autoagent-ide\         fork（git，upstream=github.com/l0ng-ai/openidea）
  产物：<repo>\target\release\openidea.exe（cargo 包名还是 openidea，不是 src-tauri/target）
  便携：E:\Code\AutoAgentIDE-portable\AutoAgentIDE.exe（assemble-portable.ps1 复制并改名）

v2\cmd\agov\                   构建器（init/build/devices/run）
v2\deploy\ide\                 toolchains.json / verify / build-portable / assemble / make-goproxy
```

## 2. 构建命令（Windows）

```powershell
pnpm install                      # 用 npmmirror 源；装 pnpm 用 npm i -g pnpm
npx vite build                    # 前端；跳过 pnpm build（见坑 1）
npx tauri build --no-bundle --config tauri.build-override.json
# 冷构建 42 分钟，改前端/品牌后的增量重建 ~33 分钟（app crate 很大）
```

**坑 1**：`pnpm build` 里的 `node scripts/check-webkit.ts` 在 Node 22 直接跑 .ts 报
`ERR_UNKNOWN_FILE_EXTENSION`。对策：单独 `npx vite build`，再用
`tauri.build-override.json`（`{"build":{"beforeBuildCommand":""}}`）关掉钩子。

**坑 2**：`--config '{"...":""}'` 在 cmd 里会被吞引号 → 必须用配置文件传入。

## 3. 品牌改动点（少而准）

| 文件 | 改动 |
|---|---|
| `src-tauri/tauri.conf.json` | productName→AutoAgentIDE、identifier→com.tucoke.autoagentide、version→0.1.0、window.title |
| `index.html` | `<title>AutoAgent IDE</title>` |
| `src-tauri/src/lib.rs` / `windows_webview_recovery.rs` | `.title("AutoAgent IDE")` |
| `src-tauri/src/menu.rs` | 应用名 + `About AutoAgent IDE` |
| `src/platform/locales/*.json` | `"app.title.default": "AutoAgent IDE"`（否则窗口标题仍是 OpenIDEA） |
| `src/workbench/TitleBar.tsx` | 兜底 `name ?? "AutoAgent IDE"` |
| `src-tauri/icons/*` | `npx tauri icon <1024.png>` 生成全套 |

内部标识（`openidea` 前缀、CSS 类名、MCP name）**不动**，只改用户可见文案。

## 4. 便携工具链

```
toolchains/{go,android/{ndk,platform-tools,apktool,signing},java,agov,ios}
```

开发期用 `mklink /J` 指向 AutoGo 的 IDE 目录（省 1.4GB 复制），**发布前必须换成真实文件**。
`verify-toolchain.ps1` 按 `toolchains.json` 检查必需/可选（ios 为可选）。

## 5. 便携启动器（关键）

`start-autoagent.cmd` 注入 GOROOT/GOPATH/GOMODCACHE/GOPROXY(file://)/NDK/JDK，以及
`OPENIDEA_CONFIG_DIR` / `OPENIDEA_DATA_DIR` / `OPENIDEA_LOCAL_DATA_DIR` / `OPENIDEA_LOG_DIR`
把 IDE 自身的数据也留在便携目录（实测日志：
`data_dir="<root>\data\user\com.tucoke.autoagentide"`）。

**坑 3**：`.cmd` 必须 **ASCII + CRLF**。UTF-8 中文注释或 LF 换行会让 cmd 逐字拆行，
报 `'内置' is not recognized`、`'C:\Program' is not recognized`。

## 6. agov 构建器（端到端已验证）

```
agov init -dir X                 → 15 个文件（模板含 resources/libs 原生库）
agov build -project X -abi arm64-v8a
   → 真身复制临时目录 → module 行与内部 import 前缀改写成项目 require 的路径
   → -modfile 放项目目录 + -mod=mod → NDK clang 编译（自动选 android24 包装）
   → 产物 bin/app-arm64-v8a（2.44 MB），构建后清理临时 modfile
agov devices                     → adb 设备列表
```

前置：`apps/sdk/go/native/build-kit.ps1 -All` 生成 libagovkit.so（40KB/abi）；
opencv/yolo/ppocr/libc++_shared 从 payload 拷入模板 `resources/libs/<abi>`。

## 7. 离线模块代理

`deploy/ide/make-goproxy.py` 生成 file:// 代理（agov-sdk@v0.1.0，35KB）。
清空 GOMODCACHE 后 `go mod download` + `go build` 通过 —— 便携 IDE 断网可 go get。

## 8. 追加（同日晚）

**调试器**：openidea 的 Go 语言定义（`languages/go.toml`）用 `gopls` 与 `dlv`（DAP：`dlv dap --listen 127.0.0.1:<port>`），
都从 PATH 找。内置 Go 自带 gopls 但没有 dlv → 用
`GOBIN=<tmp> go install github.com/go-delve/delve/cmd/dlv@latest`（走 goproxy.cn）
再拷到 `toolchains/bin/dlv.exe`（22 MB），启动器 PATH 加 `toolchains\bin`。

**注意**：`toolchains/go` 是 junction（指向 Program Files），直接 `go install` 写入会
`Access is denied` → 必须先装到临时 GOBIN 再复制。

**updater**：默认配置会联网查 `github.com/l0ng-ai/openidea/releases/latest`（日志可见 403/超时）。
离线产品要删掉 `plugins.updater` 配置块（`src/commands/window.rs` 里没 endpoints 时
直接返回 `updates are not configured`，不会再联网），并去掉菜单里的 Check for Updates…，
`bundle.createUpdaterArtifacts` 置 false。改完需重建（app crate ~33 分钟）。

**打包**：`package-zip.ps1` 用 robocopy 实体化 junction（排除 iOS 工具链、data），
7z `-mx=3 -mmt=8` 压成 zip，再解压校验 exe/toolchains.json/launcher/go.exe/agov.exe 是否都在。
1.28 GB → 473 MB。

**真机验收脚本**：`verify-deploy.ps1`（无设备时明确报错；有设备时 init→build→读 ELF 头判 aarch64→adb push→执行）。
裁剪版 NDK **没有 llvm-objdump**，所以架构判断改成读 ELF 头（e_machine 0xB7=AArch64，0x3E=x86_64）。

**坑 4（致命）**：只删 `plugins.updater` 配置、但保留
`.plugin(tauri_plugin_updater::Builder::new().build())` 注册 → 启动即 panic：

```
ERROR panic: thread 'main' panicked at src-tauri/src/lib.rs:327:
error while running OpenIDEA: PluginInitialization("updater",
  "Error deserializing 'plugins.updater' ... invalid type: null, expected struct Config")
```

对策：**连注册一起删**。`commands::window` 里所有更新命令都先过
`updates_configured()`（读 `plugins.updater.endpoints` 或 `OPENIDEA_UPDATE_ENDPOINT`），
未配置时返回 `updates are not configured`，不会碰插件状态。

## 9. 部署链路打通（2026-11-22，模拟器验证）

没有真机时用 AVD 顶上：本机 AVD `agov27`（x86_64，Android 8.1）。
系统镜像缺失时直接从 Google 仓库补：

```
curl -L -o x86_64-27_r01.zip https://dl.google.com/android/repository/sys-img/android/x86_64-27_r01.zip
7z x x86_64-27_r01.zip -o"D:\Program Files\AS_SDK\system-images\android-27\default\x86_64"
# 注意：压缩包里还有一层 x86_64/，要展平
emulator -avd agov27 -no-window -no-audio -no-snapshot -gpu swiftshader_indirect
```

**踩坑：cgo 产物在设备上 `CANNOT LINK EXECUTABLE ... libc++_shared.so not found`**
→ `agov run` 必须把 `resources/libs/<abi>` 下的 `.so` 一起推到
`/data/local/tmp/agov-app-libs`，再用 `LD_LIBRARY_PATH` 执行（已实现）。

`verify-deploy.ps1` 两个坑：
· `adb devices` 的序列号要用正则 `^(\S+)\s+device$` 取，别按空白切（会取到 "e"）
· 原生程序往 stderr 写日志会被 PowerShell 当错误 → 运行期间放宽 ErrorActionPreference

实测输出（x86_64 模拟器）：

```
agov build -abi x86_64   → bin/app-x86_64 2.55 MB（ELF x86_64）
agov run                 → 推 5 个 .so
AutoAgent 启动
屏幕: 1080 x 1920        ← SDK 截屏（shell screencap 回退路径）可用
结束
RESULT: PASS
```
