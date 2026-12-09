# 03-1. `autogo.exe` CLI 架构、命令全集与设备/OTA 协议

本章基于对 `autogo.exe`（2.0.9，`7254e13f...`）的静态符号提取、`bundled-skills/autogo/references/cli.md` 以及 `autogo/server/` 样本，完整还原 CLI 内部模块划分、命令体系与设备通信协议。

---

## 1. `autogo.exe` 内部源码包架构（完整 50 文件静态映射）

从 `autogo.exe` 提取的全部 `app/.../*.go` 内部模块如下，架构非常清晰，**非常适合我们直接在 `tools/agov` 中按同构包拆分重构**：

```text
app/
├── cmd/autogo/main.go                    # CLI 入口
├── internal/cli/                         # 命令分发层
│   ├── cli.go                            # 子命令注册与 flag 解析
│   ├── build.go                          # build 调度
│   ├── editor_config.go                  # configure (-t android|ios, -set <JSON>)
│   ├── device.go                         # devices / deploy / run / stop / push / prepare-run / start
│   ├── android_device.go                 # Android 设备 ABI/Root/推送/启动/停止
│   ├── android_debug.go                  # Android 解释器 run -d & debug-adapter (DAP)
│   ├── ios_device.go                     # iOS 8820 调试端口连接、部署、运行、停止、DAP
│   ├── inspect.go                        # displays / screenshot / inspect
│   └── hot_update.go                     # 热更新发布与上传命令
├── internal/device/
│   ├── adb/adb.go                        # ADB 封装（Connect / Exec / ExecFiltered / Push / StdioShell）
│   └── inspect/
│       ├── display.go                    # Android SurfaceFlinger ID 解析与跨进程缓存；iOS 逻辑屏查询
│       └── inspect.go                    # screenshot(原始PNG) / inspect(控件树JSON) / 首次自动部署 archive-01 采集器
├── internal/project/                     # 构建与打包引擎核心（26 个文件，见 03-2）
├── internal/hotupdate/                   # 热更新发布后端
│   ├── release.go                        # 发布清单与版本元数据
│   ├── storage.go                        # 阿里云 OSS / 腾讯云 COS 统一存储接口
│   ├── pan123.go                         # 123 云盘后端
│   └── self_hosted.go                    # 自建更新服务端 (autogo-update-server)
├── internal/toolchain/                   # 工具链定位（toolchain.go / ios.go / workspace.go）
└── internal/workdir/                     # 项目根定位与并发文件锁（workdir.go / lock_windows.go）
```

---

## 2. 完整命令体系与标准输出契约

| 分类 | 命令 | 行为与输出契约 |
|---|---|---|
| **环境与配置** | `autogo version`<br>`autogo env [-platform android\|ios]`<br>`autogo init`<br>`autogo configure -t android\|ios [-set '<JSON>']` | `env` 输出内置 `go`/`adb`/`resources`/`workspace` JSON；`init` **不分平台**，生成统一 `resources/META-INF/AutoGo.toml`、无注释空声明 `AutoGo/` 及四平台库（Android arm64/x86/x86_64 + iOS arm64）。 |
| **构建打包** | `autogo build [-t <target>] [-e] [-only-used-so] [-apk-shell <path>] [-g]` | 支持目标：`arm64-v8a`、`x86`、`x86_64`、`apk`、`apk[arm64-v8a,x86,x86_64]`、`ios`、`ipa`、`deb`；`-g` 启用内置 garble 混淆。 |
| **设备连接** | `autogo devices`<br>`autogo connect <ip:port>` | `devices` 输出 JSON 数组（`serial`、`platform`、`state`）；Android 无线调试默认 `:5555`，iOS 宿主调试默认 `:8820`。 |
| **屏幕与控件检查** | `autogo displays -s SERIAL`<br>`autogo screenshot -s SERIAL [-d ID]`<br>`autogo inspect -s SERIAL [-d ID]` | • `displays`：JSON 数组（`id`、`width`、`height`，含主屏 0 及全部虚拟屏）<br>• `screenshot`：**stdout 原始 PNG 字节流**（不可混入 stderr；指定虚拟屏失效时报错，不静默回退主屏）<br>• `inspect`：UTF-8 JSON（`platform`、`displayId`、`width`、`height`、`rotation`、`truncated`、`nodes`，bounds 为像素坐标）。 |
| **部署与运行** | `autogo deploy -s SERIAL`<br>`autogo push -s SERIAL <local> <remote>`<br>`autogo run [-d] -s SERIAL`<br>`autogo prepare-run [-d] -s SERIAL`<br>`autogo start [-d] -s SERIAL`<br>`autogo stop -s SERIAL` | • 无 `-d`：原生编译运行<br>• `-d`：源码 ZIP 推给 `libgoeval.so` / `libgoeval.dylib` 解释执行（调试结束自动清理设备端源码 ZIP）<br>• `prepare-run` + `start` 拆分准备与启动，供 IDE 精细控制状态。 |
| **断点调试** | `autogo debug-adapter -s SERIAL` | 标准 DAP 桥接：将 IDE 的 stdin/stdout DAP 协议流透传至设备端 `libgoeval.so -dap <zip>` 或 iOS 对应调试通道。 |
| **热更新发布** | `autogo hot-update ...`（`app/internal/cli/hot_update.go`） | 将产物上传至阿里云 OSS / 腾讯云 COS / 123 云盘 / 自建 `autogo-update-server`，生成版本清单供客户端启动器 `code==123` + `update` 原地自更新。 |

---

## 3. 设备端 `displays` / `screenshot` / `inspect` 实现要点

1. **Android 虚拟屏截图 (`internal/device/inspect/display.go`)**：
   - Android 逻辑 `displayId` 无法直接传给 `screencap -d`，必须先通过 `dumpsys SurfaceFlinger --display-id` / `DisplayManager` 解析出对应的 **SurfaceFlinger 物理/虚拟 Display ID**；
   - CLI 在本机做了跨进程缓存（`cachePath`），若 `screencap -d <sfId>` 失败则失效重查一次；若虚拟屏已销毁直接报错，**绝不静默回退截主屏**。
2. **Android 节点采集 (`archive-01/classes.dex`)**：
   - 首次调用 `autogo inspect` 时自动把内嵌的 12 KB `archive-01/classes.dex` 部署到设备，通过 `app_process` 临时拉起采集 `UiAutomation` 控件树（支持 Android 11+ 指定虚拟屏窗口树），避免依赖运行中的用户脚本。
3. **iOS 检查链路 (`:8820`)**：
   - 直连设备上 `AutoGoRunner` 内置的调试服务（默认 `8820`，包含 `adbd` 兼容服务 + `agoverlayd` 联动）；
   - 支持列出主屏 + 虚拟屏 ID、截取指定虚拟屏 PNG；当前 AutoGo 2.0.9 的 `inspect` 节点在 iOS 仅支持主屏，虚拟屏仅调用 `screenshot`。

---

## 4. 自建 OTA 热更新服务端 (`autogo/server/`)

`E:\hb\qq\AutoGo_2.0.9_更新包_Windows\files\autogo\server\` 包含：
- `linux-amd64`（6.7 MB 独立 Go 服务端二进制）与 `autogo-update-server.zip`（6.0 MB 部署包）
- `install-linux.sh`：基于 Linux `systemd >= 247` 的一键部署脚本，自动识别并配置 `firewall-cmd` / `ufw` / `nftables` 放行监听端口。
- 配合客户端 Android 启动器（退出码 `123` → 执行 `<自身路径> update` 重新解包覆盖）形成完整脚本热更新闭环。
