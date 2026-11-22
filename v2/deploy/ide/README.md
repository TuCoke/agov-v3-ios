# AutoAgent IDE：目录规范与实施方案

> 目标：**解压即用**的 SDK 开发环境（写 `github.com/TuCoke/agov-sdk` → 补全 → 构建 → 部署）。
> 底座：fork [openidea](https://github.com/l0ng-ai/openidea)（Apache-2.0），只改品牌 + 加模板/构建调用。

## 1. 目录规范（便携布局）

```
AutoAgentIDE/
├─ autoagent-ide.exe            主程序（Tauri）
├─ portable                     标记文件：存在=便携模式（数据写 ./data）
├─ toolchains.json              清单：版本 + 相对路径 + 必需/可选
├─ toolchains/                  ← 比 AutoGo 多一层，根目录干净
│   ├─ go/                      go.exe / gopls.exe / garble.exe + src(打 vDSO 补丁)
│   ├─ android/
│   │   ├─ ndk/                 裁剪：只留 toolchains/llvm（约 500MB）
│   │   ├─ platform-tools/      adb.exe + 2 dll
│   │   ├─ apktool/apktool.jar
│   │   ├─ signing/apksigner.jar（key.jks 不内置）
│   │   └─ bin/                 apktool.cmd / apksigner.cmd（指向内置 JRE）
│   ├─ java/                    Temurin JRE 21
│   ├─ agov/agov.exe            我们的构建器
│   └─ ios/                     （可选）llvm/ld64.lld + sdk/iPhoneOS.sdk
├─ templates/android-app/       新建项目模板
├─ cache/
│   ├─ goproxy/                 离线 go get（file:// 代理，含 agov-sdk）
│   └─ gomod/
└─ data/                        配置/日志/项目缓存（便携模式）
```

`toolchains.json` 里所有路径**相对 exe 目录**，所以整个文件夹可以搬走/U 盘带走。

## 2. 脚本

| 脚本 | 用途 |
|---|---|
| `verify-toolchain.ps1 -Root <安装目录>` | 按清单检查必需/可选组件，缺失即报 |
| `build-portable.ps1 -Root <目录> -Out <zip>` | 校验 → 加 portable 标记 → 压缩 → 展开校验 → 输出 SHA256 |

## 3. 两个硬问题的方案

### 3.1 Windows 构建慢

**慢在哪**（实测先量，别猜）：

```
① 首次冷构建：Go std + cgo 依赖全部要编（60–120s）
② cgo 链接：opencv/ppocr/yolo 静态库大，external link 慢
③ 杀软实时扫描：构建目录被反复扫（可能占一半时间）
④ Rust（IDE 本体）：首次 5–15 分钟
```

**对策**（按收益排序）：

| 措施 | 预期 |
|---|---|
| **固定 GOCACHE 到 `data/gocache`**，不随项目/不清空 | 增量从 60s → 5–15s |
| **原生库预编译成 .a/.so**（我们已有），用户代码不触发 C++ 编译 | 省掉最慢的一段 |
| 首次 init 后跑一次**空构建预热**（std + cgo 依赖进缓存） | 第二次起快 |
| 杀软排除构建目录（`data/`、`cache/`） | 视环境，常省 20–50% |
| `go build -p <核数>`（默认已并行）；**不要加 `-a`** | 避免全量重编 |
| release 才 `-ldflags="-s -w"`，debug 不带 | 调试构建更快 |
| Rust 侧：CI/本地共享 `CARGO_TARGET_DIR`，增量 | 二次 1–2 分钟 |

**验收**：改一个 .go 文件 → 增量构建 ≤ 15s。

### 3.2 Windows 上编 iOS

**已实测可行**（我编出过 `mach-o arm64` 的 dylib）：

```
clang      → 我们 NDK 自带（支持 -target arm64-apple-ios）
链接器     → ld64.lld（LLVM 官方，Apache-2.0）
SDK        → iPhoneOS.sdk（Apple 专有，唯一灰色点）
签名       → ldid（开源，ad-hoc）
```

一条命令：

```powershell
clang -target arm64-apple-ios15.0 -fuse-ld=lld -B <含 ld64.lld 的目录> `
      -dynamiclib -isysroot <iPhoneOS.sdk> -o libagovios.dylib *.o
```

**能做 / 不能做**：

| 产物 | Windows 本地 | 说明 |
|---|---|---|
| dylib（libimgui / libagovios） | ✅ | 已验证 |
| Go+cgo 静态可执行 | ✅ | CGO_ENABLED=1 GOOS=ios |
| 完整 .app / IPA（可安装） | ❌ | 需要 ibtool/actool/codesign → macOS |
| 未签名 IPA（越狱/自签） | 🟡 | ldid 假签名可打 zip，但宿主工程仍需 Xcode 结构 |

**建议**：Windows 出 dylib + 逻辑二进制；宿主 App/IPA 保留 macOS CI（已有 GitHub Actions macos-15）。
iOS 工具链在 IDE 里标为**可选**（`toolchains.json` 的 optional），没有不影响 Android。

## 4. 里程碑

| 阶段 | 内容 | 工期 |
|---|---|---|
| M0 | 骨架 + 清单 + 校验/打包脚本（本次已完成） | ✅ |
| M1 | 填工具链（Go 打补丁 / NDK 裁剪 / JRE / apktool+apksigner / adb） | 2–3 天 |
| M2 | openidea 构建 + branding（productName/identifier/icon） | 3–5 天 |
| M3 | 模板（go.mod + main.go + resources + 本地 goproxy 兜底） | 3–5 天 |
| M4 | agov build 接入（释放真身 → replace → NDK 编译 → 输出） | 1–2 周 |
| M5 | 部署运行 + 日志 + 首启向导 + 便携 zip | 1–2 周 |

## 5. 验收

```
① 拷到另一台机器/U 盘 → 双击启动
② verify-toolchain.ps1 → PASS
③ 新建项目 → motion. 有补全 → go build 通过（壳）
④ 点了运行 → 手机执行 → IDE 看到日志
⑤ 删目录 = 卸载干净
```

## 6. agov 构建器（最小可用版）

源码：`v2/cmd/agov`（纯标准库，~2 MB 单文件）

```bash
agov init  -dir .                  # 从 <exe>/../templates/android-app 生成项目
agov build -project . -abi arm64-v8a
agov run   -serial <设备号> -bin bin/app-arm64-v8a
```

`build` 做的事（不改用户项目文件）：

```
① 真身目录复制到临时目录（默认 <exe>/../toolchains/agov/real）
② 把真身 go.mod 的 module 行改成项目 require 的路径
   （公开壳路径与真身路径不一致，构建期对齐）
③ 生成临时 modfile（agov.build.mod）注入 replace，用 -modfile 编译
④ 环境：GOOS=android、CGO_ENABLED=1、CC=<NDK>/<triple>-clang.cmd
        CGO_LDFLAGS=-L<项目>/resources/libs/<abi> -lagovkit -lopencv_java4 -lyolo -lppocr -llog
⑤ go build -trimpath -ldflags "-s -w -checklinkname=0" -o bin/app-<abi>
```

## 7. 离线模块代理

`make-goproxy.py` 生成符合 Go module proxy 协议的 `file://` 代理，
把 `agov-sdk` 放进去后，便携 IDE 断网也能 `go get`：

```bash
python make-goproxy.py --sdk E:\Code\agov-sdk \
  --out E:\Code\AutoAgentIDE-portable\cache\goproxy \
  --module github.com/TuCoke/agov-sdk --version v0.1.0
```

IDE 注入的环境：

```
GOPROXY=file:///<out>,off
GOSUMDB=off
GOFLAGS=-mod=mod
GOMODCACHE=<ide>/cache/gomod
```

已验证：清空 GOMODCACHE 后，仅靠该代理 `go mod download` + `go build` 通过（产出 1.77 MB exe）。

## 8. 便携启动器（start-autoagent.cmd）

放一份在便携根目录，双击即启动 IDE，并注入：

```
PATH      内置 Go / adb / agov 优先
GOROOT    <root>\toolchains\go
GOPATH    <root>\data\gopath          GOMODCACHE <root>\cache\gomod
GOCACHE   <root>\data\gocache         GOPROXY    file:///<root>/cache/goproxy,off
GOSUMDB=off  GOFLAGS=-mod=mod  GOWORK=off
NDK/JDK   ANDROID_NDK_HOME / ANDROID_HOME / JAVA_HOME
IDE 数据  OPENIDEA_CONFIG_DIR / DATA_DIR / LOCAL_DATA_DIR / LOG_DIR → <root>\data\{config,user,local,logs}
```

**注意**：`.cmd` 文件必须 **ASCII + CRLF**，否则 cmd 会把行拆坏（UTF-8/LF 都会出问题，实测报 '内置' is not recognized）。

## 9. 构建产物位置（openidea 0.1.49 实测）

```
cargo 包名还是 openidea → 产物是 <repo>\target\release\openidea.exe（不是 src-tauri\target）
assemble-portable.ps1 把它复制成 <便携目录>\AutoAgentIDE.exe
exe 的版本资源已经是 AutoAgentIDE / 0.1.0（productName + version 生效）
```

## 10. 当前交付物（2026-11-21）

```
E:\Code\dist\ide\AutoAgentIDE-portable-0.1.0.zip   473.1 MB
SHA256 2443A125E3539CA5E1BCCFBF1123B71AC5D73C3873F6C59D50E28CCBB597A9B2
解压后 1306 MB（不含 iOS 工具链）
```

验收记录：
- 全新目录解压 → start-autoagent.cmd → 标题 "AutoAgent IDE"，数据全在 <目录>\data
- 内置 gopls 离线解析 github.com/TuCoke/agov-sdk@v0.1.0（gopls check 无报错）
- agov init+build → bin/app-arm64-v8a 2.44 MB，ELF aarch64 64-bit
- dlv 1.27.2 已内置（toolchains\bin），Go 语言定义里的 DAP 可用
- 真机部署（agov run）待设备接入后验证

## 11. SDK 文档侧边栏插件（agov-docs）

参考 AutoGo IDE 右侧「AutoGo 文档」面板做的等价物：

```
v2\deploy\ide\plugins\agov-docs\
├─ plugin.toml       数据型插件（无 wasm）：右侧视图 + runDetectors
└─ web\              搜索框 + 包/方法列表 + 详情（HTML/CSS/JS）
    └─ data.json     由 gen-sdk-docs.py 从公开壳生成（14 包 / 173 方法）
```

- 数据生成：`python gen-sdk-docs.py --sdk E:\Code\agov-sdk --out <plugin>\web\data.json`
- 安装：便携启动器每次启动写 `data\user\com.tucoke.autoagentide\plugins\links.json`
  指向 `<根>\plugins-dev\agov-docs`（相对 exe，可在任意目录运行）
- 页面渲染已用 Edge headless 验证：14 个包（app…yolo）、包目录、方法列表都渲染出来
- runDetectors：`go.mod` 项目会多一个「AutoAgent: 构建到设备」运行项，
  执行 `agov build -project . -abi arm64-v8a`（需要 `process:agov` 授权）——
  这解决 "Nothing to run here"

待确认：IDE 里 View → Tool Windows → AutoAgent 文档 是否出现该视图。

## 12. 新建项目与右侧文档面板（0.1.0 起）

**新建项目**（File › New Project…）左侧出现 `AutoAgent` 分组：

```
AutoAgent Android Project   用内置模板初始化（ABI 选择 + agov init + 创建 Git 仓库）
AutoAgent iOS Project       骨架（go.mod/main.go/README；iOS 运行时接入中）
```

生成器定义：`generators/agov-android.toml`、`generators/agov-ios.toml`（IDE 仓库里；
catalog 在 `crates/ide-scaffold/src/catalog.rs` 注册），中文文案在
`src/platform/locales/text/zh.json`。

**右侧文档面板**（原生实现，不依赖插件）：

```
src/features/sdk-docs/{SdkDocsView.tsx,index.ts,data.json}
  registerToolWindow({ id: "agov-docs", title: "AutoAgent 文档", anchor: "right" })
数据：v2/deploy/ide/gen-sdk-docs.py 从公开壳生成（14 包 / 173 方法，含中文说明）
```

验证：`dist/assets/workbenchBoot-*.js` 含「AutoAgent 文档」；`cargo test -p ide-scaffold --lib` 24 项全过；
`scaffold_smoke` 的 `agov_android` / `agov_ios` 用例真跑 agov init + git 均通过。

## 13. 运行配置（修 "Nothing to run here"）

Go 语言定义只带调试器（dlv），没有运行配置，所以直接点 Run 会提示无可运行项。
新增 `src/features/agov-run/index.ts`，注册两个运行配置类型（Run → Edit Configurations → **AutoAgent** 分组）：

```
AutoAgent: 构建并部署到设备
  cmd.exe /c "agov build -project . -abi <abi> && agov run [-serial X] -bin bin/app-<abi>"
AutoAgent: 仅构建
  agov build -project . -abi <abi>
```

字段：目标 ABI（arm64-v8a / x86_64）、设备序列号（可留空 = 唯一在线设备）。
输出进 Run 工具窗口；`agov` 由启动器放进 PATH。

## 14. 项目模板里预置运行配置（Run 按钮开箱可用）

`templates/android-app/.openidea/run.toml` 随 `agov init` 写进新项目，
里面预置两条使用我们运行配置类型的条目：

```toml
[[configurations]]
id = "user:agov-deploy-arm64"
name = "AutoAgent: 构建到设备（arm64）"
kind = "agov-deploy"          # 对应 src/features/agov-run 注册的类型
command = "cmd.exe"
args = ["/c", "agov build -project . -abi arm64-v8a && agov run -bin bin/app-arm64-v8a"]
params = { abi = "arm64-v8a" }
```

于是新建项目后**直接点 ▶** 就能编译并部署，不需要先手动加配置。

模板版本化：`deploy/ide/templates/android-app/`（只放文本；原生库不进 git）。
打包前用 `sync-template-libs.ps1` 从 Android payload 拷 `.so` 进便携模板
（实测 arm64-v8a / x86_64 各 5 个）。

## 15. ADB 设备面板（右侧工具窗口，仿 AutoGo）

`src/features/agov-devices/`（原生实现）：

```
registerToolWindow({ id: "agov-devices", title: "ADB 设备", anchor: "right" })
  网络 ADB：输入 192.168.1.20:5555 → 连接（新命令 android_connect）
  默认操作设备：显示已选 serial（localStorage 记住）
  设备列表：androidDevices() 读取，显示 型号 / serial / 在线，可「使用」/刷新
```

Rust 侧新增 `commands::android::android_connect`（`adb connect <addr>`，走 ide_android 的
adb 发现逻辑；启动器已设 `OPENIDEA_ADB` 指向内置 adb）。

验证：Find Action（Ctrl+Shift+A）里能看到「ADB 设备」条目；dist 里含面板文案。
```

## 16. 真机验收通过（2026-11-22）

设备：小米 14（`6301f9c4`，2211133C，Android 14，arm64-v8a）

```
agov build -project . -abi arm64-v8a   → bin/app-arm64-v8a 2.44 MB（ELF aarch64）
agov run  -serial 6301f9c4 ...        → 推 5 个 .so → 设备执行
  AutoAgent 启动
  屏幕: 1080 x 2400          ← SDK 截屏可用
  结束
RESULT: PASS
```

同一链路此前在 Android 8.1 x86_64 模拟器上也通过（屏幕 1080x1920）。
至此「写 Go 调 SDK → 构建 → 部署到安卓真机」闭环完成。

## 17. 对照 AutoGo IDE 的「节点助手 / 图色助手」

AutoGo IDE（openidea fork）右侧有三个自研工具，我们用原生工具窗口对齐：

| AutoGo | 我们 | 状态 |
|---|---|---|
| ADB 设备（网络 ADB/默认设备/列表） | `agov-devices` | ✅ 已实现 |
| 节点助手（控件树） | `agov-nodes`「节点树」 | ✅ 本轮 |
| 图色助手（截图取色） | `agov-color`「图色助手」 | ✅ 本轮 |
| AutoGo 文档 | `sdk-docs`「AutoAgent 文档」 | ✅ 已实现（14 包/173 方法） |

**节点树** `src/features/agov-nodes/`
```
Rust: android_ui_dump(serial) → adb shell uiautomator dump + cat
前端: 设备下拉 →「抓取节点」→ 扁平树（缩进）→ 搜索 text/id/desc
     点节点 → 生成 uiacc 选择器代码（.Id/.Text/.Desc + Find）→「复制代码」
```

**图色助手** `src/features/agov-color/`
```
Rust: android_screenshot(serial) → adb exec-out screencap -p → base64
前端: 截图 / 旋转 90° / 保存图片；图上点击取色（像素坐标 + RRGGBB）
      单点 / 点阵；偏色（如 101010）；相似度；生成 FindColor / FindMultiColors 代码
```

验证：
- `uiautomator dump` 真机可行（小米14：79 KB XML / 231 个 node）
- `exec-out screencap -p` 可用（模拟器：66 KB，PNG 头 89 50 4E 47）
- vitest：节点解析/选择器 2 项 + 设备面板 4 项全过

**还没对齐的**（AutoGo 图色助手有、我们没有）：
载入图片、保存图片到资源、裁剪选区、字库制作、坐标范围；以及「库源代码（只读）」标记。

## 18. 真身 SDK 内嵌进 agov.exe（安装目录不再放源码）

之前 `toolchains/agov/real/` 是明文 Go 源码（37 个文件 / 145.9 KB），随包发出去等于把 SDK 实现公开了。
现在改成 AutoGo 同款做法——**真身压缩后嵌进 exe**：

```
deploy/ide/build-agov.ps1
  1) 把 apps/sdk/go 压成 cmd/agov/assets/sdk.zip（65.6 KB）
  2) go build -tags embedded → agov.exe（2.28 MB，含 sdk.zip）
  3) 自检：二进制里不得出现 "package motion" 等明文片段
运行时
  agov build → 解到 %TEMP%\agov-sdk-xxxx → 编译 → defer 删除
  日志会打印「使用内嵌 SDK（不落盘到安装目录）」
  优先级：-real 参数 > 内嵌 > toolchains/agov/real
```

验证：
- 全新解压包（`toolchains\agov` 里只有 agov.exe，`real` 不存在）→
  `agov init` + `agov build -abi arm64-v8a` → 2.44 MB，输出「使用内嵌 SDK」✅
- 明文检查：我们的 agov.exe 里 `package motion` / `func Tap` 均不可见（zip 压缩），
  和 AutoGo 的 autogo.exe 表现一致
- 临时目录 `%TEMP%\agov-sdk-*` 编译后无残留

后续可加强：把 sdk.zip 换成 AES 加密（密钥编译期生成），或对整个 exe 跑 garble。

## 19. AutoGo 到底怎么藏的（实测过程）

没有源码也能测出来：`autogo.exe` 编译时会**把真身解到临时构建目录**，编完删掉。

实测步骤：
```
autogo env            → workspace = %LOCALAPPDATA%\ai.l0ng.openidea\autogo\workspace
autogo init -t android → 生成公开壳 AutoGo/（就是 GitHub 上那份，空实现）
清 build-cache 后 autogo build -t arm64-v8a
  同时起一个 40ms 轮询，盯 workspace\projects\build-*
  → 抓到 build-<rand>\ ：.autogo-workdir、go.mod、main.go、AutoGo\（真身）、resources\
    真身对比公开壳：app.go 14.5KB vs 4.6KB；core.go 95.9KB（cgo 桥）vs 0KB
  再查 Go 构建缓存里的源码路径，确认就是 workspace\projects\build-*\
build 结束 → 该目录被删除（只剩 build-cache 产物 + project-backups）
```

结论：**AutoGo 的"藏源码" = 加密内嵌 + 构建期解到临时目录 + 编完删除**，
和我们做的是同一件事；它把临时目录放在持久 workspace 下，所以能抓到一次。
抓到的源码已删除，未复制进我们仓库（避免版权问题）。

## 20. 升级：AES-256-GCM 加密内嵌

之前只是 zip 压缩（`PK` 头可直接抠出来解），现在换成加密：

```
cmd/sdkpack（新）
  apps/sdk/go → zip → AES-256-GCM（每次构建随机 32 字节密钥）
  → cmd/agov/assets/sdk.bin（nonce||ciphertext）+ cmd/agov/sdkkey_gen.go
agov（embed_real.go / embed.go）
  //go:embed assets/sdk.bin → 运行时内存解密 → 解 zip 到 %TEMP% → 编译 → 删除
构建脚本 build-agov.ps1
  1) go run ./cmd/sdkpack …   2) go build -tags embedded
  3) 自检：无 "package motion" 等明文；载荷不是 zip
  4) 删掉 sdk.bin / sdkkey_gen.go（不留密钥在仓库）
```

验证：
```
✅ 全新解压包（只有 agov.exe）→ agov build → 2.44 MB，输出「使用内嵌 SDK」
✅ exe 里 package motion / func Tap / motion/motion.go 全部不可见
✅ 载荷文件开头是随机 nonce（不是 PK），无法当 zip 解开
✅ 2.46 MB（加密后仅比之前 +0.18 MB）
```

## 21. 运行配置改成自动检测（全局生效）

之前靠模板写 `.openidea/run.toml`，每个新项目一份，改起来烦。现在改成 **IDE 自动检测**：

```
crates/ide-run/src/detect.rs → is_agov_project()
  判定：项目有 resources/META-INF/android.toml，或 go.mod 依赖 agov-sdk
  生成（detected=true，每个 AutoAgent 项目都有）：
    AutoAgent: 构建到设备（arm64）   kind=agov-deploy
    AutoAgent: 仅构建（arm64）       kind=agov-build
    AutoAgent: 构建到设备（x86_64）  kind=agov-deploy
    AutoAgent: 仅构建（x86_64）      kind=agov-build
    AutoAgent: 只同步资源（不重启）   kind=shell → agov deploy
```

- 模板里的 `run.toml` 只剩注释（想加自定义配置仍可写，会与检测结果并列）
- 老项目不用改：删掉自己的 `run.toml` 也照样有这几条；留着会多一份同名用户配置
- 测试：`crates/ide-run/tests/agov_detect.rs`
  · AutoAgent 项目（无 run.toml）→ 检测出 deploy/build/sync ✅
  · 普通 Go 项目 → 不出现任何 `agov:` 配置 ✅

## 22. 便携目录里 toolchains 不能是 junction（UNC / 路径报错）

症状（只在 toolchains 是指向 `Program Files` 的 junction 时出现）：

```
# runtime/cgo
\\?\E:\...\toolchains\go\src\runtime\cgo
CMD.EXE was started with the above path as the current directory. UNC paths are not supported.
或
# runtime/cgo
The system cannot find the path specified.
```

原因：
1. `GOROOT` 指向 junction → go 在 GOROOT 内部用 `\\?\` 长路径当工作目录，cmd 不认；
2. 改成 Program Files 真实路径后路径带空格 → cgo 的 `.cmd` 包装器报 "path not found"。

修法：
- `agov build` **不再传 GOROOT**，让 go.exe 自己推断（`cmd.Env` 里过滤掉继承的 `GOROOT=` 和任何含 `\\?\` 的变量）；
- 开发用便携目录把 `toolchains/{go,java,android/ndk,android/platform-tools,android/apktool}`
  从 junction 实体化成真目录（发布 zip 本来就是真目录，`robocopy /E` 会展开 junction）。

验证：
```
GOROOT=…\toolchains\go（junction 场景）→ agov build −abi x86_64 → 2.6 MB ✅
实体化后：agov build、agov run（推 .so + 同步资源 + 启动）全部通过 ✅
```
