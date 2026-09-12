# agentRom —— 定制 ROM 打包(把 agent 焊进系统,开机 root 自启云控)

本文件夹 = **原理文档 + 打包脚本**,一处集齐。目标机:官方 tiffany(小米5X,MIUI V11.0.3.0.ODBCNXM,A8.1)。

## 目录

| 文件 | 说明 |
|---|---|
| `rom-custom-principle.md` | **原理文档**(四支柱、设备层真相、两种 ROM 布局、工具链) |
| `1-inject-system.sh` | 第一步:把 payload + init 服务注入 system.img → `system_agov.img` |
| `2-patch-boot.sh` | 第二步:给 boot.img 注 permissive 域 → `boot_agov.img` |
| `config/agov.rc` | init 服务定义(boot_completed 拉起 agov,seclabel u:r:agov:s0 = 中性 root 域,和 Magisk 无关) |
| `config/agov-boot` | 开机脚本(自愈 cp 到 /data + 常亮 + 看护循环跑 agent) |

> payload 本体(agent.bin + 库 + 模型,约 64MB)和成品 img 放在
> `F:\BaiduNetdiskDownload\MIUI V11.0.3.0.ODBCNXM\_agov_build\`(不进 git)。

## 前置:一次性搭 WSL 手术台

```
wsl --set-default-version 1
wsl --import agov C:\wsl\agov <ubuntu-base-24.04.tar.gz> --version 1
wsl -d agov -u root -- bash -lc "apt-get update && apt-get install -y android-sdk-libsparse-utils e2fsprogs abootimg cpio gzip file curl unzip qemu-user-static"
```
（simg2img/img2simg/debugfs 处理 ext4;abootimg/cpio 拆打 boot.img;qemu-user-static 跑 arm64 的 magiskpolicy）

## 打包两步

**第一步 · 注入 system.img**（产出 `system_agov.img`）
```
wsl -d agov -u root -- bash -lc "cd ~ && bash '/e/Code/autogov1/agentRom/1-inject-system.sh' system.raw '<_agov_build 目录>' '<输出>/system_agov.img'"
```
（脚本内部:simg2img→raw → debugfs 免挂载写入 /etc/server/* 与 /etc/init/agov.rc → img2simg）

**第二步 · 注入 boot.img**（产出 `boot_agov.img`）
把 `2-patch-boot.sh` 存到 `E:\` 或直接引用,PowerShell 跑:
```
wsl -d agov -u root -- bash -lc "sed -i 's/\r$//' /e/Code/autogov1/agentRom/2-patch-boot.sh; bash /e/Code/autogov1/agentRom/2-patch-boot.sh"
```
（脚本内部:取 magiskpolicy **工具**[≠ Magisk 运行时] + 从本 ROM 抽 arm64 运行时喂给它[qemu] → 拆 boot → 手注一个中性 permissive `agov` 域[不用 `--magisk`] → 重打 boot.img）
> 坑备忘:magiskpolicy 是动态链接安卓二进制,WSL 直接/纯 qemu 都缺 `/system/bin/linker64`;解法是 `QEMU_LD_PREFIX` 指向从 system.img 里 `debugfs rdump /lib64` + `dump /bin/linker64` 抽出来的 sysroot。详见原理文档 §7。

## 刷机(两块都刷,需 bootloader 已解锁)

```
$FB="C:\Users\Public\android-sdk\platform-tools\fastboot.exe"
& $FB flash system "<...>\_agov_build\system_agov.img"
& $FB flash boot   "<...>\_agov_build\boot_agov.img"
& $FB reboot
```
开机后 agent 自启,日志在手机 `/data/local/tmp/agent.log`。上线控制台前把 `config`(或 `_agov_build\server\server.txt`)里的服务端地址改成真实 VPS/局域网地址,再重跑第一步。

## 现状

- [x] `system_agov.img` 已产出
- [x] `boot_agov.img` 已产出(旧版注的是 magisk 域;**已改为中性 `agov` 域,需重跑 2-patch-boot.sh 重出 boot_agov.img**)
- [ ] fastboot 刷机真机测试(需 bootloader 已解锁)
