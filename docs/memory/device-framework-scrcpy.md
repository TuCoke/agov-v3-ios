---
name: device-framework-scrcpy
description: "device写能力(音量/震动/屏幕态)走scrcpy式FakeContext框架API而非shell,跨ROM更通用、破MIUI音量拦"
metadata: 
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-22T13:08:56.156Z
---

device 的"写"能力(音量 set / 震动 / 屏幕态)最终**不走 shell,走 Android 框架 API**,对标的是 **scrcpy**(不是 AutoGo——AutoGo 走 shell,在 MIUI 上音量 set 被拦)。这是"看成熟方案怎么做"的结论([[prefer-mature-solutions]]),不是猜。

**为什么框架比 shell 通用**:shell 命令名各 ROM/版本会变(media→cmd media_session、vibrator→vibrator_manager),且 MIUI/HyperOS 无 root 用 shell 改音量被 AppOps 拦(shell 无 MODIFY_AUDIO)。框架 API 签名跨版本稳定;伪装成 `com.android.shell`(shell uid 2000 的包名)后 AppOps 校验通过 → **MIUI 也能改音量**(实测 15→95,shell 永远做不到)。

**实现(`agent/utils/Utils.java`,照 scrcpy Workarounds+FakeContext)**:
- `ctx()`:反射 `ActivityThread` newInstance + set `sCurrentActivityThread`/`mSystemThread` + `getSystemContext()` 拿系统 Context,包成 `ContextWrapper` 覆写 `getPackageName/getOpPackageName`→`com.android.shell`,A12+ 覆写 `getAttributionSource`(SHELL_UID)。
- **必坑**:`getSystemContext` 内部 `new Handler` 要本线程有 Looper,裸 app_process 主线程没有 → **先 `Looper.prepareMainLooper()`**,否则抛 `Can't create handler...Looper.prepare()`。
- `patchIdentity(service)`:把 manager 的 mOriginalContext/mApplicationContext/mContext 改成 fakeCtx、mPackageName 等改 com.android.shell(scrcpy 的 mContext 手术,泛化),让"写"操作的 callingPackage=com.android.shell。
- 命令:`dev.volget/volset`(AudioManager)、`dev.vibrate`(Vibrator/VibratorManager)、`dev.screen`(PowerManager.isInteractive)、`dev.diag`(查 ctx 状态)。
- Go 侧 `agent/device/device.go`:`GetVolume/SetVolume/Vibrate/IsScreenOn` 优先 `motion.UtilsExec("dev.*")`,桥不可用回退 shell。亮度仍走 `settings`(AOSP 通用,无需框架)。

诊断法:`printf 'dev.diag\n' | CLASSPATH=/data/local/tmp/utils.dex app_process /data/local/tmp com.autogov.utils.Utils`。相关:[[utils-bridge-lifecycle]] [[rom-command-compat]] [[device-command-batch]] [[autogo-reference]]
