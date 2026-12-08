# iOS 亮屏后的剩余功能真机复测（2026-12-08）

设备为 iPhone12,1 / iOS 16.5.1 / TrollStore 宿主 AGScript 6.8（68）。由自己的 Go CLI 上传并执行当前源码编译的 ARM64 程序，无 Python，无替换参考库，对外 API 不变。用户自行调整自动锁定后继续测试。

## 本轮结果

第一组剩余 20 个用例全部 PASS：device、files、https、storages、utils、resource、dotocr、opencv、ppocr-v2、ppocr-v5、yolo、apkctl、console、hud、imgui、media、webui、ime、h264、live-h264。

取帧修改后的第二组共 5 项：images、motion、uiacc、live-vdisplay PASS；cross-app FAIL。本轮合计 25 个用例，24 PASS、1 FAIL。与此前同日的 vdisplay、preview-touch、main-images、wake 记录按用例去重合并，为 29 项、27 PASS、1 FAIL、1 DIAGNOSTIC。并非全部公开函数和参数都已完成行为验收。

| 项目 | 真机证据及范围 |
|---|---|
| 主屏实时 H.264 | 约 25 秒，375 包 / 350954 字节，Windows 解码 363 帧，无解码错误。PNG 为手机“显示与亮度”页面。没有发送主屏控制手势，因此不代表主屏鼠标点击已经验收。 |
| 自有测试页副屏投屏和控制 | 375 包 / 23200 字节，解码 351 帧，无解码错误。同一视频连接提交 down/up 后，目标副屏计数由 zero 变为 one。 |
| 自有副屏节点、点击、滑动 | 查找、节点属性与关系、文本写入、失效节点拒绝、坐标点击计数与滚动标记变化均通过。不是外部微信页面的输入验收。 |
| OCR | v2/v5 均实际识别内置 HELLO123 测试图。 |
| YOLO | 执行确定性 NCNN 检测头和后处理夹具，不能代表实际业务模型精度。 |
| ImGui | Metal 回调和控件布局断言通过；不等于全部控件物理触摸均已测试。 |
| 微信原进程副屏接管 | FAIL。PID 前后均为 1055；有非零 context，直接取帧状态从 -1 变为 0，但实际 PNG 是微信地球启动图，未出现登录页或可验证的原页面节点。 |

主屏 PNG 中“自动锁定”为 5 分钟；本轮投屏持续约 25 秒，不能据此宣称长期常亮已验证。此前独立进程的 KeepScreenOn 断言虽提交成功，仍约 40 秒息屏，该缺口没有被本轮掩盖或改记为通过。

## 取帧修改

`ios/runtime/app/display_host.m` 原来对 AGFrontBoardScene 直接返回 nil，外部 App 即便有有效 CALayerHost context 也不会进入像素拷贝。现在由 compositor 渲染当前展示视图的特定 layer 到 IOSurface，再转换为图像；不使用主屏截图冒充副屏帧，不采入整个预览窗口。符号或 context 不可用时保留失败。

调用 ABI 和 layer 身份参考 [WebKit QuartzCoreSPI.h](https://fuchsia.googlesource.com/third_party/webkit/+/fd6138a7be68c2a394fce56c9d83496044b4678e/Source/WebCore/platform/spi/cocoa/QuartzCoreSPI.h) 与 [WKWebViewIOS.mm](https://chromium.googlesource.com/external/github.com/WebKit/webkit/+/77899089cc29f732abe2c258e19c970c0df364e3/Source/WebKit/UIProcess/API/ios/WKWebViewIOS.mm)。具体手机行为以本轮 PNG 和返回值为准。

跨 App 验收程序调整为正常手机尺寸 1080×1920，并分别记录显示预览前后的源身份；页面文字断言之前保存实际副屏帧，防止把“页面标记缺失”直接当成黑屏。

## 尚未通过及未覆盖

- 微信场景仍停留在启动图。现有代码创建新的场景，并不能仅凭 PID 不变证明已接管之前打开的原页面。需继续处理目标场景激活、页面生命周期以及 AX 节点与输入定向，之后再证明主屏独立操作。
- 外部 App 的点击、滑动和跨 App 预览持续性尚未通过，不能用自有 UIKit 测试页替代。
- 本轮未验证外部 App 缩略预览、每个公开 API 的全部参数、多 iOS 版本、断线恢复和长时间运行。

## 构建与证据

修改后的完整 ARM64 程序编译、链接与签名校验通过；Windows 可运行的 internal/vdisplayhost、internal/framebus 单元测试通过。internal/stream 仅 iOS 可构建，未把 Windows 上的构建约束跳过当成测试通过。

本机证据（不提交会话密钥、手机原始日志和私人图像）：

- `C:/Users/hb/Downloads/AutoAgentIDE-packages/ios-vdisplay-retest-20261208/results.json`
- 同目录 `live-h264/decoded-frame.png`、`live-h264/received.h264`
- `C:/Users/hb/Downloads/AutoAgentIDE-packages/ios-external-frame-fix-20261208/results.json`
- 同目录 `cross-app/external-display.png`、`live-vdisplay/decoded-frame.png`

设备日志接口仍可能返回旧记录，本次结论只使用当前测试结果、视频统计和实采图像，未将旧日志当成当前运行证据。