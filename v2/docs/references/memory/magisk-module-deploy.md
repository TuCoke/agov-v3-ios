---
name: magisk-module-deploy
description: Magisk模块方案真机验证通过+半残magiskd坑;adb装模块与开机自启的完整踩坑
metadata:
  type: project
---

Gomaton agent 的 Magisk 模块方案(agentRom/build-magisk.ps1 打 zip + agentRom/magisk/ 骨架)2026-09-14 真机验证通过:小米12(cupid)/A12/HyperOS(MIUI V13.0.41)/Magisk 30.7。开机 late_start 由模块 service.sh 以 root 自启 agent,ID=`mgk-<ro.serialno>`,回落 wss://frpc.api-y.cn/agent 上线、投屏起流。

**正规装法(adb+root)**:`adb push agov-magisk.zip /data/local/tmp/` → `su -c 'magisk --install-module /data/local/tmp/agov-magisk.zip'` → reboot。模块先落 /data/adb/modules_update/,reboot 时 magiskd 移正到 /data/adb/modules/ 并挂载+跑 service.sh。

**坑1(最坑)半残 magiskd**:若 `/data/adb/magisk`(MAGISKBIN)空,`--install-module` 报 "Incomplete Magisk install",且模块 service.sh / service.d / post-fs-data.d 开机脚本**全不跑**(埋 marker 实测两通道 reboot 都不 fire)。root(su/magiskpolicy)仍可用但模块系统整个瘫。修法=在 Magisk App 里"直接安装/重装"补全 MAGISKBIN,之后 --install-module 正常、开机自启恢复。

**坑2 手动放模块 magiskd 不认**:直接把文件丢进 /data/adb/modules/<id>/ 不够——magiskd 靠内部 modules 表登记,没登记开机不跑 service.sh。必须走 --install-module。

**坑3 手动兜底时**(magiskd 坏、被迫走 service.d):①su 可能不在 PATH,用 /debug_ramdisk/su;②service.d 脚本起常驻必须 `setsid sh service.sh >/dev/null 2>&1 &`——不加 setsid 会被 magiskd 回收进程组连 agent 一起 SIGKILL(注册完无声消失、看护都来不及写日志);不加 >/dev/null 则后台进程继承 stdout 致 adb shell 会话不 EOF 一直 hang。

**其它**:token/server 由 build-magisk.ps1 的 -Token/-Server 写进 payload/{token,server}.txt(覆盖式,不读源);验 token 用 `cat /proc/$(pidof agent.bin)/cmdline`。⚠️ build-magisk.ps1 默认参数硬编码了明文 token,别提交进 git。adb 一律 PowerShell 跑(见 [[msys-adb-path-trap]]);PowerShell 里给 adb shell 传含 `|`/`*` 的命令会被本地解析或被设备 shell 通配展开,复杂命令写成 .sh push 上去跑。相关:[[apk-shell-plan]] [[apkless-mode]] [[injection-no-root-needed]]
