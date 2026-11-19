---
name: sdk-debug-openidea
description: SDK(不是服务端)能不能断点调试——Go 段可断、cgo 段要符号、真机要 dlv+root；openidea/GoLand 都走 DAP/Delve
metadata:
  node_type: memory
  type: project
  originSessionId: sdk-debug-openidea
  modified: 2026-11-19T23:33:00.000Z
---

2026-11-19 讨论记录：**"我们 v2 的 SDK 能不能在内置 IDE 里断点调试"**（用户明确纠正：问的是 SDK，不是服务端；JS 只是调 MCP，不在讨论范围）。

## 结论先行

- **SDK 的 Go 段可以断点**（Delve / DAP，GoLand 与 openidea 都行，底层同一套）。
- **cgo 段（images/motion/ppocr/yolo 链的 .so/.a）只有拿到带 `-g` 的库和 native 源码才能断**；发布版 strip 过 → 只能看汇编。
- **能不能断 SDK 内部，取决于分发模型，不取决于 IDE**：空壳模型（[closed-sdk-stub-model](closed-sdk-stub-model.md)）里没有真实现，断点天然落不到真身。

## SDK 构成（实测 `v2/sdk/`，20 个包）

纯 Go：`app device files https imaging layout media shell storages system uiacc capture …`

含 cgo（链 native）：
- `images`（找图/找色）
- `motion`（注入触摸）
- `ppocr`、`yolo`
- `ios` 走 framework（不是 .so）

→ 所以"SDK 调试"必须分两层说：Go 层 / native 层。

## 三种分发形态 × 调试能力

| 分发形态 | 用户断自己代码 | 用户断 SDK 内部 |
|---|---|---|
| A. 给源码（客户本地 AOT 编） | ✅ | ✅ Go 段；cgo 段仍进不去 |
| B. 空壳 + 闭源真身（我们的模型） | ✅ | ❌ 跳到 SDK 调用进空壳，返回零值 |
| C. 云编译（我们服务器编） | ❌ 无本地二进制 | ❌ 只能靠日志/回溯 |

**铁律**：B（空壳）与"能单步进 SDK"在物理上互斥 —— 空壳里根本没有真实现。

## 内部调 SDK：构建参数（关键）

```powershell
# Go 层：关优化、关内联、绝不 strip
go build -gcflags="all=-N -l" -o app.exe ./your/entry
#          -N 关优化   -l 关内联   （缺一个就断点跳行/不命中）
#          不能加 -s -w（会把 DWARF 剥掉）

# native 层：带调试信息编，发布时符号单独留
clang++ -g -O0 -shared ... -o libagovkit.so
objcopy --only-keep-debug libagovkit.so libagovkit.debug
strip libagovkit.so
```

**反例**：发布版 `.so` 已 strip，Delve 只能看到汇编，`images.FindColor(...)` 内部永远断不住。

## 真机调 SDK 的难度（容易被低估）

SDK 跑在手机 agent 进程里，不在桌面：

```
① 编 dlv 的 android/arm64 版本，推到手机
② adb forward tcp:38697 tcp:38697
③ dlv attach 到 agent 进程（要 root / ptrace 权限）
④ 二进制必须是调试构建（-N -l、不 strip）
```

可行，但每次改一行都要走一轮，体验差。

**实际应该"两层调试"**：

| 场景 | 做法 |
|---|---|
| 日常逻辑 | 桌面跑 `sdk/stub`（空壳模式），Delve 随便断，秒级循环 |
| 真机行为 | 只在怀疑 native/系统调用时上真机 dlv，或 gdb 断 `.so` |

`sdk/stub` 本来就是干这个的：保签名、返回零值，专供桌面编译与逻辑调试。

## 对外开发者：可承诺 / 不可承诺

```
✅ 你的 Go 代码可以断点（Delve，任何 IDE）
✅ SDK 调用有完整日志/错误码/事件
❌ 能单步进 SDK 内部（除非发源码，与闭源冲突）
❌ 能断 cgo 的 C 实现（除非发 .so 调试符号）
```

若商业上必须给客户"能断 SDK"，只有两条路：
1. 发"调试版 SDK"：不 strip 的 `.so` + `.debug` 符号 + 可选源码托管（NDA）
2. "我们帮你调"：客户交复现工程，我们内部断点定位

## openidea 相关事实（同次调研）

- 它是 Tauri(Rust)+TS 的完整 IDE，不是可嵌入组件库；仓库 59 个 crate。
- 调试能力：`crates/ide-dap`（DAP 客户端）、`ide-jdwp`、`ide-jvm-attach`、`ide-lsp`、`ide-mcp`。
- 官方语言文档里有 `docs/en/languages/go.mdx`、`javascript.mdx` → Go/JS 调试是官方支持项。
- 项目级配置在 `.openidea/`（类似 `.vscode/`）→ **预置它就能"打开即调"**，这是"内置 IDE"最便宜的落地方式。
- 三种集成方式与成本：随包附带+预置配置（1–2 周）／写 WIT/WASM 插件（2–3 周）／fork 合并（4–8 周+永久维护，不推荐）。

## 待定

用户尚未选方向（A 内部调 SDK / B 给外部开发者调 / C 只确认可行性）。选 B 需先出一页"可调试边界"文档，再决定是否发调试符号。
