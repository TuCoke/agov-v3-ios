# iOS 副屏文字输入和原生键盘

## 使用方式及范围

先点击副屏 App 中的输入框，再点击预览标题栏的键盘按钮。在原生编辑框中输入并点击“发送文本”；“收起”关闭输入面板。中文存在未确认候选词时不发送。此实现是本地组合文字、明确发送到目标编辑器，不是逐键镜像另一 App 的整个系统键盘。

脚本继续使用已有的 `ime.InputText(text, displayId)`。没有新增公开 Go SDK API。以下新增内容均为私有运行层：

- `runtime/app/text_input.h/.m`：按来源校验和串行队列执行外部 AX 文本插入。
- `runtime/app/keyboard_panel.h/.m`：UIKit 编辑面板、发送回执及键盘生命周期。
- `runtime/app/display_host.m`：外部 App 文字分支、私有键盘诊断及关闭清理。
- `sdk/internal/vdisplayhost/preview.h`、`preview_ios.m`：标题栏键盘按钮及窄窗口控件布局。
- `tools/agov/ios_builder.go`：自己的 CLI 从源码编译上述原生单元。

## 输入约束

每次发送检查 displayId、generation、bundleId、PID、sceneId 和非零 contextId；AX 编辑器必须属于同一 PID、同一窗口 context，且仍可编辑。切换场景、销毁屏幕、关闭键盘或失效租约不能继续使用旧来源。

AX 查询和回执轮询在串行后台队列执行，不阻塞 UIKit 主线程。编辑器缓存按 displayId 隔离；只有没有新编辑器、旧值和选区未变且来源完全一致时才允许使用已准备的编辑器。新焦点明确属于错误场景时直接拒绝。

脚本/传输线程请求启动外部 App 时，先调用已有的 AX 服务初始化入口，再交给 FrontBoard 创建 UI；不在 UIKit 主线程等待辅助进程。服务初始化并非节点已可用的回执，仍以目标快照和输入变化为准。

插入只执行一次，等待目标文字或选区变化；未确认、来源改变或异常不会自动重发，避免重复文字。隐藏、最小化、重启目标和销毁时清理输入状态。

独立 overlay 没有普通 UIWindowScene 的键盘展示器。在本机自动键盘未展示时，动态核对系统 `UIKeyboard` / `UIKeyboardImpl` 选择器，将本进程自己的 UIKit 键盘放入自己的浮窗；关闭时恢复本地 delegate。不搬运其他 App 的键盘窗口。键盘和编辑面板范围内会暂时隐藏本宿主预览，关闭后恢复。

## 来源说明

参考本机 AutoGo 2.0.9 原生产物的 AX 焦点编辑器、插入与回执链路；未把其原生二进制作为依赖。键盘面板为自己的源码实现，不能称为取得了原版完整实现。

[nst/iOS-Runtime-Headers](https://github.com/nst/iOS-Runtime-Headers) 中的 [AXElement.h](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/AXRuntime.framework/AXElement.h)、[UIKeyboard.h](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/UIKitCore.framework/UIKeyboard.h) 和 [UIKeyboardImpl.h](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/UIKitCore.framework/UIKeyboardImpl.h) 仅用于 ABI 核对，是接口声明，不是 AutoGo 实现源码。私有接口的跨版本表现仍需逐机验收。

## 2026-12-08 本机验收

设备为 iPhone12,1、iOS 16.5.1，使用自己 CLI 编译的独立程序，不安装中间 IPA。

| 检查 | 结果及证据边界 |
| --- | --- |
| 四个原生实现静态编译检查 | 通过 |
| `tools/agov` 的 `go test ./...` | 通过 |
| Unicode、隔离、失效来源与不重发等原生断言 | 11 项通过，routing-failures=0；使用两个假 AX 编辑器，不等于外部 App 验收 |
| 真机原生面板、焦点、嵌入键盘 | presented=1、firstResponder=true、keyboardVisible=1、keyboardMode=embedded；截图核对有键盘 |
| 键盘实际触摸 | 系统 digitizer 点按自己键盘 Q 键，编辑框实际收到 Q；本机英文键盘布局 |
| 编辑面板发送 | 假目标收到中文和 emoji，另一 displayId 内容不变 |
| 抖音副屏公开 `ime.InputText` | 一轮通过；UISearchBarTextField 的节点 value 从原内容变成“杭州天气”，非只检查发送回执 |
| 抖音真实键盘按钮与组合框发送 | 启动前先初始化主屏 AX 的一轮通过；目标最终 value 为“杭州天气测试”，副屏原始截图人工核对相同文字 |
| 抖音副屏重复启动和 AX | 后续出现 AX snapshot unavailable（-25216），另有一次 context=0 超时；不归类为稳定通过 |
| 宿主启动前初始化 AX 后的复测 | 此前锁屏轮次没有进入 App 测试。随后获准执行普通上滑，已确认 unlocked=true，并在抖音副屏取得“杭州天气测试”的节点值和原始截图；重复的便携版测试仍发生 -25216，不能归类为稳定修复 |

复现原生断言的源码为 `examples/native-text-input-tests`；外部 App 验收例子为 `examples/vdisplay-text-input-tests`，默认关闭重启，需要明确开启。本机证据目录为 `out/ios/keyboard-acceptance-20261208`、`out/ios/external-text-acceptance-20261208`；日志含截图编码，原始会话文件和生成产物不入库。

不能以本次通过推断无重启接管已完成，也未逐项验证其他 iOS 版本、所有输入法、密码框及第三方自绘编辑器。

后续两项初始化实验（额外读取主屏快照、在本客户端再次设置 automation）均未消除便携版重复启动的 -25216，已撤回，不合入 SDK。公开 API 和原有节点实现保持不变。截图 `final-screen-1.png` 为普通上滑解锁后成功轮次的目标原始帧；`composer-success-0.png` 为此前成功轮次的主屏键盘效果，不能当作最后失败轮次已通过。

验收宿主 `/v1/log` 的旧实现只读取日志前 4 MiB。解锁前后连续输出多张 Base64 截图会截掉末尾日志；后续验收已改为只输出最终两张。该问题不能被解释成目标没有收到文字，也不能以截断日志冒充完整测试通过。

## 便携版

本次同步自己的 CLI、新增原生文件、宿主和私有预览实现，共 7 个源码文件及 CLI；源文件与便携资源 SHA-256 一致。项目 `sdk` 仍是公开声明，无须把上述私有实现复制到用户项目。

## 后续结果

最终按用户要求改用计算器验收。AX 结构节点剪枝与额外短消息超时覆盖已修正；计算器两次完整运行、每次三轮全部通过。三项真正解析器用例、11 项文字路由检查、原生键盘 Q 键触摸也通过。详见 [AX 兼容修复与计算器验收](AX-snapshot-fix-20261208.md)。这更新了上表中最终回归尚未完成的历史状态，不表示抖音自身异常已被修复。

最终同步范围在原有 7 个运行文件基础上增加了 `uiacc/axcore.m`、`ax_snapshot.inc`、`uiacc_actions.h`，合计 10 个源码文件及自己的 CLI。
