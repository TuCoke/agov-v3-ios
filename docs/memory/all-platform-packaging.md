---
name: all-platform-packaging
description: 全平台打包定档:手机端四 ABI 表在四处必须同步、armeabi-v7a 卡在缺料、mac/linux 必须在本机打包
metadata: 
  node_type: memory
  type: project
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-18T09:09:27.183Z
---

2026-08-18 定档的"全平台打包"结构。

**手机端 ABI 表在【四处】,加架构要同时改,漏一处全程无报错**
1. `server/webapp/src-tauri/src/flash/payload.rs` 的 `ABI_TABLE`(运行时按 bin 名找文件)
2. `client-portable/build-portable.ps1` 的 `$AbiTable`(交叉编译 + 装进 payload)
3. `AutoAgent/sync-assets.bat` 的 `call :abi` 列表(铺进 APK assets)
4. `aa.bat` 的 `:goagent` / `:pickabi`,以及 `deploy-phone/一键安装.bat` 的 `:pickabi`

对照:arm64-v8a→agent.bin / armeabi-v7a→agent-arm.bin / x86_64→agent-amd64.bin / x86→agent-386.bin

**x86_64 已补齐**(2026-08-18 编出 agent-amd64.bin + libppocr.so);**armeabi-v7a 只有架子**,卡在 OpenCV-android-sdk 和 ncnn 都没有 v7a 预编库(SDK 里只有 arm64-v8a/x86/x86_64)。料一放进 `agent/yolo/native/ncnn/armeabi-v7a/` 和 OpenCV 的 `libs/armeabi-v7a/`,四处脚本自动就出 v7a,不用改代码。

**选架构一律按设备的 `ro.product.cpu.abilist` 挑第一个"我们有完整料"的**,不按主 ABI 精确匹配、更不做子串匹配。设备列表本身已按偏好排序且含所有兼容降级(x86_64 机器列表里有 x86,arm64 有 v7a),所以退路是白送的。「完整」= bin + 四个 so 都在;半套会一路装到推 so 那步才在设备上炸。

**ABI 策略只有一条,同时管 payload 和 APK**。`build-portable.ps1` 把 `-Abis`/`-NoX86` 选出的架构传给 `sync-assets.bat <abi...>`,APK assets 和 payload 里的裸内核必然一致。

我曾经把 APK 单独写死成 arm64-only(x86/x86_64 挪进 debug 源集)来省体积 —— **那是错的,用户当场指出**。因为烧录时 `adb install` 的就是 `payload/app.apk`,而 APK 自己那两条路(`AgentDeployer` 的 root 开机自启、`Assets.prepare` 的免电脑激活)是从 assets 里读内核的。少一个架构的表现极隐蔽:**当次烧录一切正常**(跑的是 adb 推的裸内核),只有"重启后自启"在那台机器上静默失效。

实测体积:arm64 only = 34.4MB APK / 整包 110MB;arm64+x86_64+x86 = 102.9MB APK / 整包 351MB。**别再靠砍架构瘦身** —— 那是拿设备兼容性换体积;正解是 [[apk-size-hotupdate]] 的 assets 外置按需下载。

注:payload 的裸内核和 APK 内嵌的是**两份重复**(约 68MB),但消费者不同(裸内核给 adb 直推直跑、免 root;APK 那份给自启/免电脑激活),现阶段结构性重复,外置下载才是根治。

**桌面端 mac/linux 只能在那台机器上打**,不是"麻烦"而是编不出来:Tauri 的窗口用系统 webview(mac=WKWebView、linux=webkit2gtk),从 Windows 交叉编译在链接阶段就没那些库。所以有两个脚本:`build-portable.ps1`(Windows,含全部手机端料的重编)+ `build-portable.sh`(mac/linux,只编本机控制台 + 装配现成的手机端料)。**.sh 尚未在真机 mac/linux 上跑过。**

payload 里的 adb 按平台分放:win 保持老路径 `tools/adb/adb.exe`,mac/linux 是 `tools/adb/{mac,linux}/adb`。

**安卓版控制台**是 `build-portable.ps1 -Android`(Tauri android target),和被控端 APK 是两个东西:控制端装自己手机、没有装机页(`lib.rs` 里 `#[cfg(desktop)]`)。tauri release 没配签名会出 `*-unsigned.apk`,装不上(INSTALL_PARSE_FAILED_NO_CERTIFICATES),脚本会警告。

**签名在打包脚本里做,不改 `gen/android`**:tauri release 不配 signingConfig → 出 `*-unsigned.apk`,装不上。改 `gen/android/app/build.gradle.kts` 没用(gen 是生成物 + gitignored,换机就没了),所以 `build-portable.ps1` 自己 zipalign + apksigner 签(用 debug key,和 AutoAgent 一个路子;代价是换电脑打的包不能覆盖升级)。两个坑:
- **`apksigner.bat` 失败时也返回 0**(bat 包装器把 java 退出码吃了)。实测报 `Invalid keystore format`、apk 根本没生成,`$LASTEXITCODE` 还是 0。**必须看输出文本 + 文件在不在**,别看退出码。
- **debug.keystore 现在是 PKCS12**(老的是 JKS),而 apksigner 用的是**跑它那个 JDK 的默认类型** —— 这台机器 PATH 里 jdk1.8 在前、JDK8 默认 JKS,于是读不动。修法:按文件头认类型(JKS=`FE ED FE ED`,PKCS12=DER `0x30`)显式传 `--ks-type`,并把 `JAVA_HOME` 钉到 jdk17。

**`tauri android build` 在 Windows 上的三个前置**(都踩过,脚本已逐个识别并给解法):
1. **要能建符号链接** —— tauri 给 `jniLibs` 建 symlink,Windows 默认不允许。开「开发人员模式」(machine-wide,`HKLM\...\AppModelUnlock\AllowDevelopmentWithoutDevLicense=1`)或用管理员终端。
2. **`server/webapp/package.json` 必须有 `"tauri": "tauri"` 脚本** —— gradle 的 rustBuild 任务是**反过来**用 `npm run -- tauri android android-studio-script` 调 tauri CLI 的(见 `gen/android/buildSrc/.../BuildTask.kt`)。少这个脚本报 `npm error Missing script: "tauri"`,然后被 tauri 包进几十行 `Io(Env(...))` 嵌套错误里,真正那行几乎看不见。本仓库原来就缺(`tauri android init` 没补上)。
3. **必须设 `VITE_DEFAULT_SERVER`** —— 它会执行 `beforeBuildCommand`(再跑一次 `npm run build`)重建 `server/web`,不带这个变量安卓版默认服务器变回 127.0.0.1,而且资源名变了会让 exe 的前端守卫误报。

`gen/android/` 是 gitignored 的生成物,别在里面改东西 —— `tauri android init` 会重生成。

相关:[[compat-first-requirement]] [[yolo-ncnn-own-so]] [[tauri-client]] [[bat-must-be-ascii]]
