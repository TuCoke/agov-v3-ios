---
name: go-toolchain-patch-and-garble
description: 内置 Go（给 agov.exe/IDE 用）只打一个 Android vDSO 补丁；garble/gopls 用固定 flags 重编，不联网
metadata:
  node_type: memory
  type: project
  originSessionId: go-toolchain-patch-and-garble
  modified: 2026-11-21T17:40:00.000Z
---

2026-11-21 从 AutoGo 的内置工具链（`E:\Program Files\OpenIDEA\go`）反推出的结论，作为我们 agov.exe / IDE 内置 Go 的规范。

## 1. 他们只改了一行（Go 源码层）

`go/openidea-runtime-patches.json` 里只有一个补丁：

```json
{ "id": "android-vdsoFindVersion-guard",
  "file": "src/runtime/vdso_linux.go" }
```

实际改动（对比官方 go1.25.1 同位置）：

```go
// 官方
if !info.valid {
    return 0
}

// 他们
if !info.valid || GOOS == "android" {
    return 0
}
```

**原因**：Go 启动时经 vDSO 找 `clock_gettime` 等符号，先解析 vDSO 版本段
（`LINUX_2.6.39` 等）。部分 Android 厂商内核（魔改 / 32 位兼容层 / 虚拟化）版本段不规范，
版本匹配失败或下标错乱 → 取错符号地址 → **进程启动即崩**。跳过版本匹配后按"无版本"解析，
Android 的 vDSO 符号很少，实际无副作用。

## 2. 其余"改过"其实只是重编

| 文件 | 事实 |
|---|---|
| `garble.exe` | 官方源码重编，后缀 `-openidea.1`；flags `-trimpath -buildvcs=false -ldflags=-s -w`；`linkerStrategy: prebuilt-only`、`requiresGit: false`（离线可用） |
| `gopls.exe` | 官方 v0.24.0 重编，`cgoEnabled: 0` |
| `bin/autogo.cmd` | 只是转发到 `autogo.exe %*` |
| `VERSION` | `go1.27.4`（官方版本号，未改） |

## 3. 我们的落地

- 规范与步骤：`v2/deploy/toolchain/README.md`
- 补丁文件：`v2/deploy/toolchain/go/android-vdso-guard.patch`
- 目录布局：`toolchains/go/{bin,src,pkg,lib,...}` + `patches.json`（记录 id/file/note）
- 升级 Go 时：先看新版本 `vdsoFindVersion` 形态是否一致；一致就重打补丁，不一致先不打、
  用官方版跑真机 smoke（冷启动 20 次 + 连续 10 分钟），崩了再定位。

## 4. 纪律

```
· 改了 runtime 必须完整重编（不能复用旧 pkg）
· 补丁保持"一行 + 一段注释"，别叠加无关改动，升级成本才低
· garble 固定 prebuilt-only / 不依赖 git，保证离线构建
```
