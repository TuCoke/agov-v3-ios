# 03-2. 构建、多 ABI、APK 打包、混淆与定制解释器流水线

本章对照 `autogo.exe` 中 `app/internal/project/*`（26 个核心文件）与 `archive-03`/`04`/`05`，还原 AutoGo 2.0.9 的完整编译与打包流水线，指导我们扩展 [tools/agov](file:///e:/Code/autogov1-v3/tools/agov)。

---

## 1. 统一项目结构与单文件配置 (`AutoGo.toml`)

AutoGo 2.0.9 取消了“初始化时二选一平台”的割裂设计，**一套项目目录同时构建 Android 与 iOS**：

```text
<user-project>/
├── go.mod                          # require + replace AutoGo => ./AutoGo
├── main.go                         # 用户入口（跨平台统一 import）
├── AutoGo/                         # IDE 补全空声明桩（构建时被替换为真实 SDK）
├── webui/                          # 可选：ui.html + static/ + controls.go + webui.go
└── resources/
    ├── META-INF/
    │   ├── AutoGo.toml             # 统一配置：包名、应用名、版本、图标、权限、悬浮球、构建选项
    │   ├── appicon.png
    │   └── floaticon.png
    ├── autogo.rc                   # 图色/字库/模板打包 ZIP（images/*.png|bmp, fonts.txt, find-colors.txt, compare-colors.txt）
    ├── assets/                     # 普通随包资产文件（与 autogo.rc 分离）
    └── libs/
        ├── arm64-v8a/*.so
        ├── x86_64/*.so
        ├── x86/*.so
        └── ios-arm64/*.a
```

---

## 2. 四种目标产物的构建流水线（对应 `app/internal/project/`）

### 2.1 Android 原生二进制（`android_native.go` + `android_payload.go`）
- **目标 ABI**：`arm64-v8a`（aarch64）、`x86_64`（amd64）、`x86`（386）全部支持。
- **核心步骤**：
  1. 准备构建缓存目录 + 文件锁（`build_cache.go`、`workdir/lock_*.go`）；
  2. 替换 `AutoGo` 指向真实 SDK（`unified_sdk.go`），按需生成 `showui_.go`（`webui.go`）及 `resource_archive.go`（打包 `resources/autogo.rc`）；
  3. CGo 交叉编译用户脚本 + `platforms/android/export_.go` + `platforms/android/jni_.c` → `libAutoGo.so`（`-buildmode=c-shared`，`-g` 时替换为内置 `garble` 编译器）；
  4. **按需库裁剪（`android_libraries.go`）**：解析 `libAutoGo.so` 的 ELF `DT_NEEDED` 递归闭包；加 `-e` 时把所需 `.so` 一并打进内嵌 ZIP；
  5. 将 `classes.dex` + `libAutoGo.so` (+ `-e` 动态库 + `rhino.dex`) 压成 ZIP 转为 C 数组 `res_.h`，连同 `Release/main.c` + `miniz.h` + `cloud17_policy*` 编译成独立 ELF 启动器。

### 2.2 Android APK 打包（`android_apk.go` + `archive-04/app-release`）
- **目标语法**：`-t apk`（全 ABI）或 `-t 'apk[arm64-v8a]'` / `-t 'apk[arm64-v8a,x86,x86_64]'`，支持 `-only-used-so` 和 `-apk-shell <自定义壳路径>`。
- **核心步骤**：
  1. 对目标列表中的每个 ABI 执行 2.1 得到对应的独立启动器二进制（放进 `lib/<abi>/` 或 `assets/`）以及所需 `.so`（放进 `lib/<abi>/`）；
  2. 以 `archive-04/app-release/` 为基础壳模板（含 `classes.dex`、`classes2.dex`、`classes3.dex`、`assets/shell.dex`、`res/`、`resources.arsc`、`AndroidManifest.xml`）；
  3. **二进制清单与资源修补**：根据 `AutoGo.toml` 修改 `AndroidManifest.xml`（包名 `package`、应用名、`versionCode`/`versionName`、权限）并替换 `appicon.png` / `floaticon.png`；
  4. 将 `resources/assets/` 写入 APK `assets/`，将各 ABI 原生库写入 `lib/<abi>/`（若启用 `-only-used-so`，剔除未被引用的 `libppocr.so`、`libopencv_*.so` 等大库）；
  5. **4 字节对齐 (`zipalign`) + APK v1/v2 签名** → 输出可安装 APK。

### 2.3 iOS 原生二进制 / IPA / DEB（`ios_compile.go` + `ios_bundle.go` + `ios_ipa.go` + `ios_deb.go`）
- **目标**：`-t ios`（仅 ARM64 Mach-O）、`-t ipa`（TrollStore 安装包）、`-t deb`（越狱 `dpkg` 包）。
- **核心步骤**：
  1. CGo 编译 `GOOS=ios GOARCH=arm64 -buildmode=c-archive`（链接 `libSTKit.a` + `libimgui.a` + OpenCV/NCNN/PPOCR/YOLO 静态库，`-g` 时启用 `garble`）→ `libautogo.a`；
  2. 与 `platforms/ios/shell/scriptloader.m`（含 `BypassJetsam`）链接生成可执行脚本二进制；
  3. 组装 `Payload/AutoGoRunner.app/`：
     - 放齐三大组件：`AutoGoRunner`（主壳）+ `agoverlayd`（后台守护）+ `floatball`（悬浮球）+ 脚本二进制 + `roots.pem` + `resources/`；
     - 写入 `Info.plist` 与 `entitlements.plist`（含 FrontBoard / RunningBoard / HID / AX 权限）；
     - 执行 Mach-O 伪签名/权限哈希签名（`ios-sign` / `ldid` 等价流程）；
  4. `-t ipa` 压成 ZIP；`-t deb` 生成标准 `DEBIAN/control` + `/Applications/<App>.app` `ar` 归档（`debian-binary` + `control.tar.gz` + `data.tar.gz`）。

### 2.4 动态定制版解释器构建（`debug_engine.go` + `debug_imports.go` + `debug_symbols.go` + `goevalextract/extract.go`）
这是 AutoGo 2.0.9 非常值得复刻的一个隐藏亮点：
- 默认 `libgoeval.so` 只预置了 Go stdlib + AutoGo SDK + 5 个常用第三方库（`gin`/`websocket`/`gjson`/`goqr`/`paho.mqtt`）。
- 当用户项目在 `go.mod` 中引入了**其他第三方 Go 库**且使用 `-d` 源码运行/DAP 调试时：
  1. `debug_imports.go` 扫描项目 AST，找出所有不在默认符号表内的第三方 `import`；
  2. `goevalextract/extract.go` 自动提取这些包的导出符号，生成 `project_extra_symbols.go`（正是 `archive-02` 中的占位文件！）；
  3. 基于依赖集合哈希命中 `debug_cache.go` 缓存；未命中时自动重编一个带额外符号的定制 `libgoeval.so` / `libgoeval.dylib` 并推送设备！
- 这样既保持了日常秒级源码调试，又不限制用户在项目里使用任意纯 Go 第三方库。
