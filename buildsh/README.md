# buildsh —— 一键打包

所有打包入口集中在这里。**双击对应的 `.bat` 就行**，不用记命令、不用记路径。

## 目录

```
buildsh/
├── 一键打包.bat              ← 主菜单（不知道点哪个就点这个）
├── 打包-服务端-Windows.bat   ← 出 Windows 版服务端
├── 打包-服务端-Linux.bat     ← 出 Linux 版服务端（发 VPS 用）
├── 打包-安卓Agent.bat        ← 出手机端内核（arm64，真机）
├── 打包-安卓Agent-x86.bat    ← 出手机端内核（x86_64，模拟器）
├── 打包-控制台.bat           ← 出控制台前端（vite）
├── 打包-本地内核.bat         ← 出单机版内核
├── 打包-全部.bat             ← 上面几个全出
├── 打包-Magisk模块.bat       ← 出 KernelSU/Magisk 面具包
├── 打包-便携客户端.bat       ← 出免安装便携客户端（exe + payload）
├── 打包-手机安装器.bat       ← 出给客户的「一键安装器」压缩包
├── 安装Agent到手机.bat       ← 把当前内核推到插着的手机（adb）
├── lib/build.ps1             ← 统一构建脚本（bat 都调它）
└── linux/build-server.sh     ← 在 Linux 机器上直接打包服务端
```

## 用法

### 最常见的三种

| 想干什么 | 双击 |
|---|---|
| 只改服务端，发到 VPS | `打包-服务端-Linux.bat` |
| 改手机端 | `打包-安卓Agent.bat` |
| 不确定 / 全都要 | `打包-全部.bat` |

产物统一在 **`v2/dist/`**（安卓/控制台/本地内核）和 **`dist-server/`**（服务端）下，
脚本结束时会打印具体路径。

### 环境依赖

脚本会自动找，找不到才报错。也可以先设环境变量覆盖：

| 依赖 | 环境变量 | 默认探测位置 |
|---|---|---|
| Go | `GO_HOME` | `C:\Program Files\Go` |
| Android NDK | `ANDROID_NDK_HOME` | `C:\Users\Public\android-ndk-r27c` |
| OpenCV Android | `OPENCV_ANDROID_HOME` | `C:\Users\Public\OpenCV-android-sdk` |
| Android SDK | `ANDROID_SDK_ROOT` | `C:\Users\Public\android-sdk` |
| JDK | `JAVA_HOME` | `C:\Users\Public\jdk17` |

**只打服务端 / 控制台不需要 NDK/OpenCV/SDK**，脚本只在打安卓相关东西时才检查它们。

### 版本号

安卓内核的版本号会写进二进制（设备升级核对要用）。默认取 UTC 时间，
想指定就设：

```powershell
$env:AGOV_VERSION = "20261029203000"
.\buildsh\打包-安卓Agent.bat
```

格式只能是 8/12/14 位纯数字时间（`20261029` / `202610292030` / `20261029203000`）
或语义版本（`1.2.3`）—— 否则设备端核对会失败。

## 说明

- 这些 bat 本身不写构建逻辑，只是调用 `lib/build.ps1`，
  再由它调用各组件原有的构建脚本（`v2/deploy/build/build.ps1` 等）。
  **逻辑只有一份**，改构建规则改原脚本，不要改这里。
- 原来的脚本仍留在各自目录（`deploy-server/`、`client-portable/`、`agentRom/` …），
  它们被这里的入口调用。以后要收拢，再一步步搬，不要一次挪动（会断相对路径）。
