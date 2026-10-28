---
name: rom-flasher-tool
description: 定制ROM批量刷机工具 agentRom/flasher(原生Tauri exe + Go原型,双通道共用界面)
metadata:
  type: project
---

`agentRom/flasher/` —— 独立的 fastboot 批量刷机小工具。只负责**把 agentRom(WSL)预先做好的定制镜像批量刷进多台设备**;注入不在这(两件事拆开,用户拍板)。见 [[rom-inject-tiffany-progress]]。

## 形态(2026-09-08 定 + 落地)
- 用户要求「**真实的 exe**(自带窗口的桌面程序),不是 HTML/浏览器」+「独立小工具,不并进控制台」+「**不许删之前实现的**」。
- 结论:**原生桌面版(主)= Tauri**(WebView2,复用控制台那套壳、原生驱动 fastboot),`src-tauri/` 下;**HTTP 原型版 = 纯 Go 单二进制**(起 localhost + 开浏览器)保留在 flasher 根。
- **两版共用同一份 `web/index.html`**:JS 检测 `window.__TAURI__` → 有走原生 invoke、没有走 HTTP fetch/SSE。改一处两版都生效。
- 这台机器**没有主机 C 编译器**(无 gcc/mingw/clang/cl)→ 「Go+webview(cgo)」走不了,故原生走 Tauri(cargo 可用、已验证能编)。

## 关键实现
- Rust:`src-tauri/src/main.rs`(4 命令 list_devices/load_rom/flash/stop + Flasher 状态 + 分批并发编排线程)、`fastboot.rs`(从 Go 版移植:devices/getvar/run_stream 逐行解析 sparse 分片进度/flash_one 流水线,`app.emit("flash-event")` 发进度)。
- Tauri v2 坑:静态 HTML 要 `withGlobalTauri:true` 才有 `window.__TAURI__`;前端用 event.listen 要 `capabilities/default.json` 授 `core:default`(照抄控制台);window label 要 "main"。
- **安全守卫**(刷机会变砖,最不能省):每台刷前校验 `fastboot getvar product`==rom.json 的 product、`getvar unlocked`==yes;不符/未解锁**自动跳过**。
- 流水线:校验 →(verity 开则 `--disable-verity flash vbmeta`)→ `flash system`(带进度)→ `flash boot` → `reboot`;并发上限默认 3(USB 带宽)。
- 镜像目录约定:`system_agov.img`+`boot_agov.img`(+可选 `vbmeta.img`、`rom.json`{name/product/android/verity})。fastboot 按 `tools\fastboot.exe→同目录→PATH→android-sdk` 找。

## 制作 tab(2026-09-10,把注入也可视化进 exe)
- 用户:「刷入 rom 包还缺一个制作系统包,不好一个一个制作,要可视化」。→ 同一个 exe 加**两个 tab**:`① 制作系统包`(可视化跑注入)+`② 刷入设备`(原有 fastboot)。
- **制作离不开 WSL**(simg2img/debugfs/magiskpolicy),是操作员这端功能;刷入才是分发给谁都能用。UI 检测 `window.__TAURI__`,非原生(HTTP)版制作 tab 禁用。
- 链路:UI → `invoke('make_rom',{romDir,payloadDir,outDir,server,token})` → `src-tauri/src/make.rs` 驱动 `wsl -d agov -u root -- bash <make-rom.sh> <args>` → 解析 `>>>PHASE:`/`>>>OUT:`/`>>>ERROR:` 发 `make-event` → UI 步骤条+日志+产出。另有 `make_env` 自检(wsl -l -q 含 agov?工具齐?脚本在?)。
- `agentRom/make-rom.sh`(新):编排 1-inject + 2-patch,写 server.txt/token.txt、同步 agov.rc/agov-boot、`conv()` 把 Windows 路径 wslpath 转 WSL 路径;`2-patch-boot.sh` 已参数化(BOOT/SYSIMG/OUT/DOM 环境变量可覆盖)。payload 目录 = 含 server/(agent.bin+库+模型)+ init/ 的目录(如 _agov_build)。
- **验证(2026-09-10)**:Tauri 编 exit=0、exe 启动 WebView2 窗口 OK;make-rom.sh 命令行 e2e exit=0(传 WSL 路径,两 img 重出、`>>>PHASE`/`>>>OUT` 标记如实发出=Rust 解析链闭合)。GUI 按钮未点击测(无法自动点),但各环节分别验过。
- **无头 `--make` 模式**(2026-09-10):`gomaton-flasher.exe --make <ROM> <payload> <out> [server] [token]` 复用 make.rs 的 `cli_make`(同 make_rom 一套 WSL 调用,但同步+写 `<out>\make-cli.log`,GUI 子系统 exe 的 stdout 到不了终端)。main() 建窗口前判 `--make`。给脚本化/CI/我方演示用。**已用 exe 真跑通**:出 `_agov_build_exe\{system_agov.img 2.9G, boot_agov.img 31M}`。
- **坑1 wsl.exe 吃反斜杠(关键)**:Windows 路径 `E:\a\b` 当参数传给 `wsl.exe -- cmd arg` 时反斜杠被吞成 `E:ab` → wslpath/路径全废。**修:经 wsl.exe 前一律 `\`→`/`**(`to_fwd`,wslpath 认正斜杠 Windows 路径)。GUI 文件夹选择器返回的也是反斜杠路径,同样中招——靠 CLI 实测才发现。
- **坑2**:PowerShell 双引号里含 bash `$()` 会被 PS 吃掉(多次踩)→ 调 wsl 跑 bash 一律避开 `$()`,或用 PS 变量存 WSL 路径单引号传;Git Bash 传多行单引号脚本给 wsl.exe 会把变量赋值搞没(改用 PS+WSL 路径的成功模式)。

## 现状 / 待办
- ✅ 原生 exe 编出(5.7MB)+ 启动验证(WebView2 窗口起来、界面加载);Go 版设备枚举/校验/守卫也验通(HTTP)。制作 tab e2e 管道验通。
- ⏳ **真实刷入流水线需一台进 fastboot 模式的真机验证**(getvar/flash/进度解析按 fastboot 已知行为写,没真机不打勾;不拿用户生产机 63dfa249 刷、模拟器又不走 fastboot)。
- 待做:原厂 boot 备份(救砖)、super/fastbootd(小米13/14 动态分区)、fastboot 内嵌进 exe。
- git:只跟踪源码,`src-tauri/target`、`gen`、`*.exe`、`_test_rom` 已忽略。
