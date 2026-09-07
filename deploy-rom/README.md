# deploy-rom —— 我们的 ROM 级自启栈(对照灰产群控 ROM 的 /system/etc/server/)

## 布局(烧进 system 分区)
    system/etc/server/
      agov-boot        开机引导脚本(我们写的,干净版)
      agent.bin        我们的 agent(按 ABI:arm64 真机 / x86_64 模拟器)
      libs/            同 ABI 的 .so(libopencv_java4/libppocr/libyolo/libc++_shared)
      frpc + frpc.ini  内网穿透(可选)
      models/          OCR/Yolo 模型(用到才要)
    system/etc/init/
      agov.rc          init 服务:boot_completed → 以 u:r:su:s0(root) 启动 agov-boot

## 和灰产 ROM 的区别
- 去掉 `settings put global adb_enabled 0`(不关 adb)
- 去掉 `user_setup_complete`/`device_provisioned`/`reboot`(不跳向导、不自愈重启)
- 我们一个 agent.bin 全包,不拆 go.so+run+activator 三份

## 部署(模拟器/真机,需 root)
1. mount -o rw,remount /system
2. cp agov-boot/agent.bin/libs → /system/etc/server/;cp agov.rc → /system/etc/init/
3. chmod、chcon 合适标签
4. 重启 → init 自动以 root 起 agent

## 架构
真机只需 arm64;x86_64 仅模拟器(雷电/夜神)测试用。
