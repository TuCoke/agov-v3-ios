---
name: autogo-cc-docs-and-mcp-npm
description: autogo.cc 官方文档(docsify,直接 curl README.md/_sidebar.md/API/*.md)结构与分发模型实锤 + 第三方 npm 包 autogo-mcp(600行,包 ag.exe CLI+adb 的 dev-loop MCP,非设备能力);2026-08-30 读
metadata:
  type: reference
---

**autogo.cc 文档**:docsify 单页,`#/README` 实际是根下 markdown,**抓法 = `curl https://autogo.cc/README.md|_sidebar.md|changelog.md|API/<模块>.md`**(WebFetch 会被摘要)。
- 安卓 24 模块:app/device/files/uiacc/https/ime/motion/images/opencv/dotocr/media/rhino/storages/plugin/system/utils/ppocr/yolo/apkctl/imgui/console/hud/vdisplay;iOS 20 模块(少 media/rhino/vdisplay)。
- **分发模型 = JetBrains 插件(AutoGo-JetBrains 1.0.9→1.2.0)+ `ag` 二进制(编译/部署/run/stop/deploy)+ SDK 走插件"检查更新"下载 + APK 外壳(apkctl.Eval 走 rhino JS、RegEvent 暂停/停止、imgui/hud/console、plugin.LoadApk 加载外部 APK 走 JNI)**。激活:root/shizuku/网络 adb 自助激活(A13+ 一次后免手动)。有代码混淆(需 go1.26)。
- **changelog 1.9.03/1.17.4 实锤:"快速调试"= 端上 Go 解释器**("项目内的解释器不满足运行条件时自动编译生成新的解释器",支持 cgo/unsafe 三方包 = 把三方包预编进解释器);发布才真编译。→ 纠正 [[user-programmability]] 里"写 Go 必编译"的判断。
- `ime 包适配艾琳云控的云控输入法` → AutoGo(开发者 SDK)与艾琳(终端云控)是同一家的两层产品,见 [[ailin-apk-teardown]]。
- 文档不提收费/授权价格。

**npm `autogo-mcp`(shige152/AutoGo-mcp,MIT,0.1.6 2026-04-25,非官方)**:TS 600 行,8 工具 = `run_project/stop_project/sync_files`(spawn `ag run|stop|deploy -s dev`)+ `read_project_logs`(内存 offset 增量)+ `connect_device/list_devices/adb_command`(`exec` 任意串)+ `get_screen_nodes`(`uiautomator dump` + fast-xml-parser 精确匹配)。**是"编译-部署-看日志"dev loop,不是设备能力面**;无 tap/swipe/截图。可借鉴 sessionId+offset 拉日志模式(对上 [[agent-harness-design]] 的 O 层痛点)。源码解包在 scratchpad/autogo-mcp。

关系:[[closed-sdk-stub-model]]、[[mcp-partner-extension]]、[[autogo-reference]]。

**android-agent/ = 插件"初始化项目"的产物(2026-07 我们在里面写过 WS 骨架,已死代码,runtime 靠 AutoGo 激活器)**,结构可当"开发者项目模板"参照:`main.go…`(module app)+ `go.mod replace AutoGo=>./AutoGo`(24 包**空壳**,只给补全)+ `resources/{META-INF/Android.toml(appPackage/appName)+图标, assets/, libs/{arm64-v8a,x86,x86_64}/10个.so=183MB, ui/index.html(外壳 WebView 页)}` + `build/{abi}-release`(ag 编出的 2.7MB stripped PIE)+ `build/app-release`(解包 APK 173MB:assets/{abi}/app+.so、run.sh→app_process shell.dex(11KB com.activator.Main)激活、lib 只有 conscrypt+spake2=adb 配对、org/mozilla=rhino、bouncycastle)。**libgoeval.so 其实是 14.9MB PIE 可执行(不是库)=端上 Go 解释器,已混淆零符号** → 坐实"快速调试=解释器"。

**三 ABI libs 对比(2026-08-30)**:AutoGo 每 ABI 10 个 .so,arm64 55MB(libppocr 22.7 内嵌模型 / libgoeval 14.2 解释器 / libncnn 4.4 独立共享 / opencv 拆 core+imgproc+imgcodecs 共 8.7 / libimgui 2.9 / libyolo 0.6 / libdotocr 0.2 / c++_shared 0.9),x86 65MB、x86_64 64MB,三 ABI 文件集合一致。**我们** arm64 36MB(libopencv_java4 整包 21.6 / libppocr 6.3 / libyolo 5.6 各自静态带一份 ncnn / c++_shared 1.7)+ 外置模型 17MB;x86 72MB、x86_64 86MB(明显未裁)。可省:OpenCV 只编三模块(-13MB/ABI)、ncnn 共享(-4MB)。运行时两家一样:cgo `-L resources/libs/<abi>` 动态链接 → 推库到二进制同目录 + LD_LIBRARY_PATH。⚠️android-agent/build 里 2.8MB 的 app 只链 libc/libdl,因为是对着空壳 SDK 编的,不代表真 AutoGo 产物。

**ag CLI + 插件实拆(2026-08-30,本机 C:\Users\Public\ag.exe v1.17.5 242MB,三版本并存;插件 zip 在 scratchpad/autogo-plugin)**:
- `ag help` 命令面:`init -t android|ios` / `build -t <abi|ios|ipa|deb|apk[...]> [-e 嵌so] [-g garble]` / `run [-s dev] [-d] [-t ios]` / `stop [-s]` / `deploy [-s]`(推 so+assets)/ `push [-s] 本地 [远程]` / `connect [addr|-s addr]` / `nodeserve`(127.0.0.1:8801 节点助手,设备侧 /data/local/tmp/uidump)/ `version`。**注意 -h/--help 不认,只认 `ag help`**。
- **快速调试(-d)流程**:源码打包 → push `/data/local/tmp/autogo.zip` + 按 ABI 的 `libgoeval.so`(内嵌在 ag.exe 的 resources/libs/<abi>/,iOS 是 .dylib)→ `chmod 755` → `/data/local/tmp/libgoeval.so -run /data/local/tmp/autogo.zip`。**ag.exe 内 yaegi 字符串 2416 处 + go1.25.5 = AutoGo 生产上就是 Go 1.25 + yaegi**,给我们解释器轨背书。
- ag 内嵌/自动下载:go1.25.5 msi、android-ndk-r27c、jdk-17.0.12、ApkTool 模板 APK、apksigner、garble;goproxy 阿里;iOS 走 ag-ios-remote-builder.exe。这就是它 242MB 的来由。
- 插件(com.autogo,20 类):每个 action = `Utils.buildAGCommand(project, "run -d")` → `Utils.execAG`(ProcessBuilder,输出进 "AutoGo Console" toolWindow);per-project ConfigService 存 device / process_pid / project_platform / adbPath / packso / obfuscate / architecture;SDK 从 jgw.52ailin.com:7001/files/AutoGo/sdk/ 下;CheckUpdate 拉 COS changelog.md 正则比版本 → 下 ag_update_*.exe 覆盖。**壳零逻辑,全在 ag** —— 与我们 agov 方案同构。
