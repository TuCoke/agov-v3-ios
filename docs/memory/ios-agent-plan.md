---
name: ios-agent-plan
description: "iOS被控端:可行度高(Ailin实证Go+cgo+AutoGo路线),配方已知;现状=搁置,手上没iOS设备做不了PoC"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-18T02:34:03.726Z
---

**iOS 被控端 —— 结论:可行,但暂缓(2026-08-18)。**

**可行性(高,已实证)**:拆 Ailin 的 iOS 真身证明 [[ailin-ios-teardown]] —— 它就是 **Go+cgo+AutoGo(和我们同源)+ gorilla/websocket(和我们同款连接)**,iOS 平台原语 = 4 个 cgo→IOKit 调用(点击=IOHIDEventCreateDigitizerFingerEvent+DispatchEvent;文字=IOHIDEventCreateKeyboardEvent;截图=CARenderServerRenderDisplay+IOSurface;拉App=springboard)。安装靠 TrollStore 壳(ldid 盖 god 权限 + ct_bypass 绕 CoreTrust)。

**我们要做的**:给自家 agent 加一个 iOS 平台后端(那 4 个 cgo→IOKit 原语,配方已知,可对着 AutoGo 真身源码 [[read-autogo-source-first]] 抄)+ TrollStore 签发壳;**上层(server/编排/控制台/MCP/LLM/flow)全复用**。量级=数周 PoC,不是数月重做。

**现状 = 搁置**:**手上没有 iOS 设备**,PoC(编到 ios/arm64→cgo 点屏+截图)现在做不了。等有真机再起。剩余真难点不变:IOKit 私有 API 版本敏感、CoreTrust 安装吃 iOS 漏洞(苹果在堵、灰色地带)。落地页下载中心的 iOS 暂不列(见 iOS 只列安卓的决定)。
