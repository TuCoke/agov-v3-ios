---
name: emulator-autostart-test-plan
description: 用 AOSP 模拟器验 ROM /system 开机自启的进度+重启后步骤(WHPX 待重启生效)
metadata:
  type: project
---

目标:在**能改 /system 的模拟器**上跑通 tiffany ROM 的"焊进 /system + init 开机自启"全程(见 [[rom-inject-tiffany-progress]])。用户 2026-09-07 拍板走这条(选 A),坚持模拟器先成再上真机。

**为什么不是雷电**:LDPlayer9 的 /system 是 mmcblk0p24(锁死/100%满/Enforcing)+ 私有多分区磁盘,运行时改不了、离线改代价过大;而且新版 AOSP 模拟器(37.x)**在 x86 宿主机上砍了 arm64 支持**(`FATAL: QEMU2 does not support arm64`),x86 镜像又必须硬件加速。

**已就绪**:
- Android SDK 在 `C:\Users\Public\android-sdk`;JDK17 在 `C:\Users\Public\jdk17`;sdkmanager v12 可用(有 XML v4 警告但能用)。
- 已装:`emulator`(37.1.11)+ `system-images;android-27;default;x86_64`(A8.1,AOSP 默认镜像,适合 -writable-system)。
- 已建 AVD:**`agov27`**(x86_64 A8.1)。也建了 agovarm(arm64,但模拟器不支持 arm64,弃)。
- **x86 测试 payload 持久化在** `F:\BaiduNetdiskDownload\MIUI V11.0.3.0.ODBCNXM\_agov_build\emu-x86\`:server/(agent-amd64.bin 改名 agent.bin + x86_64 的 4 个 .so + models + agov-boot + server.txt=ws://192.168.1.3:9091/agent + token.txt)+ init/agov.rc(**无 seclabel**,模拟器 permissive 不需要)。
- **WHPX(HypervisorPlatform)已提权 DISM 启用,CBS RebootPending=True → 必须重启一次生效**(和 WSL2 兼容不冲突)。x86 模拟器之前因"无硬件加速/AEHD 未装"起不来(exit 1),WHPX 生效后即可。

**重启后 next steps(我接着做)**:
1. 起模拟器(持久后台):`JAVA_HOME=C:\Users\Public\jdk17 ANDROID_SDK_ROOT=C:\Users\Public\android-sdk emulator -avd agov27 -writable-system -no-snapshot -no-audio -no-boot-anim -no-window -gpu swiftshader_indirect -no-metrics`。用 SDK 自带 adb(`platform-tools/adb.exe`),先 `adb kill-server` 避开雷电 adb 冲突;设备是 emulator-5554。
2. 等 boot_completed(WHPX 加速下 ~1-2min)。
3. 让 /system 可写:`adb root` → `adb remount`(或 `adb disable-verity` 后 reboot 再 remount;-writable-system 已允许)。
4. 注入:`adb push emu-x86/server/* /system/etc/server/`(注意 A8.1 AOSP 模拟器 /system 是否 system-as-root、/etc 是否符号链接——若是则用 /system/etc,像雷电那样);`adb push emu-x86/init/agov.rc /system/etc/init/agov.rc`;chmod。
5. `adb reboot` → 等 boot → 验 **agent 自启**:`adb shell pgrep -f agent.bin`(RUNNING=成)+ `adb shell 'sed -n 1,20p /data/local/tmp/agent.log'`(应见 utils.dex/框架桥/motion 就绪/agent 启动)。
6. 成了就是端到端证明"init 从 /system 拉起 agov-boot → agent 自启"。

**注意**:模拟器 permissive,不验 sepolicy 生效效果;x86 不验 arm64;这两个只能真机。此测验的是**自启管线(与真机同一套 agov.rc/agov-boot 逻辑)**。

## 2026-09-07 结果:✅ 端到端跑通(A8.1 x86 AOSP 模拟器)

**过程**:WHPX 生效(HypervisorPresent=True,需 `bcdedit /set hypervisorlaunchtype auto`+重启,光开 HypervisorPlatform 功能不够——hypervisor 没在开机启动)→ `emulator -avd agov27 -writable-system -selinux permissive` → `adb root && remount`(可写)→ push payload 到 /system/etc/server(注意 /etc 是符号链接→用 /system/etc)+ agov.rc 到 /system/etc/init → reboot → **init 自动拉起 agent**。dmesg 铁证:`init: starting service 'agov'` + `init.svc.agov=stopped`(oneshot完成)+ agent 进程在跑 + agent.log 全绿(utils.dex/框架桥/input注入/keepalive/agent启动 1080x1920)。

## ★关键结论(直接验证真机方案正确且必需)

**init 拒绝启动没有 SELinux 域的服务**——dmesg 原话:`init: service agov does not have a SELinux domain defined`,即使 permissive 也拦(这是 init 自身检查,不是 SELinux enforcement)。第一次用**无 seclabel** 的 agov.rc → init 解析了、命中触发了、但**拒绝启动**;加上 `seclabel u:r:su:s0`(AOSP userdebug 自带 su 域)后立刻成功。

→ **真机 tiffany 的 agov.rc 用 `seclabel u:r:magisk:s0` + 2-patch-boot.sh 注入的 magisk 域是对的、也是必需的**:boot 的 sepolicy 补丁不只是给权限,更是**让 init 能找到域从而肯启动服务**;没有它 init 直接拒启。这坐实了 system_agov.img + boot_agov.img 两块都必须刷。

## 待真机(唯一剩的)
bootloader 解锁确认 + `flash-rom.bat` 刷 system_agov.img+boot_agov.img → 开机看 agent 自启+上线控制台。风险低且可恢复(原厂包回刷)。
