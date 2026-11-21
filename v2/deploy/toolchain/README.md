# 内置 Go 工具链（给 agov.exe / IDE 用）

我们的构建器要自带一套 Go，保证用户机器上"零配置、版本一致"。这份目录记录**要改什么、怎么改、怎么验**。

## 1. 只打一个补丁：Android vDSO 版本查找保护

出处：`go/src/runtime/vdso_linux.go` → `vdsoFindVersion`

```go
// 官方
if !info.valid {
    return 0
}

// 我们
if !info.valid || GOOS == "android" {
    return 0
}
```

**原因**：Go 启动时通过 vDSO 找 `clock_gettime` 等符号，会先解析 vDSO 的版本段
（`LINUX_2.6.39` 之类）。部分 Android 厂商内核（魔改 / 32 位兼容层 / 虚拟化）版本段不规范：
- 版本串匹配失败，或版本下标错乱 → 取到错误符号地址；
- 表现是**进程启动即崩**，或时间函数异常。

跳过版本匹配后按"无版本"解析符号，Android 上 vDSO 符号很少，实际无副作用。

补丁文件：[`android-vdso-guard.patch`](android-vdso-guard.patch)

## 2. 应用方式

```powershell
# 1) 取官方 Go 源码（与要内置的版本一致，例如 go1.27.4）
#    解压到 E:\toolchain-src\go

# 2) 打补丁（在 Go 源码树根目录）
cd E:\toolchain-src\go
git apply <repo>\deploy\toolchain\go\android-vdso-guard.patch
#    行号漂移时：
#    patch -p1 --fuzz=3 < android-vdso-guard.patch

# 3) 重编（Windows）
$env:GOROOT_BOOTSTRAP = "C:\Program Files\Go"   # 需要一个可用的旧版 Go 引导
cd src
.\make.bat

# 4) 校验
#    补丁行存在
Select-String .\src\runtime\vdso_linux.go -Pattern 'GOOS == "android"'
#    输出目录里有 bin\go.exe
```

> 注意：改了 `runtime` 必须**完整重编**，不能只 patch 再复用旧 pkg。

## 3. 附带的两个工具（重编，不改源码）

| 工具 | 版本策略 | 编译参数 |
|---|---|---|
| `garble`（混淆） | 官方源码 + 后缀 `-openidea.1` 那种标记 | `-trimpath -buildvcs=false -ldflags=-s -w`；`linkerStrategy: prebuilt-only`、`requiresGit: false`（离线可用） |
| `gopls`（补全） | 官方 v0.24.0 重编 | `CGO_ENABLED=0` |

我们照抄同样的策略，避免构建时联网/调 git。

## 4. 目录布局（与 IDE 计划一致）

```
toolchains/
└─ go/
   ├─ bin/  go.exe  gofmt.exe  gopls.exe  garble.exe
   ├─ src/  （打过补丁的源码，供 go build 用）
   ├─ pkg/  lib/  api/  doc/  misc/
   ├─ VERSION
   └─ patches.json          ← 记录打了哪些补丁（id/file/sha256）
```

`patches.json` 照这个格式写，便于以后升级 Go 时核对：

```json
{
  "schemaVersion": 1,
  "goVersion": "go1.27.4",
  "patches": [
    {
      "id": "android-vdsoFindVersion-guard",
      "file": "src/runtime/vdso_linux.go",
      "note": "Android 跳过 vDSO 版本匹配，避免部分厂商内核启动崩溃"
    }
  ]
}
```

## 5. 升级 Go 时的检查清单

```
① 新版本 vdso_linux.go 里 vdsoFindVersion 是否还是同样的形态
   · 是 → 重新打补丁
   · 否 → 先不打，用官方版跑真机 smoke（启动 + 时间函数），崩了再定位
② 重编 garble / gopls，更新后缀与 sha256
③ 真机回归：冷启动 20 次、连续跑 10 分钟，看有没有 vDSO 相关 fatal
```
