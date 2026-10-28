---
name: uiautomation-single-slot
description: "UiAutomation 全系统只有一个槽位:孤儿 scrcpy 占着它,控件树/粘贴/滚动全废但投屏点击照常(最难查);agent 已自动清残留"
metadata:
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-14T09:05:00.000Z
---

2026-08-14 真机事故(MI 5X / Android 8.1)。**下次"控件类操作莫名失效"先查这条。**

## 症状与真因

现象:LLM 执行报 `粘贴: 失败(桥不可用 / 无匹配控件 / 无输入焦点)`,而**投屏正常、点击正常**。

真因:**UiAutomation 全系统只有一个槽位**,谁先 `registerUiTestAutomationService` 谁独占,后来者一律拿到
`IllegalStateException: UiAutomationService ...already registered!`。当时一个**孤儿 scrcpy server**
(`app_process / com.genymobile.scrcpy.Server 3.3.4`,PPID=1,adb 客户端早退了进程还在)占着它。

**为什么"一半好一半坏"**:投屏走 SurfaceControl、点击走 /dev/input,都和无障碍无关 → 照常;
控件树 / 粘贴 / 滚动 / 长按全依赖 UiAutomation → 全废。这种半死状态最难联想到 scrcpy。

**雪上加霜**:控件树失败会退到 shell `uiautomator dump`,而那条路占的是**同一个槽**,必然也失败 ——
logcat 里 20 秒白起了 20 个进程,每个都 FATAL EXCEPTION。

## 怎么确诊(一条命令)

```
adb shell dumpsys accessibility | head -5
```
- 能正常打印 `services:{}` → 槽位**空着**(正常)
- 崩在 `NullPointerException ... ResolveInfo.loadLabel` → **有 UiAutomation 服务注册着**
  (UiAutomation 服务没有 ResolveInfo,8.1 的 dump 会 NPE。这个"崩"就是判据)
- 另一个旁证:`settings get secure accessibility_enabled` 被置成 1 而 `enabled_accessibility_services` 是空

## 已修(agent 侧自愈)

- `agent/motion/uislot.go`:**白名单**清理占槽残留(孤儿 scrcpy / uiautomator / com.github.uiautomator /
  atx-agent / instrumentation / 我们自己的孤儿桥),两个触发点:**起桥前无条件清一次** +
  运行中拿到 `no_uiautomation` 时清一次再重试(15s 冷却防杀进程风暴)。
  **绝不做"杀掉所有 app_process"**;认不出来的不动,只留日志。当前这条桥靠 pid/ppid 排除。
- 桥侧错误码细化:`no_uiautomation <异常原文> / no_window / no_focus / refused cls=... editable=...`,
  Go 侧 `bridgeReason()` 翻成"下一步该做什么"。原来一律回 `err`,界面上就是那句三选一的废话。
  `dev.diag` 也加了 `ua=` 和 `uaerr=`。
- 真机验证过:埋一个 cmdline 带 `com.genymobile.scrcpy` 的诱饵 → 日志出
  `[uislot] 已杀掉占着 UiAutomation 的进程: scrcpy server(孤儿残留) (pid …)` → 桥就绪。

## 同一次挖出的另一个 bug(已修)

`VideoEncoder.stop()` 原来是 `static synchronized`,端着 `VideoEncoder.class` 等 pump 线程收尾 ——
而 pump 收尾时(`releaseOwned`)恰恰要这把锁。**锁反转**:每次停流必等满 2 秒、返回假的
`err pump_still_alive`,而桥是一问一答串行的,这 2 秒里点击/控件树/粘贴全排队。
logcat 实证:`Long monitor contention with owner main at VideoEncoder.stop() … releaseOwned for 1.863s`。
修法:只在锁内翻 `running` 标志,等待放到锁外。

**教训**:桥是串行单通道,任何在桥主线程上"等"的操作都会拖住全部能力 —— 写桥命令时先问一句
"这一步会不会 block 主线程"。相关:[[utils-bridge-lifecycle]] [[video-capture-todo]] [[read-official-source-before-changes]]
