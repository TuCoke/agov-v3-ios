---
name: test-on-emulator-not-real-phone
description: "测试一律用雷电模拟器,不要动真机(63dfa249);真机是用户在用的生产机"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-04T08:14:25.494Z
---

**2026-09-04 用户明确要求:验证/测试一律用雷电模拟器,不要动真机。**

真机 `63dfa249`(Redmi K50 / Android 14 / HyperOS V816 / 无 root)是用户在用的机器,上面挂着云控的 agent。我当时想在它上面验"免电脑激活三连"(`pm revoke` → `pm grant` → 改 `adb_wifi_enabled`),被拦下。

**Why**:真机是生产环境。哪怕改动可逆(revoke/grant、settings put),动它就有可能打断用户正在用的东西 —— 而且这类验证天然要反复试错。

**How to apply**:
- 默认设备 = 雷电(`E:\leidian\LDPlayer9\adb.exe`,注意端口会变:重启后可能从 emulator-5554 变 emulator-5556,**每次先 `adb devices` 确认**,命令一律带 `-s`)
- 真机连着的时候更要带 `-s`,别让命令落到它身上
- 需要真机才能验的东西(如无线调试配对、无 root 的 SELinux 行为)→ **先问,或者请用户提供一台备用机**,不要自己上手
- 雷电默认 root + adb 常开,**关掉它的 root 开关**能覆盖"shell 身份"那一档;真正只有真机能验的只剩"无线调试配对"那一小段

相关:[[local-offline-apk]] [[test-scripts-isolation]] [[adb-must-use-nox]]
