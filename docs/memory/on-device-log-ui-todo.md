---
name: on-device-log-ui-todo
description: "手机屏上悬浮日志窗(仿 AutoGo console)——待办,调试用;暂用 agent.log+tail 顶"
metadata: 
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-21T03:04:09.989Z
---

**待办(用户 2026-07-21 提出,先记录后做)**:在**手机屏幕上显示一个悬浮日志窗/UI**,方便调试(尤其拔 adb / 断连时肉眼看)。

**AutoGo 怎么做的**:有 `console` 包(悬浮日志窗,`New/SetWindowSize/SetTextColor/Println/Show`)+ `hud` 包(单行悬浮文本),都用它的 **imgui(Dear ImGui C++ 绑定)+ 原生 OpenGL ES 覆盖窗**渲染(自建系统覆盖 surface)。本地 `android-agent/AutoGo/{console,hud}.go` 是**空壳**,真实现在上游 [[autogo-reference]]。

**代价**:要港 = 把 imgui + GL 覆盖窗那整套搬进新 agent —— 正是薄栈时砍掉的重家伙,专门一摊活。

**暂时替代(够调试用,零成本)**:
- agent 日志已写到设备 `/data/local/tmp/agent.log`(run.bat nohup 重定向)→ `adb shell tail -f /data/local/tmp/agent.log`。
- 连着服务端时,控制台"本机日志"已实时显示。
- 已给 agent 连接流程打详细日志(端点/发现广播/切换原因),tail 一目了然。

**何时做**:等"拔 adb 也想在手机上肉眼看日志/状态"成刚需,再评估 ①轻量(Android 通知/Toast 弹关键事件) 或 ②全套(港 AutoGo console imgui 覆盖窗)。见 [[agent-connection-robustness]]。
