---
name: libadb-shell-stream-closed
description: "libadb-android 的 openStream(\"shell:\"+cmd) 一次性形式会抛 Stream closed;必须 openStream(\"shell:\") 再把命令写进 output stream。定位靠看 adbd 侧日志"
metadata: 
  node_type: memory
  type: reference
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-04T15:53:16.902Z
---

locaAgent「无线调试也配对了还是连不上端口」折腾了一晚,真根因在我们对
libadb-android(`io.github.muntashirakon.adb` 3.1.1)的用法:

```java
// ❌ 一次性形式:adb 协议本身认它,但 libadb 这么用会在读取时抛 "Stream closed."
openStream("shell:" + cmd)

// ✅ 官方 README 的用法:开交互 shell,把命令写进 output stream(「先写后读」)
AdbStream s = openStream("shell:");
s.openOutputStream().write((cmd + "\nexit\n").getBytes());  // 末尾 exit 不能省,否则读不到 EOF
s.openInputStream()...
```

**Why:** 这个 bug 极难定位 —— 错报在客户端,而连接其实一直是通的,于是所有面向用户的
文案都在猜"没配对/没授权/不在同一网络",方向全错。

**How to apply:**
- **定位 adb 类问题必须看 adbd 那一侧的日志**:`logcat | grep -E "adbd|adb_auth|AdbConnection"`。
  当时它明确写着 `Matched auth_key=... Gomaton` / `Handshake succeeded` /
  `adbd_wifi_secure_connect: connected` / `read thread spawning` / `alwaysAllow = true`
  —— 一眼就能排除掉"配对/授权"整条方向。
- **`adb 协议支持` ≠ `这个库这么用支持`**:接第三方库先读 README 的用法示例
  (见 [[read-official-source-before-changes]])。
- libadb 还有 `autoConnect/connectTcp/connectTls(Context, timeout)` 会自己做 mDNS 发现,
  比手写 NsdManager 省事(我们手写的那套也能用,发现结果正确)。
- 修完真机一次通过:`已用 adb-tcp(:5555)激活` → 内核起来 → 派任务 → `bluetooth_on=1`。

顺带两条 MIUI 事实:
- **通知权限要用户亲自点过才算数**:`pm grant POST_NOTIFICATIONS` + `appops allow` +
  `dumpsys` 显示 `importance=DEFAULT`,`areNotificationsEnabled()` **仍返回 false**。
- **「USB安装提示」框里的「拒绝后下次安装不再提示」一旦被点到,adb 装包就静默失败**
  (`INSTALL_FAILED_USER_RESTRICTED`,连框都不弹);恢复要去开发者选项打开「USB 安装」。
  绕法:`adb push` 到 `/sdcard/Download/` 让人在文件管理里点装。

相关:[[wireless-debug-activation-bugs]]、[[hyperos-install-mic-traps]]、[[local-offline-apk]]
