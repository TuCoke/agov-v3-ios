# AutoGov 控制台(React + Tauri v2)

云控控制台的**前端 + 桌面/手机客户端**。一套 React 代码,既能在浏览器跑,也能用 **Tauri v2** 打成 **Windows 桌面 App** 和 **Android APK**。

- **前端**:Vite + React + TS + Zustand + Mantine(UI 组件)。
- **壳**:Tauri v2(Rust,极薄,基本不写)——把前端装进系统 WebView。
- **后端**:Go `server`(hub/WS/router)**完全不变**;`agent` 也不变。客户端只通过 WS 连 server。
- **为什么 Tauri**:一套前端出 Win+安卓;包小(用系统 WebView);从本地源加载 = 安全上下文,**WebCodecs 视频在桌面和手机都能解**(浏览器开局域网 HTTP 会黑屏)。

## 客户端连哪个 server(serverUrl)

`⚙ 设置 → 服务端地址`:
- **浏览器**(server 直接托管的页面):留空,自动用当前 host。
- **Tauri 桌面**:留空,默认连本机 `127.0.0.1:9091`(配合 server 作 sidecar,或本机单跑 server)。
- **手机 / 远程**:填 `ip:port`(如 `192.168.1.3:9091`)或 `ws://主机:端口`;或用 `adb reverse tcp:9091 tcp:9091` 让默认的 `127.0.0.1:9091` 转到 PC。

## 开发

```bash
npm install
npm run dev            # 浏览器开发(http://localhost:5173),连 server 的 WS
npx tauri dev          # 桌面窗口里开发(带热重载)
```

## 构建:Windows 桌面

```powershell
$env:JAVA_HOME="C:\Users\Public\jdk17"   # 仅安卓需要,桌面可不设
npx tauri build --no-bundle              # 只出 exe(免 WiX/NSIS):src-tauri/target/release/app.exe(~8MB)
# 或 npx tauri build                     # 连安装包一起(需装 WiX/NSIS)
```

## 构建:Android APK

**前置**:Rust 安卓目标 + Android SDK/NDK/JDK(本机已装于 `C:\Users\Public\`):
```powershell
rustup target add aarch64-linux-android armv7-linux-androideabi i686-linux-android x86_64-linux-android
$env:ANDROID_HOME="C:\Users\Public\android-sdk"; $env:NDK_HOME="C:\Users\Public\android-ndk-r27c"; $env:JAVA_HOME="C:\Users\Public\jdk17"
npx tauri android init      # 首次:生成 src-tauri/gen/android(gen/ 不入库,换机重跑此步)
```

构建(arm64 debug):
```powershell
npx tauri android build --debug --apk --target aarch64
# 产物:src-tauri/gen/android/app/build/outputs/apk/arm64/debug/app-arm64-debug.apk
```

### ⚠️ Windows 环境坑

1. **符号链接权限**:`tauri android build` 最后一步要把编好的 `.so` 符号链接进 jniLibs,Windows 未开开发者模式会失败(`Creation symbolic link is not allowed`)。**正解:开 Windows 开发者模式**(设置 → 隐私和安全性 → 开发者选项 → 开发人员模式),或用管理员终端跑。
   **免管理员绕法**(本仓库用过):`.so` 其实已编好在 `src-tauri/target/aarch64-linux-android/debug/libapp_lib.so`,手动拷进 `src-tauri/gen/android/app/src/main/jniLibs/arm64-v8a/`,再 `cd src-tauri/gen/android && ./gradlew assembleArm64Debug -x rustBuildArm64Debug`(跳过会重跑 rust 的任务)。
2. **MIUI/HyperOS 装 APK 被拦**(`INSTALL_FAILED_USER_RESTRICTED`):adb 装不了(那是"USB安装"开关,需小米账号)。**手动装**:`adb push app-arm64-debug.apk /sdcard/Download/` → 手机文件管理点开装(允许未知来源)。

> debug APK ~130MB(.so 未裁);release 会小很多。

## 目录

```
server/webapp/
  src/                前端(React;components/ 里 DeviceDetail/OpsPanel/Settings 等)
  src-tauri/          Tauri 壳(Rust);tauri.conf.json 配窗口/构建;gen/ 与 target/ 不入库
  dist/               前端构建产物(不入库)
```
