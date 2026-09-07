---
name: hyperos-install-mic-traps
description: HyperOS/A14 真机四坑:adb install 被 USB 安装开关拒(push+pm install 绕)、RECORD_AUDIO 的 appop 单独 ignore、logcat 被系统刷爆、am start 不 exported 的 Activity 报错但其实起来了
metadata:
  type: reference
---

2026-09-04 在生产机 63dfa249(2206122SC / Android 14 / HyperOS / arm64 / 无 root)装
locaAgent 出货包时撞到的四个坑,给用户写安装文档必须提第 1、2 条:

1. **`adb install` 直接 `INSTALL_FAILED_USER_RESTRICTED`** —— 小米开发者选项的「USB 安装」开关
   (要登录账号、还会自己关)。**绕法:`adb push` 到 `/data/local/tmp` 再 `adb shell pm install`**,
   shell 身份装不受那个 restriction 管。
2. **`pm grant` 成功但仍录不到音** —— 小米把 `RECORD_AUDIO` 的 **app-op 单独设成 `ignore`**;
   permission 和 appop 是两套,appop 是 ignore 就只录到静音(不报错)。
   要 `appops set <pkg> RECORD_AUDIO allow`。**光看 pm grant 成功会误判**。
3. **第三方 tag 的 logcat 几秒就被冲光** —— 小米自己的 ActivityManager 一条日志能几千字符。
   真机上别指望 `logcat -d | grep` 拿几秒前的日志,**改用截图 + dumpsys 取证**。
4. **`am start` 起不 exported 的 Activity**:打一行 `Permission Denial` 但 `result code=0`
   **其实起来了**。稳的做法是 `monkey -c LAUNCHER` 再点界面。

顺带两个取证技巧:
- 录音是否真开、有没有被静音,看 `dumpsys audio` 里 `pack:<pkg> -- silenced:false` 和采样格式;
  A14 状态栏绿色麦克风指示灯也是系统级证据。
- `untrusted_app_32` 是 **targetSdk≤32 的 SELinux 域名,不是 32 位进程** —— 别误读;
  位数看 `pm dump | grep primaryCpuAbi`。

相关:[[offline-voice-input]]、[[local-offline-apk]]、[[test-on-emulator-not-real-phone]]、[[msys-adb-path-trap]]
