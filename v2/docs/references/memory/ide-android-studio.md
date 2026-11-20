---
name: ide-android-studio
description: 基于 openidea 做我们自己的安卓 SDK 编辑器（AutoAgent Studio）：stub+gopls 补全、agov-build 一键部署、MCP 设备面板、内置 NDK/Go/adb 工具链
metadata:
  node_type: memory
  type: project
  originSessionId: ide-android-studio
  modified: 2026-11-20T18:45:00.000Z
---

2026-11-20 讨论记录：**基于 [openidea](https://github.com/l0ng-ai/openidea) 做一个"内置我们安卓 SDK"的编辑器**。
用户补充的关键点：**NDK 这些环境要内置**，用户不该自己装工具链。

## 一、为什么这个组合是天然契合的

我们现有的 SDK 分发模型（见 [closed-sdk-stub-model](closed-sdk-stub-model.md)、[user-programmability](user-programmability.md)）：

```
stub（纯 Go 空壳）  → 给 IDE 补全 / 桌面编译
真身 + agent        → agov-build 换身编译，出内核二进制
```

openidea 的能力正好对上：

| openidea 组件 | 用途 |
|---|---|
| `ide-lsp`（gopls） | 对着 stub 就能补全我们的 API、跳定义、hover 看注释 |
| `.openidea/` 项目配置 | 预置工作区、任务（构建/部署）、调试配置 |
| `ide-plugin` + `wit/` + `sdk/` | WASM 插件：设备面板、一键部署、日志 |
| `ide-dap` | 断点调试（桌面 stub / 真机 dlv） |

**结论：stub 本来就是为 IDE 补全设计的，openidea 正好是那个 IDE。**

## 二、"内置安卓" = 五件事

1. **SDK 补全**：工作区放 stub（`gomaton.dev/sdk`），gopls 出补全/跳转/hover 文档
2. **一键构建部署**：插件调 `agov-build`，输出流到 IDE 终端
3. **设备面板**：插件调我们 MCP API（设备列表/在线/截图/当前任务）
4. **日志回显**：部署后 tail 设备日志
5. **断点调试**：桌面 stub + dlv（秒级）；真机 `-gcflags="-N -l"` + dlv android/arm64 + adb forward

## 三、工具链内置（本次新增的重点）

用户电脑上**不需要**装 Go / NDK / adb / OpenCV / ncnn，IDE 自带：

| 组件 | 体积（估） | 说明 |
|---|---|---|
| Go 工具链（含 gopls/dlv） | ~500 MB | 版本锁死，避免用户 Go 版本不一致 |
| Android NDK（r27c） | ~2 GB | **必须锁版本**：我们预编译的 .so 用固定 NDK/API 21 编的，换版本会 ABI 不兼容 |
| native 库（opencv/ncnn/ppocr/utils.dex） | ~100 MB | 与 payload 同源 |
| adb + platform-tools | ~10 MB | 部署与日志 |
| **合计** | **~2.6 GB（压缩后 ~1.2–1.5 GB）** | 安装包会明显变大，要提前和用户预期对齐 |

实现要点：

```
① 环境变量由 IDE 注入，不污染系统 PATH：
   ANDROID_NDK_HOME / CC / CXX / GOFLAGS / CGO_* 只在构建任务进程里设
② 构建任务走我们的 Go CLI（最终形态）而不是 ps1：
   当前过渡：agov-build.ps1；目标：agov build/deploy/run 子命令
③ 首次启动向导：
   检测 adb 设备 → 选 ABI（arm64-v8a / x86_64）→ 生成工作区 → 提示"无需安装任何东西"
④ 版本自检：
   NDK 版本与预编译库不匹配时直接报错，而不是编到一半炸
⑤ 增量/缓存：
   NDK 编译出的 .a/.o 缓存到 IDE 数据目录，二次构建走增量
```

## 四、两种落地方式

| 方式 | 做法 | 工期 | 品牌 |
|---|---|---|---|
| **A. 官方 openidea + 我们的插件** | 首次打开自动装插件 + 打开示例工作区 | 2 周 | 不是我们的 |
| **B. fork openidea 做品牌版** | 改名 + 预置工作区 + 插件 + 打包 + 内置工具链 | 4–6 周 | 我们的 |

建议：**先 A 验证，再决定是否 B**。

## 五、工作区结构（"内置"的核心）

```
AutoAgent-Studio/
├─ go.mod                 module my-automation；require gomaton.dev/sdk v0.x
├─ .openidea/
│   ├─ settings.json      gopls 路径、SDK 路径、Go 环境
│   ├─ launch.json        DAP：本地 stub 调试 / 远程 dlv attach
│   └─ tasks.json         "构建部署到设备"、"生成 stub"、"看设备日志"
├─ sdk/                   ← stub（stubgen 生成，纯 Go，补全用）
├─ main.go                ← 用户写的自动化逻辑
├─ snippets/              ← 截图→找图→点击 这类常用片段
└─ docs/                  ← SDK API 文档（Markdown，IDE 内预览）
```

## 六、调试能力边界（别过度承诺）

| 场景 | 能断点吗 | 说明 |
|---|---|---|
| 桌面 stub（纯 Go 逻辑） | ✅ | dlv 断点，秒级迭代，不需要设备 |
| 真机（Go 段） | 🟡 | dlv android/arm64 + root + adb forward + 调试构建 |
| 真机（cgo/native 段） | ❌ | 只能 gdb 断 .so，且要带 `-g` 的库 |

IDE 默认给"桌面 stub 调试"，真机调试作为高级选项。

## 七、工期（方式 B）

| 阶段 | 内容 | 工期 |
|---|---|---|
| Spike | 克隆构建 openidea + 验证 gopls 对 stub 的补全 | 1–2 天 |
| 工作区 | stub + 示例 + snippets + 文档 + `.openidea/` 预置 | 3–5 天 |
| 插件 | 设备面板 + 一键部署 + 日志（MCP/ADB） | 2–3 周 |
| 工具链内置 | Go/NDK/adb 打包 + 环境注入 + 首启向导 + 版本自检 | 1–2 周 |
| 调试 | 桌面 DAP + 真机 dlv 脚本 | 3–5 天 |
| 打包 | 安装包（含工具链）+ 首次启动引导 | 3–5 天 |
| **合计** | | **6–8 周**（比不含工具链多 1–2 周） |

## 八、第一步 Spike（1 天）

```
1. 克隆 openidea，Windows 构建通过（Rust + pnpm）
2. 把 stub 做成工作区，打开
3. main.go 里敲 motion. → 看能否补全我们的 API
4. 配 dlv，stub 模式打断点跑一次
5. 额外验证：把 NDK 路径指到本地 r27c，agov-build 能否在 IDE 任务里跑通
```

## 九、待定

- 用户还没选：A（插件）还是 B（fork 品牌版）
- 编辑器的目标用户：内部开发 / 卖给客户的开发者轨
- 工具链"全内置（离线 ~2.6GB）" vs "首启下载（联网）"—— 未定
