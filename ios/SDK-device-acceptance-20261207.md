# iOS 整体验收：2026-12-07

后续修复与复测见 [2026-12-08 修复记录](SDK-device-fixes-20261208.md)：当前汇总为 28 PASS、2 FAIL，其余状态保持独立记账。

设备 iPhone12,1，iOS 16.5.1；已安装宿主 6.8（68）。本轮使用自己的 Go CLI 编译、上传和启动诊断程序，通过 USB 传输。没有使用 Python，没有更新手机 IPA，也没有验证无线网络。

## 结果

34 个独立用例：24 PASS、6 FAIL、2 SKIP、1 PREVIEW_OPEN、1 INCONCLUSIVE。这些是场景断言，不是所有公开方法全部通过。

通过：core、app、device、files、https、storages、utils、resource、dotocr、opencv、ppocr-v2、ppocr-v5、yolo、apkctl、console、hud、media、webui、vdisplay、images、uiacc、motion、h264-vdisplay、live-vdisplay。

其中 images、uiacc、motion、vdisplay 和副屏投屏针对诊断程序自己拥有的 UIKit 页面。不能将其解释为微信等外部 App 已可用。media 只验证缺失文件的错误返回。

| 尚未通过 | 证据 |
|---|---|
| main-images | SDK 主屏截图未返回像素，设备日志为 IOSurface 分配失败 |
| h264、live-h264 | 主屏流 0 包、0 解码帧，不能用于整机云控 |
| imgui | 当前独立脚本没有取得满足条件的前台 UIKit 窗口或 Metal 环境 |
| ime | UIPasteboard general 名称无效，剪贴板读写不一致 |
| cross-app | 微信副屏节点中未出现原页面标记，不能证明接管成功 |
| frontboard-preview | 仅打开预览，不计 PASS |
| preview-touch | 未观察到完整的物理按下、移动、抬起回调，不计 PASS |
| plugin、rhino | 文档声明 Android 专用，iOS 跳过；iOS JS 在 apkctl 中另测 |

副屏实时视频首轮实际收到 375 个 H.264 包，Windows 浏览器 WebCodecs 解码 367 帧。通过同一连接向已知测试按钮发送 down/up 后，手机节点与视频画面从 zero 变为 one。`decoded-frame.png` 是 H.264 解码结果，不是系统截图。自动按钮测试不代表真实鼠标滑动和外部 App 注入已验收。

公开函数和方法声明清单共 6369 项（含大量生成的 ImGui 绑定），初轮记录执行 160 项。内部调用命中不代表行为验证；未执行方法明确列入 CSV。常量、结构体字段及别名继承方法不能由函数覆盖率证明。iOS 公开 SDK 当前没有 video 包，本次测试使用已有运行层视频入口。

## 本轮修复

- 独立 Program.app 优先采用自身 bundle 身份；旧裸 worker 才回退宿主 `--bundle`，避免自己的副屏被误当成外部宿主。
- USB 程序上传包带齐原生模型与资产；修复 PPOCR 模型编译后存在、上传时遗漏的问题。v2/v5 均已在真机执行 OCR 断言并通过。
- 测试存储表使用独立名称，恢复剪贴板；不清理用户应用数据、不卸载或重启设备。
- Windows 调试页按顺序发送 pointer 事件，避免 HTTP 请求并发导致 down/move/up 乱序。此改动仍需物理鼠标拖动的独立验收。

## 复跑

先使用 `agov ios connect` 连接自己的宿主。在项目中运行：

```powershell
agov ios accept --out C:/evidence/ios
agov ios accept --cases ppocr-v2,ppocr-v5 --append-results --out C:/evidence/ios
agov ios report C:/evidence/ios
```

`accept` 编译一个诊断程序，每个用例独立启动并保存状态、原始日志、系统截图、覆盖计数。视频用例额外保存 H.264 与浏览器解码 PNG。浏览器必须允许 WebCodecs，打开 CLI 打印的本机地址。系统截图不替代 SDK 截图断言。

`--no-wake` 只适用于自己的离屏诊断页面；不能用于证明前台或物理触摸行为。`--reuse-build` 仅用于诊断二进制没有源码变化的控制器复测；SDK 或诊断源变化后必须重新构建。

本机证据目录：`C:/Users/hb/Downloads/AutoAgentIDE-packages/ios-full-acceptance-20261207/`。`results.md` 是场景汇总，`sdk-api-results.csv` 是逐方法执行记录，`summary.json` 是机器可读汇总。截图、原始流、会话密钥和设备日志不提交仓库。
