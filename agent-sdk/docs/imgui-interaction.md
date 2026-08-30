# 端上交互 UI(imgui)方案探讨(2026-08-30,只探讨,未实现)

## 0. 澄清:AutoGo 用的不是 HTML,是原生 Dear ImGui
- `imgui` 模块 = **Dear ImGui**(C++ 即时模式 GUI,libimgui.so 2.9MB);脚本 `imgui.Run(func(){ imgui.Button("增加") ... })` 每帧重画。
- `console` = 悬浮日志窗;`hud` = 悬浮多色文本(状态条);都是简化的输出型悬浮窗。
- `resources/ui/index.html`(WebView)只是它 **APK 外壳的配置/登录页**,不是脚本 UI。
- **结论:脚本交互 UI 走原生 imgui 是对的;WebView/HTML 不适合(见下),我们照 imgui 走。**

## 1. 为什么 HTML/WebView 不合适(用户判断成立)
- 要拉起系统 WebView 运行时(体积/兼容/失焦限帧),shell 二进制里没有 Activity 承载;
- Go↔JS 桥转一道,富类型/回调都别扭,和"用户写 Go"的心智不一致;
- 即时反馈差(重绘、事件回环);
- **而且无论 HTML 还是 imgui,悬浮窗 + 触摸路由这块硬骨头都躲不掉**,HTML 并没省这部分,反而多背一个 WebView。

## 2. 需求分两档(先分清,别一上来全 imgui)
- **A 输出型**(占 70%):脚本跑的时候在屏幕上叠一个**状态/日志/进度**窗——console/hud。只画不收触摸,最简单、最高性价比。
- **B 交互型**:悬浮**控制面板**(按钮/开关/滑块/输入框),人在手机上**启动/停止/调参/选模式**——这才需要 imgui(收触摸)。

## 3. 技术拆解(我们的架构下 imgui 要几块)
```
① 悬浮 Surface     shell/root 用 SurfaceControl 在【主显示屏】建一个置顶 layer(≠虚拟屏;虚拟屏是离屏采集)
                   —— scrcpy/AutoGo 同法。我们 VideoEncoder 已用过 SurfaceControl.createDisplay(离屏),
                      主屏叠加层是新活(createSurface + 设 Z 序 + 尺寸/透明)。
② EGL/GL 上下文    绑定到 ① 的 Surface;Dear ImGui 的 GL backend 在其上渲染字体图集+控件。
③ 渲染循环         C 侧每帧 NewFrame → 回调进 Go(用户 draw func)→ Go 调 imgui.Button/Text(cgo)→ C EndFrame+提交。
                   即时模式:imgui.Run(f) = Go 侧 for 循环每帧调 f;所有 widget 都是 cgo 调 .so。
④ 触摸路由(最难)  悬浮层只在【控件区域】吃触摸、其余【穿透】给底下 App:
                   - 方案 a:整层可触摸,Go 拿到触摸点,命中 widget 就消费、否则用注入器把这一下补发到底层(易错);
                   - 方案 b:按 imgui 的窗口矩形动态设"可触摸区域"(SurfaceControl/输入区),窗外系统直接透传(更干净,需设 input region);
                   触摸来源:桥(utils.dex 能拿 InputManager 事件)或 /dev/input;注入器我们已有。
⑤ 输入法(中文)   编辑框输入:非 APK 模式用内置虚拟键盘(imgui 自绘)或走我们的 ime;APK 模式弹系统输入框(AutoGo 同款差异)。
```

## 4. 落到我们的分层(契合 Go 胶水)
- **native**:Dear ImGui(C++)+ GL backend + EGL/Surface 管理 → 编进 **libagovui.so**(或并进 libagovkit),发二进制。值钱/重活在 native。
- **sdk/imgui**(公开包,cgo 薄胶水):`Init()` / `Run(draw func())` / `Begin/End` / `Button/Text/Checkbox/SliderInt/InputText/SameLine/Separator` …;签名照 Dear ImGui 常用子集(不必全)。cgo 在 internal/kit 或新 internal/ui。
- **console / hud**(A 档):可用 imgui 画,或单独一个更轻的 Canvas 文本层(不需要 GL,SurfaceControl + Canvas 就行)——**A 档建议独立轻实现,不背 GL**。
- 触摸路由 + Surface 管理是新的 native 工程量(最难),EGL 在部分 ROM/Android 版本有坑(AutoGo changelog 多次修 imgui 乱码/崩溃/安卓16 适配 → 说明这块确实碎)。

## 5. 与"控制台(云端 web)"的分工
- 我们本来就有云端控制台(React)可远程点按/看画面——那是**运营/远程**视角。
- 端上 imgui 是**脚本自带的、给现场用户/被托管者**的交互(离线也在、贴着画面)。两者不冲突,受众不同。

## 6. 建议(待拍板)
1. **先做 A 档 console/hud 轻悬浮窗**(SurfaceControl 主屏叠加层 + Canvas 文本,无 GL、无触摸路由):脚本能在屏上显示状态/日志/进度,覆盖大多数"让用户看得见"的需求,工程量小、坑少。
2. **B 档 imgui(Dear ImGui + GL + 触摸路由)作为大件**:确有"现场人点按控制"需求再上;native 编 libagovui.so,sdk/imgui 薄 cgo;触摸路由优先方案 b(设 input region 让窗外透传)。
3. 输入法/中文:先复用我们的 ime(commitText),imgui 编辑框 P2。
4. 不做 WebView/HTML 脚本 UI(用户判断:不合理)。

## 7. 待拍板问题
- A 档够不够?还是直接要 B 档 imgui 交互面板?
- imgui 用 Dear ImGui(功能全、社区大、有现成 GL backend)还是自绘极简控件(更可控但重造轮子)?建议 Dear ImGui。
- 悬浮层 Surface:确认走 SurfaceControl 主屏叠加(shell/root 可,免 APK 悬浮窗权限);还是要兼容 APK 模式(SYSTEM_ALERT_WINDOW)。
