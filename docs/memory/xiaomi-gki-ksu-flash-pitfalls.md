---
name: xiaomi-gki-ksu-flash-pitfalls
description: 小米刷 ReSukiSU/GKI 内核(KSU+SUSFS+Droidspaces)做多开的踩坑速查:选对代/MIUI黑屏/假锁/fastboot路径
metadata:
  node_type: memory
  type: reference
---

小米上刷 zzh20188/GKI_KernelSU_SUSFS(TuCoke fork)自编内核做多开的踩坑速查(2026-09-18 真机实践):

**① 选 workflow 必须对"代"(否则必黑屏)**:小米12(cupid)= android12-5.10、小米13(fuxi)= android13-5.15。**别在错代 workflow 上编**——5.15 内核刷到 android12 手机 100% 黑屏。区分靠 workflow **标题**(「内核构建 - Android 12 (5.10)」vs「Android 13 (5.15)」),别靠字段(不同 fork 字段名不一样;Fukimes clone 的 a12 用「禁用SUSFS」勾选框,zzh 版可能是「KernelSU/SUSFS 模式」下拉)。选包按机器**安全补丁日期**对子版本:小米12 补丁 2022-09 → 117;小米13 → 78。

**② 真凶=设备是不是"真 GKI"(2026-09-19 彻底查清,推翻早前"Droidspaces 补丁"的误判)**:
- **小米12(cupid/8Gen1/SM8450)= 假 GKI**:出厂是**高通 OSS 内核**,版本串里"gki-"只是 CONFIG_LOCALVERSION 伪装骗 vendor 校验。**刷任何通用 GKI 内核(zzh Action 编的)→ 必黑屏/无限重启**(vermagic + modversions CRC 对不上)。实测:678 + plain/gz/lz4 + 禁AVB **全黑屏** → 排除压缩、排除 AVB、排除 Droidspaces 槽位——**根因就是 cupid 非真 GKI**(不是 Droidspaces 的锅,早前记错了)。cupid 要 KSU+SUSFS 只能用**cupid 源码、为 MIUI 编、对齐 vermagic**的内核(社区有 Lineage/MIUI 两版;ad697-boop 偏 Lineage);**容器/Docker 在 SM8450 无人做过=死路**。→ **cupid 就用 Magisk 当真机,别刷通用 GKI。**
- **小米13(fuxi/8Gen2/SM8550)= 真 GKI**(A13 出厂,谷歌强制):**通用 GKI 内核能起**(djt889/android_gki_kernel_5.15_common 实测跑通 fuxi 最新系统)。→ **13 才是能走"通用 GKI + KSU+SUSFS(+容器)"的设备。**
- **容器/Docker 的内核支持只有 8Gen2 有人做**:tomxi1997/Enable-LXC-Dockers-for-Android-GKI-kernel **专门给小米mi13(fuxi)**;8Gen1/SM8450 没有。→ 手机上做容器,只可能在 fuxi。
- **判据**:root 能用=BL 物理解锁;能不能刷通用 GKI 看是不是真 GKI(A13+出厂=真;A12/8Gen1 小米多为假)。Droidspaces 槽位 123 在 5.15/5.10 都编不过(sysvshm,slots 被占),用 678。

**③ MIUI「设备解锁状态」显示"已锁定"可能是隐藏模块伪造的假象,不是真回锁!** 隐藏 root 的模块会 resetprop 伪造 `ro.boot.flash.locked=1 / verifiedbootstate=green / vbmeta.device_state=locked` 来骗检测。真相只看 **`fastboot getvar unlocked`**(Android 侧 `getprop` 也被伪造、不可信);**root 能用 = BL 物理上就是解锁的**(locked BL 起不了改过的 boot)。关掉那个 Magisk 模块,显示就恢复"已解锁"。

**④ 工具 / 操作要点**:fastboot.exe 在 `C:\Users\hb\.autogov\platform-tools\platform-tools\`(注意 `C:\WINDOWS\system32\FASTBOOT` 是 49 字节假货,PowerShell 调它报"Cannot run a document");tools/adb 里只有 adb.exe 没 fastboot。**刷前必备份 boot**:`su -c 'dd if=/dev/block/by-name/boot_<当前slot> of=/sdcard/boot-backup.img'` 再 pull(cupid 是 A/B、slot=`_a`、boot 分区 192MB;64MB 镜像 fastboot 会补齐到分区大小 = 正常)。**A12/A13 都刷 `boot` 分区(不是 init_boot)**。刷 boot 不回锁。bootloop 时:`fastboot flash boot 备份.img` 还原,进 fastboot 靠长按电源10-15s强关→松开→按住音量下。

相关:[[bl-lock-check-before-flash]] [[cloud-phone-8gen-box]] [[cloud-phone-diy-vs-real-devices]];详见 agentRom/小米12多开方案.md、小米13多开验证方案.md
