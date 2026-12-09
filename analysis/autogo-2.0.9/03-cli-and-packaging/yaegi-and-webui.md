# 03-3. Yaegi 源码解释器 (`libgoeval.so`)、DAP 调试器与 WebUI 运行时

本章基于 `archive-02`（630 文件）完整可读源码与 `references/webui.md`，详细拆解 AutoGo 2.0.9 的**免编译快跑、在线断点调试与 WebUI 自动注入**三大核心能力。

---

## 1. Yaegi 源码解释器架构 (`libgoeval.so` / `libgoeval.dylib`)

### 1.1 为什么命名成 `libgoeval.so`？
- 从 ELF 头实测：`Type=SharedObject (ET_DYN)`, `Entry=0xF28F38`, `DT_NEEDED=[libdl.so, libc.so]`，**本质是一个 Go PIE 可执行程序**（不是被 `dlopen` 加载的动态库）。
- 命名成 `libgoeval.so` 是为了配合 Android 10+ (API 29+) 的 W^X 安全限制：APK 的 `extractNativeLibs=true` 会将其释放到 `/data/app/.../lib/arm64/libgoeval.so`，该目录拥有执行权限，宿主可直接 `execve` 运行。

### 1.2 入口与三种运行模式（`archive-02/eval.go`）

| 启动参数 | 模式 | 流程 |
|---|---|---|
| `-version` | 版本查询 | 打印 `v2.0.9` |
| `-run <project.zip>` | **快速源码运行** | 解压 ZIP 进内存 `fstest.MapFS` → 逐文件 `PreprocessSource` → 注入全部符号 (`mergeAllSymbols` + `debugWebUIExports`) → `i.EvalPath("app")` |
| `-run <main.go>` | **单文件快跑** | 校验仅支持 `package main` 且非 `_test.go`（无资源/embed）→ `PreprocessSource` → `MapFS["src/app/<file>"]` → `EvalPath("app")` |
| `-dap <project.zip>` | **DAP 断点调试** | 通过 `debugPipe()`（Android/iOS 独立协议管道）启动 `runDAP(ctx, os.Stdin, out, zipPath)` |

### 1.3 源码预处理器（`PreprocessSource` — 极其精巧的 2 个无行号漂移变换）
为了解决 Yaegi 解释执行与原生 Go 编译器之间的差异，同时保证**断点行号和日志行号 1:1 零漂移**，`eval.go` 实现了两个 AST 级源码预处理：

1. **包级导出变量自动解引用（`getPackageVariables()`）**：
   - Yaegi 中通过 `reflect.Value` 导出的包级变量（指针包装）在解释器语法里需要 `*pkg.Var` 才能读写。
   - `PreprocessSource` 解析 `import` 别名映射，对所有已知的 SDK 及第三方包变量（如 `gin.DefaultWriter`、`paho.mqtt.ErrNotConnected`、`goqr.ErrNoQRCode`、`gjson.DisableEscapeHTML` 等）在同行原位注入 `*`。
2. **`//go:embed` 声明原位改写（`preprocessEmbedDirectives` + `embed_compat.go`）**：
   - Yaegi 原生不支持编译器指令 `//go:embed`。
   - 预处理器扫描所有 `//go:embed` var 声明，按模式从 ZIP 内存文件中收集匹配字节，生成辅助文件并**原位单行替换**变量初始化，用 `embedCompatFS`（注入到符号表 `"embed/embed"`：`FS`、`NewFS`）提供完整 `io/fs.FS`、`ReadFile`、`ReadDir` 语义——**不增删原文件任何一行**！

### 1.4 预置符号表架构（`symbols.go` + `symbols_*.go`）
`mergeAllSymbols()` 合并 8 组符号表：
1. `yaegi/stdlib`（Go 1.21/1.22 标准库 + `unsafe` + `syscall`）
2. `getPlatformSymbols()`（`symbols_platform_android.go` / `symbols_platform_ios.go`）
3. `getSDKSymbols()`（完整 23 个 AutoGo SDK 包导出，由 `sdk-symbols.json` 驱动生成）
4. `getEmbedCompatSymbols()`（`embed.FS` 模拟层）
5. `getGinSymbols()`（`gin v1.11.0`）
6. `getWebsocketSymbols()`（`gorilla/websocket v1.5.3`）
7. `getGjsonSymbols()`（`tidwall/gjson v1.19.0`）
8. `getGoqrSymbols()`（`liyue201/goqr`）
9. `getPahoMQTTSymbols()`（`eclipse/paho.mqtt.golang v1.5.1`）

> **注意**：`archive-02/yaegi/interp/debugger.go` 包含了定制的断点、单步（`step_lines_test.go`）、作用域/变量读取能力（`interp.Debugger`、`DebugEvent`、`DebugFrame`、`DebugFrameScope`），我们引入上游 Yaegi 时必须核对并保留这些断点调试扩展。

---

## 2. DAP 调试适配器协议 (`archive-02/debug_adapter.go`)

AutoGo 的断点调试**不依赖 ARM64 Delve (dlv)**，而是直接在设备端解释器内嵌了标准 **Microsoft Debug Adapter Protocol (DAP)** 服务端：

- **帧格式**：标准 `Content-Length: <N>\r\n\r\n<UTF-8 JSON>`（限制单帧最大 1 MiB，最多 8 个 header）。
- **双向通道隔离**：`stdout` 专用于 DAP 协议帧流（`debugPipe()` 把脚本普通输出重定向到 `outputs` channel，再封装成 DAP `output` event 发回 IDE，防止 `fmt.Println` 冲坏 DAP 协议流！）。
- **生命周期与命令**：
  - `initialize` → `launch`（回复后主动 emit `initialized` 事件）→ `setBreakpoints` → `configurationDone` → 运行并命中 `stopped` 事件 → `threads` / `stackTrace` / `scopes` / `variables` → `continue` / `next` / `stepIn` / `stepOut` → `disconnect` / `terminate`（emit `terminated` 事件）。
- **优势**：秒级启动（无需交叉编译带 DWARF 的大体积 debug ELF）、无 Delve ptrace/SELinux 权限痛点、Android 与 iOS 共用同一套 DAP 引擎！

---

## 3. WebUI 运行时与自动注入机制

### 3.1 两种构建模式下的统一体验

| 运行形态 | WebUI 注入方式 | 展示载体 |
|---|---|---|
| **原生编译模式** | CLI 编译期自动混入 `showui_.go`（`//go:embed webui/ui.html all:webui/static`），`GoMain()` 在调用用户 `main()` 前自动调用 `_showUi()` | • Android APK 壳内（`APPPID != ""`）：`apkctl.ShowUI(url)` / `CloseUI()`<br>• Android 独立二进制：`android_browser.go` 调系统浏览器<br>• iOS：`core.AppLaunch(selfBundleID)` + Darwin Notify `com.autogo.webview.show` / `close` |
| **Yaegi 解释/调试模式** | `eval.go` 检测 ZIP 内存在 `webui/ui.html` 时自动注册 `autogo.local/webuibridge` 符号 | 同上，并通过 `debugWebUI` 把所有回调拉回**解释器主线程**执行 |

### 3.2 前后端同步协议（`archive-02/webui/runtime/webui.go`）
1. 本地启动 `127.0.0.1:<随机端口>` HTTP + WebSocket（`gorilla/websocket`）服务，携带随机 hex Token 鉴权（`subtle.ConstantTimeCompare`）。
2. HTML 页面加载 `static/autogo-ui.js`，通过 `data-ag-id="<id>"` 标识受控组件。
3. **上行事件帧 (`incoming`)**：
   ```json
   {
     "component": "apply",
     "event": "click",
     "seq": 12,
     "partial": false,
     "applied": 5,
     "values": { "name": "hello", "agree": true }
   }
   ```
   - 携带当前表单全部状态快照（出于安全不采集 `password`/`file`/`hidden`），并用 `seq` + `applied` 版本号解决并发竞态（Go 写回不反触发前端用户事件）。
4. **下行更新帧 (`outgoing`)**：
   ```json
   {
     "op": "patch",
     "id": "status",
     "props": { "text": "已收到：hello", "enabled": true, "visible": true },
     "rev": 6
   }
   ```
5. **调试模式线程约束（`webui_bridge.go` L131-140）**：
   - 网络读协程把 `uiEvent` 投入 `b.events` channel 并等待 `handled` 信号才继续读下一帧；
   - 解释器协程在 `Next()` 循环中取出事件执行用户回调——**这样当用户在 WebUI 按钮回调里打断点时，前端状态不会继续乱跳，断点单步调试 100% 稳定！**

### 3.3 项目代码约定（用户侧零感知切换原生/解释）
用户在项目 `webui/webui.go` 中只需实现统一签名：
```go
func Bind(page pageRuntime, on func(id, event string, handler func()))
```
通过统一的 `pageRuntime` 接口操作控件（`Value` / `Checked` / `SetText` / `SetValue` / `SetChecked` / `SetEnabled` / `SetVisible` / `Focus` / `Close`），即可无缝兼容原生编译与 Yaegi 快速调试。
