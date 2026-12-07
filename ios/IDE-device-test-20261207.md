# 2026-12-07 iOS IDE 真机测试

设备为 iPhone12,1、iOS 16.5.1、828×1792、屏幕倍率 2，已安装宿主为 6.8（68）。本次运行自己的 Go CLI、SDK 和原生宿主代码，没有运行 AutoGo 编译器。未输入账号或密码。

## 已确认

- USB 设备可访问，通过原生 Go USB 工具激活手机上的 AutoAgent 后可以取得系统截图；无需在手机输入密码。
- Go CLI 编译、上传和启动项目已在设备上跑通。
- 初次独立脚本启动时 UIKit 抛出 `Invalid parameter not satisfying: bundleIdentifier`。将最终 Info.plist 同时嵌入 Mach-O `__TEXT,__info_plist` 后，设备日志确认 `NSBundle.mainBundle.bundleIdentifier=dev.gomaton.ideproject`，插件窗口初始化成功。
- 外部场景的点坐标和预览比例不再硬编码为 3；改用设备实际屏幕倍率。取帧目标校验允许 2、3 倍屏，相关单元测试通过。
- 主屏保持 AutoAgent 时，独立预览窗可以出现，标题为 `WeChat · display 1 · 828×1792`。

## 尚未通过

| 项目 | 实际结果 |
|---|---|
| 微信副屏真实交互 | 当前显示地球启动图，没有看到主屏微信欢迎页的登录/注册按钮；不能认定已接管实际可交互页面 |
| 代码点击副屏 | 已向该 displayId 发送点击，未观察到登录页变化；不计为通过 |
| 副屏滑动 | 本轮没有完成有效滚动断言 |
| SDK 主屏截图 | `IOSurface 分配失败`，未取得有效像素 |
| SDK 副屏截图 | direct source capture unsupported；capture-now 回退失败，status=-1 |
| 屏幕状态与常亮 | SDK 曾报告 on=false，但系统截图实际有画面；设备仍会自动息屏，不能认定 KeepScreenOn 已生效 |

`contextAvailable=1` 和有效 contextId 只证明存在渲染上下文，不证明微信已提交正文帧，也不证明输入成功。最终结果图由原生 Go USB 工具取得，不是 SDK CaptureScreen 的成功证据。

运行项目为 `C:/Users/hb/agov-ios-ide-live-20261207`。本机证据保存在 `Downloads/AutoAgentIDE-packages/phone-evidence/`：`iphone-final-result.png`、`ios-final-test.log`。截图及设备原始日志不提交仓库。

下一步应核对远端场景是否已连接真实客户端及脱离启动快照、输入目标上下文，以及 IOSurface 分配与取帧路径。需要逐项设备断言，不能用静态编译或窗口显示代替。
