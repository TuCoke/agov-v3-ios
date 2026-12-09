# 09. OpenIDEA (`autoagent-ide-v4`) 架构方案与 SDK ↔ IDE 双端契约规范

本文结合对 `e:\Code\autoagent-ide-v3`（提交 `9222c73`）与 AutoGo 2.0.9 版 `openidea.exe` 的双边审计，给出 **OpenIDEA v4 完整演进方案**以及 **SDK v4 (`autogov1-v3`) ↔ IDE v4 (`autoagent-ide-v3`) 的冻结接口契约**，确保双仓库对齐后再同步开工。

---

## 一、`autoagent-ide-v3` 现状审计与 7 大核心差距

### 1.1 v3 已有可用基础（保留并演进）
- **前端特性**：`agov-run`（运行配置）、`agov-devices`（设备列表 + `MobileStudio` 实时投屏 iframe）、`agov-color`（图色/字库助手 42 KB）、`agov-nodes`（节点树助手 17.5 KB）、`sdk-docs`（右侧文档窗）、`build/IosBuildDialog`（iOS 打包窗）、`agents`（完整 AI Agent 框架）、`debugger`（完整 DAP 调试界面）。
- **Rust 后端**：`src-tauri/src/commands/{mobile,android,agov_fonts}.rs`、`crates/ide-dap`、`crates/ide-android`、`crates/ide-host`、`crates/ide-vfs`、`crates/ide-mcp`。
- **便携打包**：`Build-Mobile-IDE.cmd` + `scripts/agov-portable/`，已验证 Windows 双平台一键打包。

### 1.2 对标 AutoGo 2.0.9 OpenIDEA 暴露出的 7 大差距与契约错位

| 编号 | 领域 | `autoagent-ide-v3` 现状痛点 | AutoGo 2.0.9 OpenIDEA 基准 |
|---|---|---|---|
| **IDE-01** | **项目与构建模型割裂** | `generators/` 拆成 3 个模板（`agov-android`、`agov-ios`、`agov-ios-device`）；`agovProjectActions.ts` 查 `ios.toml`/`android.toml`；仅有 `IosBuildDialog.tsx`，缺 Android/APK 统一构建设置；`agovRun.ts` 仍硬编码 Windows `cmd.exe /c agov build -project . -abi ...` 旧参数 | 单一项目向导（`init` 不分平台），统一 `AutoGo.toml`；单一「构建配置」对话框支持切换 Android（原生 3 ABI / APK / `-only-used-so` / 混淆）与 iOS（原生 / IPA / DEB / 混淆） |
| **IDE-02** | **运行与调试链路错位** | `agov-run` 仅支持 Android 并强绑 `debugAdapter: "delve"`（`AGOV_DEBUG_READY`，仅 ARM64）；无免编译源码快跑（`-d`）入口；iOS 运行走临时 `user:ios-run` 配置 | 三模式一等公民：**原生运行** (`run`)、**源码快跑** (`run -d`)、**统一 DAP 断点调试** (`debug-adapter -s SERIAL`，基于设备端 `libgoeval`，Android + iOS 共用同一套 stdio DAP) |
| **IDE-03** | **资源归档 `.rc` 格式与能力错位** | `agov_fonts.rs` 将 `fonts.txt`/`find-colors.txt`/`compare-colors.txt` 存为 JSON，不支持 `images/*.png\|bmp` 截图裁剪入库、不支持多自定义字库 `.txt`、缺完整资源浏览器 | `crates/ide-vfs/src/autogo_resources/` + `autogo_archive_{read,content,edit,image}` + `autogo_resources_{read,write}`：支持 256 MiB ZIP、4 MB 文本、PNG/BMP 模板图、`名称=参数` 纯文本找色/比色、标准点阵字库文本、多字库、大小写去重与乐观锁 |
| **IDE-04** | **设备检查通道割裂** | `android.rs` 仍走慢速主屏专用 `adb uiautomator dump` 和 `adb exec-out screencap -p`；`mobile.rs` 又要求目标脚本正在运行 `idehost` 才能工作；无独立虚拟屏检查通道 | 统一收敛到 CLI 直连协议：`displays`、`screenshot [-d]`、`inspect [-d]`（Android 自动缓存 SurfaceFlinger ID 并首次自动部署轻量 `Collector` DEX；iOS 连 `:8820`），不依赖脚本启动也能截主屏/虚拟屏与看节点；同时保留设备接收器与实时投屏 |
| **IDE-05** | **WebUI 可视化拖拽设计器缺失** | `autoagent-ide-v3` 目前完全没有 WebUI 设计器 | 内置可视化「UI 设计器」编辑器：读写 `webui/design.json`（基于 Vue + Vant + `@form-create/vant`），配置 `data-ag-id`，双击组件跳 `webui/webui.go` 回调，一键「生成手机页面」产出 `webui/ui.html` + 刷新托管绑定 |
| **IDE-06** | **SDK 文档与 AI Agent 协同割裂** | `sdk-docs/SdkDocsView.tsx` 静态内嵌 2.7 MB 旧版 `data.json`（由已废弃 Python 生成），且 AI Agent 无法直接查文档或用原生工具调用 `agov` | `crates/ide-host/src/mcp/autogo/mod.rs` 原生暴露 3 个 MCP 工具：`autogo`（原生参数运行 CLI 到命名 Run Tab）、`autogo_search_docs`、`autogo_read_doc`；自动注入 `OPENIDEA_AUTOGO_BIN`、`OPENIDEA_AUTOGO_DOCS` 与 `bundled-skills/autogo/`；右侧文档面板与 Agent 读同一套 Markdown |
| **IDE-07** | **OTA 热更新与服务端部署 UI 缺失** | 无热更新发布、存储配置和更新服务端部署界面 | `autogo_storage_{profiles,save,delete}`（系统凭据库安全保存 OSS/COS/123云盘/自建凭据）、`autogo_hot_update` 一键发布、`autogo_server_{deploy,download}` 通过 SSH 一键部署 `update-server.zip`（含 `known-hosts` 校验与 `sha256sum` 校验） |

> 附带代码规范问题（顺手清理）：`AgovNodesView.tsx` 与 `SdkDocsView.tsx` 中存在内联样式与硬编码十六进制色值（`#1e1f22`、`#fff`），不符合 OpenIDEA `AGENTS.md` 的 CSS Modules + `tokens.css` 与 `textCatalog` 双语规范，v4 统一规范化。

---

## 二、SDK v4 ↔ OpenIDEA v4 冻结契约规范（7 大唯一事实来源）

在双仓库正式动工前，以下 **7 条契约作为唯一事实来源（Single Source of Truth）冻结**，SDK/CLI 与 IDE 各自严格按契约实现即可无缝对接：

### 契约 1：环境变量与离线工具链定位
- IDE 启动任何外部子进程、终端与 AI Agent 会话时，统一注入：
  - `OPENIDEA_AGOV_BIN`：内置 `agov` / `agov.exe` 绝对路径；
  - `OPENIDEA_AGOV_DOCS`：内置 `agov-docs/` 根目录绝对路径（含 `CHANGELOG.txt`、`guide.md` 与 `sdk/<pkg>.md`）；
  - `AGOV_RESOURCE_ROOT`：配套离线工具链根目录（含 `toolchains.json`，定位 `go`、`ndk`、`jdk`、`android.jar`、`d8.jar`、`llvm`、`iPhoneOS.sdk`、`garble`、`adb`、`go-ios`）。
- 便携版与安装版统一使用 `toolchains.json` 清单，IDE 启动与构建前可校验完整性。

### 契约 2：统一双平台项目配置（`resources/META-INF/agov.toml`）
废止分离的 `ios.toml` / `android.toml`，统一 Schema：
```toml
appPackage = "com.agov.demo"
appName = "AutoAgent Demo"
autoRun = false

[android]
showFloatingBall = true
recordLog = false
activationWaitingText = "等待激活"

[android.build]
target = "apk" # "apk" | "arm64-v8a" | "x86_64" | "x86"
abis = ["arm64-v8a", "x86", "x86_64"]
onlyUsedSo = true
obfuscate = false
apkShell = ""

[ios.build]
target = "ipa" # "ipa" | "deb" | "ios"
obfuscate = false
```
IDE 通过 `agov configure -t android|ios` 读取 JSON，通过 `agov configure -t android|ios -set '<JSON>'` 原子写回，不在前端/Rust 重复实现 TOML 字段合并逻辑。

### 契约 3：资源归档（`resources/agov.rc` ZIP 规范）
IDE 端（`crates/ide-vfs/src/agov_resources/`）与 SDK 端（`gomaton.dev/sdk/resource`、`images`、`dotocr`）**统一使用同一套纯文本 + 图片 ZIP 规范**（废止 v3 `agov_fonts.rs` 的 JSON 私有格式，但保留导入旧格式的兼容转换）：
- **大小与安全上限**：归档 `<= 256 MiB`，单个文本条目 `<= 4 MB`，条目名大小写不敏感去重，跨进程文件锁 + 基于内容哈希的乐观锁（冲突报错「已变更，请重新加载」）。
- **固定结构**：
  - `images/<name>.png` 或 `images/<name>.bmp`（禁止子目录）—— 供 `images.ReadFromResource` / `FindImageFromResource`；
  - `fonts.txt`（默认点阵字库）及 `<custom>.txt`（自定义字库）—— 兼容 AutoGo 原始点阵字库文本行格式；
  - `find-colors.txt`（UTF-8 每行 `名称=x1,y1,x2,y2,"颜色序列",相似度,方向,屏幕ID`）；
  - `compare-colors.txt`（UTF-8 每行 `名称="颜色序列",相似度,屏幕ID`）。

### 契约 4：CLI 设备、运行与构建契约（全平台无 `cmd.exe` 拼接）
IDE **永远直接 spawn `agov` 原生参数数组**，零 shell 字符串拼接：

| 场景 | 命令与参数 | 输出契约 |
|---|---|---|
| 初始化 | `agov init` | 创建统一双平台项目、`./sdk` 空声明、`agov.toml`、`webui/`、`resources/` |
| 构建 | `agov build -t <target> [-e] [-only-used-so] [-apk-shell <path>] [-g]` | 进度流 + 最终产物绝对路径 |
| 设备列表 | `agov devices` | JSON 数组：`[{serial, platform, state, model}]` |
| 连接网络设备 | `agov connect <ip:port>` | Android `:5555` / iOS `:8820` |
| 逻辑屏幕列表 | `agov displays -s <serial>` | JSON 数组：`[{id, width, height, topPackage}]`（含主屏 0 + 虚拟屏） |
| 截屏 | `agov screenshot -s <serial> [-d <id>]` | **stdout 原始 PNG 字节**（stderr 仅输出诊断；指定虚拟屏失效报错，绝不静默回退主屏） |
| 控件树 | `agov inspect -s <serial> [-d <id>]` | UTF-8 JSON：`{platform, displayId, width, height, rotation, truncated, nodes:[...]}`（像素 bounds） |
| 同步 / 运行 / 停止 | `agov deploy -s <serial>`<br>`agov run [-d] -s <serial>`<br>`agov prepare-run [-d] -s <serial>`<br>`agov start [-d] -s <serial>`<br>`agov stop -s <serial>` | `-d` 表示 Yaegi 源码模式；stdout/stderr 实时输出（含可点击源码行号）；结束自动清理设备端源码 |
| 实时投屏 | `agov mobile <JSON>`（`Action: "studio"`） | 第一行输出 `{"url":"http://127.0.0.1:<port>/..."}`，stdin 关闭后优雅退出 |

### 契约 5：统一 DAP 断点调试契约（替代 Android Delve）
- `crates/ide-dap` 注册内置适配器 **`agov-dap`**（`transport: "stdio"`）：
  - 启动命令：`agov debug-adapter -s <serial>`（`cwd = projectRoot`）；
  - 协议：标准 Microsoft DAP（`Content-Length: N\r\n\r\n{JSON}`），支持断点、条件/单步（stepIn/stepOut/next）、调用栈、作用域变量、`output` 事件流、以及 WebUI 回调内断点；
  - **Android 与 iOS 使用同一套适配器与 UI 交互**（保留原 Delve 仅用于普通桌面 Go 项目，与移动脚本彻底解耦）。

### 契约 6：WebUI 设计器与代码生成契约
- 设计源：`webui/design.json`（组件树、Vant 属性、布局、`data-ag-id`、绑定事件表）；
- 生成物：
  1. `webui/ui.html`（引用本地 `static/agov-vant/*` 与 `static/agov-ui.js`，带 `data-ag-id`）；
  2. `webui/controls.go`、`webui/control_properties.go`、`webui/widget_api.go`（只读托管，每次 `init`/`update-sdk` 刷新）；
  3. `webui/webui.go`（托管区 + 用户业务区分离，遵守 `Bind(page pageRuntime, on func(id, event string, handler func()))`）；
- **手写保护规则**：若项目不存在 `webui/design.json` 但已有手写 `webui/ui.html`，设计器提示不自动覆盖，保护手写页面。

### 契约 7：AI Agent 原生 MCP 工具与内置 Skill 契约
在 `crates/ide-host/src/mcp/agov/mod.rs` 注册 3 个内置 MCP 工具，并在便携包附带 `bundled-skills/agov/`：
1. `agov(command, args?, serial?, tab?, timeout_ms?, until_regex?, max_lines?)`：在命名 Run Tab 中调用 `agov` CLI（禁止把 `-s` 写进 `args`，禁止跑 `debug-adapter`），配合 `wait_for_run` / `read_run_output` / `get_run_status`；
2. `agov_search_docs(query)`：在 `OPENIDEA_AGOV_DOCS` 的 Markdown 中全文检索 API（1..200 字符）；
3. `agov_read_doc(package)`：读取对应包文档（`package="guide"` 返回总开发规则），与右侧「SDK 文档」面板读**同一份文件**。

---

## 三、OpenIDEA v4 具体改造模块清单

严格遵循 `AGENTS.md` 规范（前端 feature 间零互相 import、全用 CSS Modules + `tokens.css`、所有新增文案入 `en.json` + `zh.json`、`crates/ide-*` 放域逻辑、`src-tauri/` 仅留薄胶水、变更 IPC 后运行 `pnpm gen:bindings`）：

### 3.1 Rust 后端（`crates/` + `src-tauri/`）
1. **`crates/ide-vfs/src/agov_resources/`（新增模块）**：
   - 实现 `agov.rc` ZIP 归档读写、256 MiB / 4 MB 校验、大小写不敏感去重、跨进程文件锁 + 乐观锁、PNG/BMP 图片条目读写、`find-colors.txt` / `compare-colors.txt` / `fonts.txt` 解析与写回；
   - 通过 `ide-host::ops` 声明命令：`agov_archive_read`、`agov_archive_content`、`agov_archive_edit`、`agov_archive_image`、`agov_resources_read`、`agov_resources_write`（替代旧 `src-tauri/src/commands/agov_fonts.rs`）。
2. **`crates/ide-dap/src/adapter.rs` & `crates/ide-host/src/ops/debug/`**：
   - 新增内置 `agov-dap` stdio 适配器，接收选定设备 `serial`，拉起 `agov debug-adapter -s <serial>`。
3. **`crates/ide-host/src/mcp/agov/`（新增模块）**：
   - 实现 `agov`、`agov_search_docs`、`agov_read_doc` 三个原生 MCP 工具，并在 Agent 会话启动时注入 `OPENIDEA_AGOV_BIN`、`OPENIDEA_AGOV_DOCS` 与加载 `bundled-skills/agov/`。
4. **`crates/ide-host/src/ops/agov_hotupdate/`（新增模块）**：
   - 存储配置管理（`agov_storage_{profiles,save,delete}`，密钥走系统凭据库）、一键发布（`agov_hot_update`）、SSH 部署自建更新服务端（`agov_server_{deploy,download}`，含 `known-hosts` 校验与 `sha256sum` 校验）。
5. **`src-tauri/src/commands/mobile.rs` & `android.rs` 瘦身**：
   - 统一经 `agov` CLI 提供 `devices` / `displays` / `screenshot` / `inspect` / `connect` / `studio`，淘汰旧的 `android_ui_dump` / `android_screenshot` 重复路径（保留 `android_logcat` 供 Logcat 工具窗）。

### 3.2 前端特性（`src/features/`）
1. **统一项目向导 & 构建打包对话框（`generators/agov.toml` + `src/features/build/AgovBuildDialog.tsx`）**：
   - 合并 `agov-android` / `agov-ios` / `agov-ios-device` 为单一 `generators/agov.toml`；
   - 升级 `IosBuildDialog` 为双平台 `AgovBuildDialog`（Android Tab：原生/APK、多 ABI 勾选、`-only-used-so`、悬浮球/日志/激活文案、自定义壳、混淆；iOS Tab：原生/IPA/DEB、包名/应用名/图标、自动运行、混淆），直接对接 `agov configure` & `agov build`。
2. **运行与调试工具栏（`src/features/agov-run/` & `src/features/run/`）**：
   - 统一设备选择器（Android + iOS 同列表，含网络地址连接）；
   - 提供清晰的 4 个核心动作：**原生运行** (`run`)、**快速运行** (`run -d`)、**断点调试** (`agov-dap`)、**部署资源** (`deploy`) + **停止** (`stop`)；彻底删除 `agovRun.ts` 中 `cmd.exe /c` 遗留拼串。
3. **图色、点阵与资源编辑器（`src/features/agov-color/` + `agov-rc-editor`）**：
   - 对接新的 `agov_archive_*` / `agov_resources_*` 后端；
   - 支持从主屏或任意虚拟屏（`agov screenshot -d <id>`）截屏取色、框选裁剪 PNG/BMP 模板直接存入 `agov.rc/images/`、多字库编辑与自动生成 `images.FindMultiColorsFromResource` / `dotocr.FindStr` 代码；
   - 迁移为纯 CSS Modules + `tokens.css` + 双语 `tx()`。
4. **节点助手（`src/features/agov-nodes/`）**：
   - 改走 `agov displays` + `agov screenshot -d` + `agov inspect -d` 并发拉取（图 + 树同步展示、鼠标悬停高亮控件框、点击生成 `uiacc` 链式代码），不再依赖脚本进程必须先跑起 `idehost`；消除内联十六进制色值。
5. **WebUI 可视化设计器（`src/features/agov-webui-designer/`，新增）**：
   - 注册 `.json`（`webui/design.json`）专属编辑器类型（via `src/workbench/contributions.ts`）；
   - 左侧 Vant 组件库面板、中间手机画布实时预览（Vue + Vant）、右侧属性与事件配置（设置唯一 `data-ag-id`、双击事件自动定位或创建 `webui/webui.go` 回调）、顶部「生成手机页面」按钮产出 `webui/ui.html`；手写 `ui.html` 时弹出防覆盖保护。
6. **SDK 文档面板重构（`src/features/sdk-docs/`）**：
   - 移除 2.7 MB 静态 `data.json`，改为通过后端读取 `OPENIDEA_AGOV_DOCS` 下的 `sdk/*.md` 实时渲染（带包目录、方法检索、平台支持标注、一键复制示例），与 AI Agent 共享唯一文档源。
7. **热更新与服务端部署中心（`src/features/agov-hotupdate/`，新增）**：
   - 管理 OSS / COS / 123云盘 / 自建服务器配置、发布版本记录、以及一键 SSH 部署 `agov-update-server`。

---

## 四、SDK v4 ↔ OpenIDEA v4 双仓库协同实施节奏

两个仓库按 **5 个同步波次（Wave 1 → Wave 5）**推进，每一波结束两边都能**联合联调验收**：

| 波次 | SDK v4 (`autogov1-v3`) | OpenIDEA v4 (`autoagent-ide-v3`) | 双端联合验收点 |
|---|---|---|---|
| **Wave 1<br>(第 1~2 周)** | **M1**：`core` 收口、`businesspause`、Android 11 API & 清理、iOS `BypassJetsam`/`roots.pem`/Entitlements+`Info.plist`、`agov` 包重构 + 统一 `init`/`agov.toml`、`agov.rc` 文本格式 | **I1**：合并单一 `generators/agov.toml`、清理 `agovRun.ts` `cmd.exe` 遗留、重构 `crates/ide-vfs/src/agov_resources/` 对齐 `agov.rc` 规范、改造 `sdk-docs` 改读 Markdown + 清理硬编码样式 | 在 IDE 点「新建项目」生成统一双平台工程；图色/字库/模板图双向读写 `agov.rc` 与 SDK 100% 互通 |
| **Wave 2<br>(第 3~5 周)** | **M2**：Android `scrcpy 3.x` + API 25~37/OEM 补丁、强类型 JNI + 16 桶帧自愈、Root 降权 Binder + `DisplayHandoff` + `DirectAudioMute`、`displays`/`screenshot`/`inspect` CLI 协议 | **I2**：`agov-nodes` 与 `agov-color` 全面切换到 `agov displays`/`screenshot [-d]`/`inspect [-d]` 并发通道；新增 `crates/ide-host/src/mcp/agov/`（3 个原生 MCP 工具 + `bundled-skills/agov/`） | 不启动用户脚本即可在 IDE 截取 Android 主屏/虚拟屏与查看节点；AI Agent 可自动查文档并调 `agov` 构建运行 |
| **Wave 3<br>(第 6~8 周)** | **M3**：iOS 三进程拆分（`AGRunner` + `agoverlayd` + `floatball`）、`/tmp/agov_overlay.sock` 双通道、`CAFilter` 隐藏触摸、`virtualCaptureInto` 直采、防息屏 | **I3**：设备管理器支持 iOS `:8820` 网络/USB 统一连接、虚拟屏实时投屏与选屏调试、完善双平台日志源码行跳转 | iPhone 真机在 IDE 中一键连接、查看多副屏实时画面（含微信/抖音）、截屏与日志精准跳转 Go 源码 |
| **Wave 4<br>(第 9~10 周)** | **M4**：`runtime/android-apk-host/` Gradle 工程、`agov build` 多 ABI + APK 重打包/裁剪/混淆、WebUI Vue+Vant 模板与 `showui_.go` 自动注入、`toolchains.json` 便携包 | **I4**：升级双平台 `AgovBuildDialog`（Android 原生/APK + iOS IPA/DEB 全选项）；新建 `agov-webui-designer` 拖拽设计器（`design.json → ui.html + webui.go`）；升级 `Build-Mobile-IDE.cmd` 产出 `toolchains.json` 便携版 | 在 IDE 拖拽设计 WebUI → 一键打裁剪混淆 APK 与 iOS IPA → 脱机真机弹出 WebUI 与悬浮球运行；零配置便携包在纯净 Windows 机跑通双端构建 |
| **Wave 5<br>(第 11~12 周)** | **M5**：`runtime/goeval/` (Yaegi + DAP + `goevalextract` + `debugWebUI`)、`run -d` / `debug-adapter`、iOS `:8820` 动态补签、`tools/update-server` OTA 闭环 | **I5**：`crates/ide-dap` 接入 `agov-dap`（Android/iOS 统一 stdio DAP）、工具栏加「源码快跑 (`-d`)」与「断点调试」、新建 `agov-hotupdate` 发布与 SSH 一键部署面板 | Android & iOS 双端在 IDE 里 3 秒源码快跑、主代码与 WebUI 回调内断点单步查看变量；一键 SSH 部署更新服务端并完成客户端 `code==123` 热更新 |
