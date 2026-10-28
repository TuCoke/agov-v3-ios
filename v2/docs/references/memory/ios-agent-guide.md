---
name: ios-agent-guide
description: "iOS被控端小白实现指南:原理/技术点(TrollStore+IOKit+cgo)/前置条件/分阶段步骤/风险;配方源自拆Ailin"
metadata:
  type: reference
---

# iOS 被控端 实现指南(小白版)

> 目标读者:没做过 iOS 的人。看完知道 iOS 上"控制别人手机"是怎么回事、我们要做哪些步骤。
> 配方来源:拆 Ailin 的 iOS 真身([[ailin-ios-teardown]]),不是猜的,是它生产在用的。
> 现状:**搁置——手上没 iOS 设备,PoC 做不了**([[ios-agent-plan]]),有真机再照本文动手。

---

## 0. 一句话总览

我们要做的 = **把现有的 Go agent 编到 iOS**,用 **cgo 调 iOS 底层(IOKit)** 来点屏/截图/输入,再用 **TrollStore 那套免越狱** 装上去。上层(服务端/编排/控制台/MCP/LLM/流程回放)**一行都不用改**。

关键认知:**不用 Swift/OC 重写,就是 Go+cgo**,和我们安卓 agent 同一套栈(Ailin 也是 Go+cgo+AutoGo)。

---

## 1. 为什么 iOS 能被控制(原理)

iOS 默认**不让一个 App 碰别的 App**(沙盒),正常做不了自动化。但有两把"钥匙"能撬开:

1. **私有权限(entitlements)** —— 苹果自家程序才有的特权(比如"能合成触摸""能截整块屏")。普通 App 拿不到,拿到就能调底层。
2. **CoreTrust 漏洞** —— 让 iOS **误以为你的程序是苹果亲自签名的**,于是放行上面那些私有权限。

拿到权限后,通过 **IOKit**(iOS 跟硬件/驱动打交道的接口)**直接合成触摸事件、直接读屏幕像素** —— 就绕过了沙盒,达到安卓 `/dev/input` + 截屏 一样的效果。

---

## 2. 三大技术点(逐个解释)

### 技术点 A:免越狱安装 = TrollStore 那套工具链
| 工具 | 干嘛的(大白话) |
|---|---|
| **ldid** | 给程序"盖章"(签名),把那份 **353 条 god 权限**盖上去 |
| **ct_bypass** | 利用 **CoreTrust 漏洞**,让"盖了假章 + god 权限"的程序能装能跑 |
| 结果 | 你的 App 变成 **平台程序(platform-application)**,拥有苹果内部级别权限、无沙盒 |

⚠️ 限制:**吃 iOS 版本漏洞,苹果补了就失效**(要跟版本赛跑)。Ailin 用 iOS 26.2 SDK 构建,说明目前还能跟上。

### 技术点 B:控制手机 = cgo 调 IOKit(只有 4 个原语)
这是核心。给我们 agent 的 `motion/images/ime/app` 包写 iOS 后端,cgo 调这几个 C 函数:

| 能力 | iOS API(配方) | 需要的权限 |
|---|---|---|
| **点击 / 滑动** | `IOHIDEventSystemClientCreate` → `IOHIDEventCreateDigitizerFingerEvent` → `IOHIDEventSystemClientDispatchEvent` | `com.apple.private.hid.client.event-dispatch` |
| **输入文字** | `IOHIDEventCreateKeyboardEvent` / `IOHIDEventCreateUnicodeEvent` | 同上 |
| **截图** | `CARenderServerRenderDisplay`(渲染整屏)→ `IOSurfaceCreate`/`IOSurfaceLock`/`IOSurfaceGetBaseAddress` 读像素 | `com.apple.QuartzCore.global-capture` |
| **拉起 App** | `SBSLaunchApplication` / frontboard `launchapplications` | `com.apple.springboard.launchapplications` |

> 这些函数名 + 权限,都是从 Ailin 二进制里直接抠出来的,照抄即可。也可对着 AutoGo 真身源码([[read-autogo-source-first]])看它 iOS 怎么封装。

### 技术点 C:连服务端 = 复用现有的,不重写
- Go + `gorilla/websocket`,连我们服务端的 `/agent`(和安卓 agent **同一套协议**)。
- 上层 **server / 编排 / 控制台 / MCP / LLM / flow 回放 全不用改** —— iOS 设备接进来就和安卓设备一样在控制台里出现、能投屏、能点、能群发。

---

## 3. 前置条件(动手前要备齐)
- [ ] **一台 iOS 真机**(⛔ 现在缺这个)——系统版本要落在 CoreTrust 漏洞可用范围内。
- [ ] **一台 Mac + Xcode**(编 iOS 的 Go+cgo 需要 iphoneos SDK / clang;在 Windows 上交叉编 iOS 极麻烦,老实用 Mac)。
- [ ] **TrollStore**(或单独的 `ldid` + `ct_bypass` 工具)——用来盖权限 + 免越狱安装。
- [ ] AutoGo 真身源码(参考 iOS 的 motion/images 绑定写法)。

---

## 4. 实现步骤(从 0 到能用,分阶段)

### 阶段 0 · 环境搭建
1. 准备 iOS 真机 + Mac(装 Xcode)。
2. 真机上装好 TrollStore(或备好 ldid + ct_bypass)。

### 阶段 1 · PoC:先验"路走不走得通"(最小,别贪多)
> 目标:只做两件事 —— **点一下屏、截一张图**。通了就证明整条路成立。
1. 写一个最小 Go 程序:cgo 调 `IOHIDEvent...` 点屏幕中央;cgo 调 `CARenderServerRenderDisplay`+`IOSurface` 截一张图存成文件。
2. 编译:`GOOS=ios GOARCH=arm64 CGO_ENABLED=1` + iphoneos SDK。
3. 用 **ldid** 盖上需要的权限(hid.client.event-dispatch + QuartzCore.global-capture 等)。
4. 用 TrollStore / ct_bypass 装到真机,跑起来看:**屏幕有没有被点、截图对不对**。
5. ✅ 通了 → 阶段 2;❌ 不通 → 多半是权限没盖全 / iOS 版本 API 变了,对着版本调。

### 阶段 2 · 接进我们的 agent
1. 在 agent 里加一个 **iOS 平台后端**:实现 `motion`(点/滑)、`images`(截图)、`ime`(输入)、`app`(拉起)的 iOS 版,复用阶段 1 的 cgo 代码。
2. 复用现有的 WebSocket 连接 + 命令分发(和安卓一样连 `/agent`)。
3. 控制台里 iOS 设备和安卓设备一样出现、能投屏、能点击、能群发。

### 阶段 3 · 打包成可分发的壳(对标 AilinCloudRunner)
1. 做一个安装壳:`ldid` 盖权限 + `ct_bypass` 装 + 下载/内置我们的 agent 真身。
2. (可选)加 **widget 扩展**做后台保活(WidgetKit Timeline 定时唤醒进程 —— Ailin 就这么保活的)。
3. (可选)端上加个"确定性脚本解释器"(对应我们的 flow 固化)省云端流量 —— Ailin 有 `ailinALInterpreter`。

---

## 5. 风险与注意(小白必读)
- **IOKit 是私有 API**:苹果不公开文档、大版本可能改结构,写的时候要**对着具体 iOS 版本试**,不能假设永远不变。
- **CoreTrust 靠漏洞**:苹果补一个版本就废,要**持续跟进**(准备好"这条路某天断了"的心理预期)。
- **合规灰色**:分发 ct_bypass + god 权限在政策上敏感。自用 / 授权测试没问题,**公开对外分发要谨慎**。
- **最省心的一点**:控制层是 Go+cgo,和我们现有 agent **同栈同框架**,所以这不是"从零学 iOS 开发",是"给现有 agent 补一个 iOS 后端"。

---

## 6. 相关记忆
- [[ailin-ios-teardown]] —— Ailin iOS 真身拆解(API 配方、安装壳、权限清单全在里面)
- [[ios-agent-plan]] —— 项目现状(可行度高、数周 PoC、**搁置=缺设备**)
- [[read-autogo-source-first]] —— AutoGo 真身源码(实现前先读,抄 iOS 绑定)
- [[agent-framework]] —— 我们 agent 的分包(motion/images/capture/device,和 AutoGo iOS 包一一对应)
