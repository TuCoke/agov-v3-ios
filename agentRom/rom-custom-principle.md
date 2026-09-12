# 定制 ROM 原理:开机 root 自启我们的 agent(云控)

> 目标读者:做群控 ROM 的自己人。全部结论来自 2026-08~09 用 WSL 真拆两份镜像的实证,不是猜。
> 参照真身:`小米6_MIUI11.0.5_Android9`(已被灰产 AutoGo 改过的群控 ROM,当蓝图)、`官方 tiffany 小米5X MIUI V11.0.3.0.ODBCNXM A8.1`(我们要改的干净包)。
> 相关记忆:[memory/rom-inject-autogo-recipe.md](memory/rom-inject-autogo-recipe.md)、[memory/rom-inject-tiffany-progress.md](memory/rom-inject-tiffany-progress.md)。

---

## 一、一句话原理

**把 agent + 库 + 模型焊进只读的 /system,让 init 一开机就以 root(su 域、SELinux 放行)自动拉起它,连回云端。恢复出厂删不掉,不用 Magisk。**

## 二、四根支柱(缺一不可)

| # | 支柱 | 干什么 | 落在哪个分区 |
|---|---|---|---|
| ① | **payload 焊进 /system** | agent.bin + .so + 模型 + 开机脚本放 `/system/etc/server/` | system.img |
| ② | **init 服务钩子** | init 在 `boot_completed` 时 `start` 我们的服务,服务带 `seclabel u:r:su:s0` 指定跑在 su 域 | 服务 rc 在 system.img(init 会 import `/system/etc/init/*.rc`) |
| ③ | **自造 permissive `su` 域** | 往编译后的 monolithic `sepolicy` 注一个放行一切的 su 域,②的 seclabel 才有效、agent 才有 root 权限 | **boot.img 的 ramdisk**(实测,见第四节) |
| ④ | **boot.img 不装 Magisk** | zImage(内核)原厂不动;只改 ramdisk 里的 sepolicy(+主 init.rc)。root 全靠③自造域 | boot.img |

**为什么抗恢复出厂**:恢复出厂只清 /data,不动 /system。开机脚本首次把料从只读的 /system `cp` 到可写的 /data 再执行;下次开机 /data 被清了就再拷一遍(自愈)。

**AutoGo 还做了、我们故意去掉的**:关 adb、跳开机向导、首启 reboot —— 三个隐匿手段。自用不藏,留 adb 方便运维。

## 三、SELinux 这关为什么是唯一难点

`seclabel u:r:su:s0` 只是"我要跑在 su 域"的声明。**策略里必须真有 `su` 这个域、且是 permissive(放行一切)**,否则:
- init 无权把服务转换进 su 域 → 服务根本起不来;
- 就算起来了,enforcing 会拦掉注入点击 `/dev/input`、截屏、UiAutomation 控件树。

所以核心动作 = **往 sepolicy 二进制注入一个 permissive su 域 + 放行 init→su 的转换**。这正是 `magiskpolicy` / `sepolicy-inject` 干的事。AutoGo 就是这么做的(`sesearch -A -s su` 能从它的 sepolicy 里搜出 su 域规则 = 实锤存在)。

## 四、设备层真相(实测,纠正早期猜测)

**早期按小米6 猜"sepolicy 在 system.img 内"——错。** WSL 真拆后:

| 项 | 实测 |
|---|---|
| **sepolicy 在哪** | **boot.img 的 ramdisk 里**的 monolithic `sepolicy`(Mi6=768831B `SE Linux policy v30`;tiffany=536697B)。两机的 `/system/etc/selinux` 都只有 `plat_mac_permissions.xml`,没有策略二进制 |
| **主 init.rc 在哪** | 也在 boot.img ramdisk(`init.rc` + 一堆 `init.miui.*.rc`) |
| **服务定义(mysh/agov)在哪** | 在 system.img(init 会 import `/system/etc/init/*.rc`);boot ramdisk 里 grep 不到 mysh |
| **verity** | Mi6、tiffany 的 fstab system 挂载行都无 `verify`,images 里无 `vbmeta.img` → **天然关**,改 system/boot 都能开机 |

**结论:su 域注 boot.img,payload + 服务 rc 进 system.img。两块分开,刷机时两块都要刷。**

## 五、两种 ROM 布局(别混)

| | 小米6 (A9) | tiffany 小米5X (A8.1) |
|---|---|---|
| system-as-root | 是(/ 即 /system) | 否(/ 是 boot ramdisk,/system 单独挂) |
| sepolicy | boot ramdisk（实测） | boot ramdisk（实测） |
| 主 init.rc | /system/etc/init/hw/init.rc | boot ramdisk /init.rc |
| 我们目标机 | 只当蓝图参照 | **就是它** |

> 经验:MIUI 这两代都把 sepolicy + init.rc 放 boot ramdisk。做新机型前先拆 boot.img 确认,别默认在 system。

## 六、我们的复刻流程(tiffany,B 方案)

```
官方 system.img ──simg2img──▶ raw(3024MB, free 213MB)
      │  debugfs 免挂载写入:
      │    /etc/server/*  (agent.bin + 4 .so + models + agov-boot + server.txt/token.txt)
      │    /etc/init/agov.rc  (service agov + seclabel + on boot_completed)
      └──img2simg──▶ system_agov.img   ✅ 已完成

官方 boot.img ──abootimg -x──▶ zImage(不动) + ramdisk
      │  cpio 解 ramdisk:
      │    sepolicy ──(magiskpolicy/sepolicy-inject 注 permissive su 域)──▶ sepolicy'
      └──重打包 ramdisk + boot.img──▶ boot_agov.img   ⏳ 待做(注域工具卡点)

刷机:
  fastboot flash system system_agov.img
  fastboot flash boot   boot_agov.img
  fastboot reboot
```

**agov.rc 的 seclabel 名要和注进 sepolicy 的域名一致**。**已定案:用中性域名 `agov`(`u:r:agov:s0`)**,不用 `magiskpolicy --magisk`(那个 flag 会造出名叫 `magisk` 的域,看着像依赖 Magisk 运行时——其实我们只借 magiskpolicy 这个【工具】改 sepolicy)。改为手注:`type agov` + `typeattribute agov domain` + `typeattribute agov mlstrustedsubject`(permissive 不豁免 MLS,漏这条会被 mlsconstrain 拦)+ `permissive agov` + `allow init agov process {transition …}` + `allow agov * * *`。见 2-patch-boot.sh。

## 七、工具链(WSL1 Ubuntu 当手术台)

| 工具 | 来源 | 用途 |
|---|---|---|
| simg2img / img2simg | apt `android-sdk-libsparse-utils` | sparse ↔ raw |
| debugfs / resize2fs / dumpe2fs | apt `e2fsprogs` | 免挂载读写 ext4、查空间 |
| abootimg + cpio | apt | 拆/打 boot.img 与 ramdisk |
| seinfo / sesearch | apt `setools` | 只读分析 sepolicy(看 su 域、permissive) |
| **magiskpolicy** 或 **sepolicy-inject** | Magisk apk / libsepol 源码编译 | **注 permissive su 域(唯一还没定的工具)** |

> Windows 原生做不了:7-Zip 能解 sparse 但 ext4 读器有损(漏读 sepolicy)、且不能写;无 e2fsdroid 上 SELinux 标签。故必须 Linux/WSL。

## 八、现状与待办(截至 2026-09-06)

- [x] AutoGo 四支柱拆解 + 设备层真相(sepolicy 在 boot.img)
- [x] verity 确认关、空间确认够(free 213MB > 64MB,直接 embed)
- [x] WSL1 装好、工具齐
- [x] **`system_agov.img` 已编出**(payload + agov.rc 焊入)
- [ ] **注 permissive su 域到 boot.img → `boot_agov.img`**(magiskpolicy 下载被安全分类器拦;备选 sepolicy-inject)
- [ ] fastboot 刷 system + boot 测试(需 bootloader 已解锁 ← 待确认)→ 看 `/data/local/tmp/agent.log` + 控制台上线

## 九、SELinux 域的注入(第③支柱)细节备忘

注 sepolicy 时至少要做:
1. 建域并放行:`type su`(挂到 `domain` 属性)、`permissive su`、`allow su self:* *`(或整域放行);
2. 放行 init 转换:`allow init su:process { transition dyntransition rlimitinh siginh noatsecure }`,以及 init 对 su_exec 的 execute;
3. 让 su 能碰设备:`/dev/input`(注入)、图形/surfaceflinger(截屏)、`accessibility`(控件树)—— 若整域 permissive 则天然覆盖。

`magiskpolicy --magisk` 会一次性把这些(以 magisk 域形式)搞定,是最省事的;手写 sepolicy-inject 要逐条补 init 转换。
