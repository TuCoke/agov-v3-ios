# MCP 手机操作手册

核对日期：2026-11-09。适用代码：v2，核对基线 14c3bed。

想让自己的程序打开手机应用、点击按钮、输入文字或获取截图，可以通过这里的 MCP 接口完成。先准备有效 Token 和在线手机，再按功能查找调用方式。

## 第一次使用，从这里开始

1. 打开 [开始使用](mcp/getting-started.md)，设置 Token 和服务地址。
2. 运行“查看在线手机”，找到目标手机的设备 ID。
3. 运行“截图”，把手机画面保存到电脑。
4. 确认连接和截图正常，再尝试点击、滑动等动作。

第一个示例只查看设备，不会操作手机。后面的写操作示例会改变手机状态，执行前请确认目标设备和页面。

## 按你想做的事查找

| 我想做什么 | 查看哪一页 | 常用工具 |
| --- | --- | --- |
| 查看手机、电量、亮度，点亮屏幕 | [设备与状态](mcp/devices.md) | list_devices、device_info、set_screen |
| 打开应用、查包名、安装测试 APK | [设备上的应用](mcp/apps.md) | launch_app、list_apps、current_app |
| 点击、长按、翻页、缩放 | [点击与滑动](mcp/motion.md) | tap、swipe、pinch、gesture |
| 输入中文、切输入法、粘贴 | [文字输入](mcp/input.md) | input_text、ime_on、set_clipboard |
| 按文字点击、等页面加载 | [页面控件](mcp/ui.md) | observe、ui_tap、wait_for |
| 截屏、截取页面局部 | [截图](mcp/screen.md) | screenshot、screenshot_region |
| 找文字、图标、颜色和物体 | [图像与文字识别](mcp/vision.md) | ocr、find_text、find_image、watch |
| 下载图片到相册、读写文件 | [文件与媒体](mcp/files.md) | download_file、scan_media、read_file |
| 让手机请求某个 HTTP 接口 | [手机网络请求](mcp/network.md) | http_get、http_post |
| 在手机上保存少量进度数据 | [手机本地存储](mcp/storage.md) | kv_put、kv_get |
| 调用已注册的第三方接口或内部函数 | [扩展工具调用](mcp/tools.md) | list_capabilities、invoke_tool |

本手册覆盖当前代码中的 86 个 MCP 工具。每项都给出用途、参数、完整请求、Python / JavaScript 示例、返回说明和核对方法。网页点击语言标签即可切换，并记住选择。JavaScript 示例适用于 Node.js 20+；页面中的代码只展示，不会直接执行。返回值是格式示例，不是真机执行记录；目标部署和设备是否支持，以实际 tools/list 和回执为准。

## 先理解这三个小规则

**设备 ID 就是要操作哪台手机。** 用 list_devices 取得 id，后续传 device_id；不要填账号、手机型号或列表序号。

**点击坐标是屏幕比例。** 左上角约为 (0,0)，中央是 (0.5,0.5)，右下角约为 (1,1)。例如从 (0.5,0.8) 滑到 (0.5,0.3)，表示在屏幕中央从下向上滑。

**动作完成还要看效果。** 点击工具返回成功，只说明这次动作取得了成功回执；是否进入目标页面，需要截图或页面控件确认。

## 常见操作顺序

- 打开应用：list_apps 查应用 → launch_app 打开 → current_app 核对前台 → screenshot 看页面。
- 输入并搜索：ui_tap 聚焦输入框 → input_text 输入 → 核对文字 → press_key 按回车。
- 等待并点击：wait_for 等目标出现 → 检查 found → ui_tap 点击目标。
- 下载到相册：download_file 下载且 scan=true → file_info 查文件 → 到相册核对。

这些是调用顺序示例，不代表原始 MCP 多次调用会自动形成一个独占任务。对同一手机要逐条等待结果，避免并发争用屏幕。

## 遇到问题

- 没有设备：[开始使用](mcp/getting-started.md) 中的“列表为空”。
- 不知道怎么取返回值：[返回值怎么读](mcp/results.md)。
- 设备被占用、超时、结果未知：[常见问题](mcp/troubleshooting.md)。
- 协议初始化、工具分组、权限、幂等：[进阶参考](mcp/advanced.md)。

## 文档维护

手册依据 v2/adapters/mcp 注册参数和设备命令实现编写，参考 AutoGo 按模块解释参数和示例的组织方式，没有照搬其 Go API 或坐标单位。

网页由 server/site/gen_mcp_doc.py 生成，中文用途和示例在 mcp/reference.json 维护，工具参数保存在同一文件的 inputSchema。更新工具时同时核对说明与参数，执行生成器即可同步分类 Markdown 和官网页面，不需要修改服务端入口。
