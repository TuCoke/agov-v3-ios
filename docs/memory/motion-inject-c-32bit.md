---
name: motion-inject-c-32bit
description: 触控注入改用C实现(inject.c);根因=struct input_event在32位是16字节、Go硬编码24字节致x86模拟器写失败
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-20T02:55:14.973Z
---

触控注入(/dev/input 多点协议B)**从 Go 挪到 C**(`agent/motion/inject.c`,Go 经 cgo 调,仿 AutoGo「真执行在C、Go只调」)。

**根因(雷电点击失败)**:`struct input_event` 大小随架构——**64位(arm64真机)=24字节,32位(x86模拟器)=16字节**。原 Go 版 `emit` 硬编码写 24 字节,arm64 能写、**32位雷电写报 `invalid argument`**。C 里 `sizeof(struct input_event)`(来自 `<linux/input.h>`)编译期按目标架构自动取对——**这正是该用 C 的理由**。用 EV_ABS/ABS_MT_* 等宏而非魔数。

结构:`inject.c` = inj_open(path,mx,my)/inj_probe(写个SYN探测)/inj_down/move/up/close;`injector.go` 只留 findTouchDevice(解析 getevent 拿设备+max);`motion.go` = 薄 cgo 壳,Init 打开+探针成功才 haveInj,否则回退 `input` 命令(通用兜底,雷电实测 input tap/swipe 也通)。删掉了之前 Go 写字节 + 复杂缓冲回退。

验证:雷电 x86 点 Magisk 图标 → launcher 变 com.topjohnwu.magisk,注入生效。真机 arm64 走 /dev/input 低延迟。AutoGo 更通用的做法是走框架 InputManager 注入(带 displayId,多虚拟屏),需 Java/app_process,我们没上。相关 [[yolo-ncnn-own-so]] [[ldlibrarypath-appprocess-trap]]。
