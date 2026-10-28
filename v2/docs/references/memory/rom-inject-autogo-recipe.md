---
name: rom-inject-autogo-recipe
description: AutoGo 群控 ROM 注入实证配方(B方案焊进/system)+ 我们复刻工具链
metadata:
  type: reference
---

拆 F:\BaiduNetdiskDownload\小米6_MIUI11.0.5_Android9_线刷(这是一份**已被灰产改过的群控 ROM**,当参照)得到 AutoGo 把 agent 焊进系统的完整方法。**结论:B 方案=焊进 /system,纯 ROM 不碰 Magisk**。四步逐条有实锤:

1. **payload 焊进 system**:`/system/etc/server/` 6 文件 = go.so(7.7M Go 主体)+ frpc + lrpxy(反代) + shell.dex(com.activator.Main 激活器) + run(内含 classes.dex,com.run.Main 主业务) + myshell(开机脚本)。
2. **init 钩子**:往主 `init.rc` 追加(system-as-root 下在 /system/etc/init/hw/init.rc,紧挨 `on charger`):
   `service mysh /system/bin/sh /system/etc/server/myshell` + `seclabel u:r:su:s0` + `oneshot`;触发 `on property:sys.boot_completed=1` / `start mysh`。**不是**新建 etc/init/*.rc。
3. **SELinux(唯一难点)**:往**编译后的 monolithic `sepolicy` 二进制**注入一个 permissive `su` 域。**实测(2026-09-06 WSL 拆 boot.img):这份 sepolicy 不在 system.img,而在 boot.img 的 ramdisk 里**(Mi6=768831B SE Linux policy v30;tiffany=536697B)。`sesearch -A -s su` 有输出=su 域确实存在。= magiskpolicy / sepolicy-inject 干的事。没这步 seclabel u:r:su:s0 无效、agent 没权限。
4. **boot.img zImage 原厂不动、无 magisk 字样,但 ramdisk 被改**:改的就是里面的 sepolicy(注 su 域)+ init.rc(system-as-root 的主 init.rc 在 boot ramdisk);root 全靠第③步自造 su 域,**完全不用 Magisk**。注意:mysh 的**服务定义**在 system.img(init 导入 /system/etc/init),但 **sepolicy 在 boot.img**——两者分开。
外加 myshell 首开 cp 料到 /data(抗恢复出厂自愈)+ 关adb/跳向导/reboot 隐匿三连(我们 deploy-rom 已故意去掉,见 agov-boot)。

**verity**:Mi6 灰产包与官方 tiffany(小米5X,MIUI V11.0.3.0.ODBCNXM,A8.1)fstab system 挂载行均无 `verify`、无 vbmeta → 改 system 照样开机,verity 关天然平。

**我们目标 = 在干净官方 tiffany 包上照抄这四步(B)**。工具链:simg2img/img2simg(sparse↔raw)+ e2fsprogs debugfs -w(免挂载写 ext4,+可能 resize2fs 扩容)+ magiskpolicy/sepolicy-inject(注 su 域)。Windows 凑不齐(7-Zip 能解 sparse 但 ext4 读器不完整、漏读 sepolicy 与 mysh 的 .rc、且不能写)→ 用 WSL Ubuntu 当手术台。现成料:deploy-rom/(agov.rc+agov-boot 干净版)、magisk-module/(A 方案备选)。见 [[injection-no-root-needed]]。
