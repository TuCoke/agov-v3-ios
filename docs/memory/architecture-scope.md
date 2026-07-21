---
name: architecture-scope
description: "定档架构:不要虚拟屏/一机一实例,自研薄栈不绑AutoGo闭源核,识别混合(端上纯Go找图已验证)"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T05:41:20.385Z
---

**2026-07-19 锁定的架构决策:**

1. **不要虚拟屏(一机多开)** —— 用户明确不需要。这去掉了 AutoGo 唯一真正难复刻的护城河。形态 = **N 台物理手机,每台跑 1 个实例**(经典手机农场群控)。

2. **自研薄栈,不绑 AutoGo 闭源核** —— 之所以离开 AutoGo,就是它 1.16.2 把 H.264 core 关了(闭源、作者说关就关);为找图/CV 再回去依赖它 = 请回同样风险,且商用授权不明。既然不要虚拟屏,AutoGo 已无不可替代之处。

3. **手机端(每台/单实例,纯 Go 二进制,已跑通)**:采集(screencap/screenrecord,低延迟可上 scrcpy)+ 注入(root 走 /dev/input;无 root 走 adb,看 ROM)+ 找图 + 唤醒(svc power)。

4. **识别混合**:高频"找图→点击"紧循环放**端上**(纯 Go 模板匹配已真机验证:1440×3200 找 200×200 图标,F=8 匹配 50ms + raw 截图 150ms,置信 1.0);疑难/语义交**服务端 LLM**。找图**不需要 Java**,是纯计算(C/Go/服务端皆可);需要更强/多尺度再自己链**开源 OpenCV**(不经 AutoGo)。

5. **只自研差异化**:编排服务端 + Web 控制台(含自定义操作面板)+ LLM 决策 + 多设备多用户管理。投屏/注入/CV/穿透尽量用成熟开源(scrcpy/OpenCV/frp/Caddy),不造轮子。

6. **远程**:公网服务端 + TLS(WebCodecs 需安全上下文,见 [[video-static-idr-hold]]);手机端 root-agent + Magisk 开机自启拨公网。

**可行性:高** —— 难的注入/投屏/传输/离线检测/找图这轮都真机验证过,剩下是产品化(鉴权/TLS/编排/低延迟)。相关:[[injection-no-root-needed]] [[autogo-core-video-disabled]] [[compat-first-requirement]]
