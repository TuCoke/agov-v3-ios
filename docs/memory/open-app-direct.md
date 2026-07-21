---
name: open-app-direct
description: "打开App不该靠视觉点图标,直接按包名monkey拉起;仿AutoGo app.launch;已实现agent/app包+服务端名字→包名表"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T14:11:36.182Z
---

**决策**:"打开/启动某 App" 不用大模型视觉点图标(模型常认不出无标签图标,如 MIUI 浏览器蓝地球,还会死循环),改**直接按包名拉起**——仿 AutoGo `app.launch(pkg)` / `app.launchApp(name)`。

实现(2026-07-19 真机验证 MI5X):
- **agent/app 包**:`Open(pkg)` = `monkey -p <pkg> -c android.intent.category.LAUNCHER 1`(只需包名,免知道 Activity);`Foreground()` 校验前台;命令 `open_app` 回传 `op_result`。
- **server/apps.go**:`resolvePackage(输入)`——含 "." 当包名透传;否则查「显示名→包名」别名表(MIUI 内置 + 大厂 App)。client 消息 `type:"launch"` {app/pkg},支持批量群控。
- **控制台**:详情面板"🚀 直接打开 App",填名字或包名。
- op_result 进[[后台事件日志]]。

验证:设置/手机管家/浏览器(名字)+ com.xiaomi.market(包名)全部秒开。**浏览器是视觉 agent 死活认不出的,这里按名字直接开**——这就是"换个思路"的价值。

局限:别名表是 MIUI 包名,换 ROM 包名可能不同 → 用包名直传兜底。取 App label(名字)在纯 shell/Go(非 Java)拿不到,所以靠别名表而非设备枚举。与 [[llm-vision-integration]] 互补:开 App 走直拉,应用内语义操作才用 LLM。
