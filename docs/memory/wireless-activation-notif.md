---
name: wireless-activation-notif
description: 无线调试免电脑激活改用通知RemoteInput(对标AutoGo/Shizuku);自动开无线调试不可能;待完善端到端
metadata: 
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-22T14:32:14.744Z
---

无 root 无电脑激活(安卓11+ 无线调试)已从"独立 PairingActivity"改成 **通知 RemoteInput**(对标 AutoGo privshell 的 `WirelessDebugFlowController` / Shizuku 同款,反编译实锤:用 `androidx RemoteInput`+`NotificationCompat.Action`+`SUBMIT_PAIRING_CODE` 动作)。

**为什么改**:系统「与设备配对」框是**最顶层窗口**,独立 Activity 顶不上去(实测 `am start` 后 mCurrentFocus 仍是系统框),用户没法在配对会话存活时填码。通知栏能浮在系统框之上,内联填码——这是唯一可行 UX。

**已实现**(AutoAgent):`WirelessPairing.java`(开无线调试设置+发带 RemoteInput 的通知)、`WirelessPairingReceiver.java`(收码→`Activator.wirelessPairAndActivate`=discoverPairing(NsdManager)+libadb pairCode+tcpip:5555+起 agent)。删了 `PairingActivity.java`。MainActivity「无线配对」按钮触发;先要通知权限再发通知(修了时序 bug)。真机验证:通知带"填码并激活"动作能正常发出(dumpsys 实锤)。

**真机坑(MIUI/HyperOS)**:App 通知默认关(`importance=NONE`),授 `POST_NOTIFICATIONS` 后才 `DEFAULT`、通知才显示;深链只到「开发者选项」总页,需手动滚到无线调试。

**关键结论——自动开无线调试不可能**:开无线调试= `settings put global adb_wifi_enabled 1` 需 WRITE_SECURE_SETTINGS(旁装 App 拿不到);配对码系统生成、只在弹框显示、App 读不到。**Shizuku 也不能自动开**,它只把"配对填码"做顺,开关那步永远手动/电脑/root。三条路:root(全自动)/ 电脑一次(`adb tcpip 5555`→自激活到重启)/ 纯手机(手动开开关+填一次码=天花板)。

**待完善**:①端到端真机跑通(用户手点通知内联填码那一下,adb 脚本驱动 SystemUI 通知栏太脆没跑完)②可选加 Shizuku 后端(bind ShizukuService 拿 shell,装了 Shizuku 的用户零激活;AutoGo 也重加了 shizuku 激活)。相关:[[injection-no-root-needed]] [[apk-shell-plan]] [[prefer-mature-solutions]]
