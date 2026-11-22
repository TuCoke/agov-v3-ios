# AutoAgent IDE 快速上手

解压即用：不需要安装 Go / NDK / JDK / adb。

## 1. 启动

```
解压 AutoAgentIDE-portable-0.1.0.zip 到任意目录（不要放 C:\Program Files）
双击 start-autoagent.cmd
```

> 直接双击 `AutoAgentIDE.exe` 也能开，但 IDE 终端里不会有内置 Go/NDK 环境；
> 始终用 `start-autoagent.cmd` 启动。

首次打开是**深色中文**界面，右侧竖条上能看到：

```
ADB 设备        —— 设备列表 / 网络 ADB / 一键运行
AutoAgent 文档   —— 14 个包、173 个方法，可搜索（中文说明）
```

## 2. 新建项目

```
File → New Project… → 左侧 AutoAgent 分组：
  AutoAgent Android Project   （推荐：ABI 选择 + 自带 sdk/ + 运行配置）
  AutoAgent iOS Project       （骨架；iOS 运行时接入中）
```

生成的项目结构：

```
my-app/
├─ main.go                 你的自动化脚本
├─ go.mod                  require github.com/TuCoke/agov-sdk + replace => ./sdk
├─ sdk/                    项目自带的 SDK 壳（断网也能补全/编译）
├─ resources/
│   ├─ libs/{arm64-v8a,x86_64}/*.so   原生库（构建时推给设备）
│   ├─ META-INF/android.toml          App 包名/名称等
│   └─ ui/index.html                  App 内界面模板（可选）
├─ .openidea/run.toml      预置运行配置
└─ README.md
```

## 3. 写代码

`main.go` 里 import 需要的能力包：

```go
import (
    "github.com/TuCoke/agov-sdk/motion"
    "github.com/TuCoke/agov-sdk/images"
    "github.com/TuCoke/agov-sdk/ocr"
    "github.com/TuCoke/agov-sdk/utils"
)

func main() {
    motion.Home()
    x, y := images.FindColor(0, 0, 0, 0, "FF0000", 0.9)
    if x >= 0 {
        motion.Tap(x, y)
    }
    utils.Sleep(500)
}
```

补全来自内置 gopls（对着项目里的 `sdk/`），不需要联网。

## 4. 连设备

```
① 手机开 USB 调试，插线，弹窗点「允许」
② 右侧「ADB 设备」→ 刷新 → 设备显示「在线」
③ 也可以填 IP:端口 → 连接（网络 ADB）
```

## 5. 运行

三种方式，任选：

| 方式 | 操作 |
|---|---|
| **设备面板一键运行** | 「ADB 设备」里点设备行右侧「运行」 |
| **Run 按钮** | 右上角运行配置选「AutoAgent: 构建并部署到设备」→ ▶ |
| **终端** | `agov build -project . -abi arm64-v8a && agov run -project . -abi arm64-v8a -bin bin/app-arm64-v8a` |

输出会出现在 Run 窗口 / 设备面板里。

## 6. 常见问题

| 现象 | 处理 |
|---|---|
| `adb devices` 显示 `offline` | 解锁手机点「允许 USB 调试」；MIUI 还要开「USB 调试（安全设置）」；或「撤销 USB 调试授权」后重插 |
| `CANNOT LINK EXECUTABLE ... libc++_shared.so` | 用 `agov run`（会自动推 `.so`），别手推二进制 |
| 构建报找不到编译器 | 用 `start-autoagent.cmd` 启动（内置 NDK 才在 PATH） |
| 补全不生效 | 确认项目里有 `sdk/` 且 `go.mod` 有 `replace`；或用 `go mod tidy` 重新解析 |
| 端口/权限 | 小米需要在「开发者选项」里另开「USB 调试（安全设置）」 |
| motion.Home()/Back()/Tap 没反应 | ① 先开「USB 调试（安全设置）」（小米/红米必须，否则 shell 没有注入按键的权限）；② 屏幕本来就是桌面时 Home 看不出变化，先打开设置再试；③ 看 Run 窗口有没有 motion.Key(...) 失败: ... 一行，它会把 adb 的真实报错打出来 |

## 7. 目录说明

```
toolchains\go            内置 Go（gopls 补全、garble）
toolchains\android\ndk   裁剪版 NDK（clang）
toolchains\android\...   adb / apktool / apksigner
toolchains\java          JRE 21
toolchains\agov          agov.exe 构建器 + real\ 真身 SDK
toolchains\bin           dlv（调试器）
templates\android-app    新建项目模板（含 sdk/ 与原生库）
cache\goproxy            离线 Go 模块代理
data\                    配置/缓存/日志（便携数据，删目录即卸载）
```
