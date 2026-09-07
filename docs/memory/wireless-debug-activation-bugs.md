---
name: wireless-debug-activation-bugs
description: 无线调试免电脑激活的三个真 bug(tryAuto不试无线端口/配对后连错端口/通知发不出来);含无线调试两个端口的区别和 MIUI importance=NONE 坑
metadata: 
  node_type: memory
  type: project
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-04T14:56:53.867Z
---

locaAgent「开了无线调试也授权了还是起不来内核」是三个 bug 叠加(2026-09-04 真机 A14/HyperOS):

**① `tryAuto` 从来不尝试无线调试端口** —— 只有 root 和固定 `service.adb.tcp.port`(5555)两档。
配对是一次性的(配完密钥就在系统已配对列表里),之后只要 mDNS 现找端口就能连,但这一档不存在
→ 配对过了照样失败,界面还继续劝他去配对。已补第③档(先 `wirelessOn()` 查开关,
没开就跳过省掉 mDNS 那 8 秒干等)。

**② 配对成功后在【配对端口】上跑命令** —— 无线调试有两个 mDNS 服务:
`_adb-tls-pairing._tcp`(配对,**一次性**,配完通道就关)和 `_adb-tls-connect._tcp`
(跑命令,**每次开关都换端口**)。原代码拿配对端口去发 tcpip/跑脚本,必然失败;
还假设能开出固定 5555(那是 `adb tcpip` 时代的老路)。`pairCode` 返回值也被忽略了。

**③【最致命】填配对码的通知根本发不出来** —— 配对码填在通知的 RemoteInput 里,
那是免电脑激活唯一入口。`POST_NOTIFICATIONS` 声明了但从没申请过;
更狠的是 **MIUI 把新装应用通知整体关成 `importance=NONE`**(权限给了也发不出)。
所以用户从来没见过那条通知,已配对列表里的 Gomaton 是旧密钥留下的。

**Why:** 三个都在"用户看不见"的层面,单看界面只知道"激活失败"。

**How to apply:**
- 判"通知能不能发"必须用 `areNotificationsEnabled()`,**不是查权限** ——
  MIUI 下权限 granted 但 importance=NONE;而且只查权限会死循环
  (`requestPermissions` 已授权时不弹框 → 用户点了没反应)。
  分两种:权限没给→弹框;给了但被关→跳 `ACTION_APP_NOTIFICATION_SETTINGS`
- `dumpsys notification` 里看 `AppSettings: <pkg> importance=` 就能确诊
- `am broadcast` 发不进 `exported="false"` 的 receiver(adb shell uid 2000 只 enqueue 不派发)
- **别在用户生产机上盲点系统设置页坐标**:`am start APPLICATION_DEVELOPMENT_SETTINGS`
  打开的是开发者选项顶层不是无线调试页,盲点会误触(我点开了「演示模式」,已取消)
- 未定论:libadb 连 connect 端口报 `Stream closed.`,要用当前密钥配对一次才能判断
  是密钥未授权还是 TLS 实现问题

细节见 locaAgent/docs/status.md 的「开了无线调试也授权了」一节。
相关:[[wireless-activation-notif]]、[[injection-no-root-needed]]、[[error-ux-say-the-next-step]]、
[[hyperos-install-mic-traps]]
