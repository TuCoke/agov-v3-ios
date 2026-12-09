# 04-5. Android APK 宿主壳 (`archive-04/app-release`) 与 `apkctl` 协议

本章基于对 `archive-04/app-release/`（`assets/shell.dex` + `classes.dex` + `classes2.dex` + `classes3.dex`）的静态类表分析以及 `archive-03/AutoGo/apkctl/apkctl_android.go`，拆解 AutoGo APK 宿主壳的架构与通信协议。

---

## 1. APK 宿主壳核心组成（实测类包与三方库）

从 `classes.dex` / `classes2.dex` / `classes3.dex` 提取出的真实架构非常清晰，宿主 App 本身是一个**多提权引擎 + 原生悬浮球 + WebView + Rhino UI 宿主**：

| 宿主模块 | 实测包/类证据 | 职责 |
|---|---|---|
| **主界面与生命周期** | `com.auto.go.MainActivity` | 权限引导（悬浮窗、无障碍、电池优化白名单）、脚本启停控制台、WebView 容器、日志查看 |
| **多引擎提权执行层** | • `com.topjohnwu.*` (**libsu**)<br>• `rikka.shizuku.*` + `rikka.sui.*` (**Shizuku / Sui**)<br>• `com.activator.IMyShellService` + `com.auto.go.infra.shell.Shell` + `com.song.privshell`<br>• `assets/shell.dex` (11 KB) | 支持 **Root (libsu)**、**Shizuku / Sui**、**无线 ADB 激活 (`IMyShellService` + `shell.dex`)** 三种提权模式拉起脚本 ELF，不再局限于插电脑 USB 运行！ |
| **宿主内置输入法** | `com.auto.go.IME` | 注册为 Android `InputMethodService`，接收广播实现无障碍/免剪贴板中文与 Emoji 文本输入 |
| **原生 UI JS 引擎** | `org.mozilla.*` (Rhino) | 供脚本通过 `apkctl.RunJS(ctxId, js)` 在宿主 App 主进程内动态构建和操控 Android 原生 View / Material 控件，并把点击/输入事件回传给 Go |
| **网络与加密底座** | `io.netty`, `com.hivemq`, `org.bouncycastle`, `org.conscrypt`, `okhttp3`, `lzma.sdk` | 本地控制通信、TLS、热更新下载解压与校验 |
| **内置解释器执行** | `lib/<abi>/libgoeval.so`（随 APK 安装释放到 `nativeLibraryDir`） | 让 APK 宿主不仅能跑原生编译的脚本，也能在免编译/热更模式下直接拉起 `libgoeval.so -run <zip>` |

---

## 2. 宿主 ↔ 脚本启动契约

1. **环境变量注入**：宿主拉起脚本启动器时注入 `APPPID=<宿主PID>`（以及可选的日志开关）；
2. **启动器行为切换（`Release/main.c` L728-755）**：
   - 当检测到 `APPPID` 非空时：
     - 若开启脚本日志，启动器用 `run_with_log_proxy` 把 `app_process` 的 stdout/stderr 实时代理写入日志文件供宿主 UI 展示；
     - 否则重定向 stdout 至 `/dev/null`；
   - `showui_.go` 检测到 `APPPID != ""` 时走 `apkctl.ShowUI(url)` 在宿主内置 WebView 打开，而非跳出到系统浏览器。
3. **热更新闭环**：脚本下载新包替换自身二进制后 `os.Exit(123)` → C 启动器捕获 `code == 123` → 执行 `chmod 755 <CPATH> && <CPATH> update` 重新解压新 DEX/SO → 自动重启下一轮。

---

## 3. `apkctl` 本地二进制控制协议（`127.0.0.1:8989`）

Go 脚本与 APK 宿主通过本机 TCP `127.0.0.1:8989` 建立长连接，使用带消息 ID 的全双工二进制帧协议，支持并发请求匹配和宿主主动推送生命周期事件：

| Command ID | 名称 | 方向 | 语义 |
|---|---|---|---|
| `1` | `commandRunJS` | Go → 宿主 | 在指定 `contextID` 中执行 Rhino JS（操控原生 View / IME） |
| `2` | `commandShowUI` | Go → 宿主 | 打开宿主内置 WebView 加载本机 WebUI URL |
| `3` | `commandCloseUI` | Go → 宿主 | 关闭宿主 WebView |
| `4` | `commandMoveBall` | Go → 宿主 | 移动悬浮球位置 |
| `5` | `commandSetPID` | Go → 宿主 | 上报脚本实际运行 PID（供宿主监控存活与停止） |
| `6` | `commandAlert` | Go → 宿主 | 弹出原生确认框并同步等待按钮结果 |
| `7` | `commandInputAlert` | Go → 宿主 | 弹出原生输入框并等待输入内容 |
| `8` | `commandToast` | Go → 宿主 | 弹出宿主原生 Toast |

### 宿主 → Go 主动事件与生命周期协同
- **`statusEvent (5)` / `statusEventWait (6)`**：
  - 普通 UI 事件：回调用户通过 `apkctl` 注册的 `messageHandler(contextID, message)`；
  - 特殊上下文 **`__autogo_lifecycle__`**：宿主通过悬浮球点击「暂停 / 恢复 / 停止」时下发 `pause` / `resume` / `stop`：
    - `pause` → 调 `businesspause.SetPaused(true)` + 触发用户 `EventPause` 回调（**同步等待确认**，不挂起 OS 线程）；
    - `resume` → 调 `businesspause.SetPaused(false)` + 触发 `EventResume`；
    - `stop` → 触发 `EventStop` 清理，再有序销毁副屏与退出。

---

## 4. 我们复刻 Android APK 宿主壳的工程方案

完全不需要复用 `archive-04` 里的原始二进制 DEX，应新建独立子工程 `android/apk-host/`（标准 Gradle Android 项目，产出 `app-release.apk` 模板供 `agov build -t apk[...]` 重打包）：
1. **提权层**：直接引入开源 `topjohnwu/libsu`（Apache-2.0）+ `RikkaApps/Shizuku-API`（MIT）+ 自研无线 ADB 激活服务；
2. **宿主控制服务端**：监听 `127.0.0.1:8989`，严格实现上述 8 个命令与 `__autogo_lifecycle__` 状态回执，直接兼容我们现有的 `android/sdk/apkctl`；
3. **内置组件**：悬浮球（启停/暂停/日志/设置）、内置 WebView（承载 WebUI）、内置 `InputMethodService`（`ime` 广播输入）、Rhino View 宿主（供 `apkctl.RunJS`）；
4. **打包期裁剪与修补**：`agov` 在 `build -t apk[...]` 时用 Go 原生实现 AXML `AndroidManifest.xml` 包名/应用名/图标修补、按 `DT_NEEDED` 裁剪 `.so`、ZIP 4 字节对齐与 APK v1/v2 签名。
