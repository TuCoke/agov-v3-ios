# iOS 原生副屏初始化修复与验收

本次修改基于自己的 v3 源码，参考本机 AutoGo 2.0.9 原生库的调用链和实际设备日志；没有将其原生二进制作为运行依赖。SDK 公开接口未变。

## 黑屏原因与修复

此前只启动目标进程、再创建一个随机场景。系统计算器收到场景请求后创建了 `_UIPlaceholderWindowScene`，窗口 contextId 始终为 0。FrontBoard 请求被接受不代表目标提交了可渲染画面。

源码新增 `runtime/app/application_support.m`，在冷启动前预留默认场景标识和 token，构建 `UISApplicationInitializationContext`、显示上下文及初始化服务，把 `APPLICATION_SUPPORT_SERVICE_MACH_NAME` 传给目标进程。场景创建沿用预留的同一标识与显示配置。初始化服务只接受目标 bundle 当前 RunningBoard PID，并绑定第一个已接受 PID；断线、失败、销毁均释放服务。

设备观察到了初始化服务端点建立；没有观察到 `initializeClientWithParameters:` 请求日志，因此不能声称这台 iOS 16 设备实际调用了该 RPC。已验证的是补齐默认场景初始化链之后，目标进程给出了非零 context 和真实画面。

`LaunchApp` 现在等待同一代次、同一 bundle 的 PID、sceneId、contextId 连续两次稳定，最多等待 15 秒；不再仅凭请求受理就返回成功。临时挂载宿主用于初始化，失败回滚并返回 false；不偷偷结束目标进程。UIKit 主线程调用不能阻塞等待，明确返回失败。

另一个问题是隐藏预览时把原生远程视图从窗口移除了，导致隐藏后的采集失去宿主渲染上下文。现在隐藏原生预览时保留远程视图与窗口关联，只隐藏可见内容；销毁时才移除。普通图片预览仍可移除。

## 真机证据与边界

设备为 iPhone12,1 / iOS 16.5.1。用户明确允许仅重启系统计算器；测试通过自有 Go CLI 编译上传运行，未安装 AutoGo IPA，未结束微信或抖音。

已验证：

- 原生计算器副屏 828×1792，有真实画面及 27 个 AX 节点。
- AX 节点清除并点击 7 得到 7；按 displayId 点击 8 得到 78，真实滑动删除一位后得到 7。
- 桌面静态区域 `(600,1040)-(820,1250)` 操作前后像素一致。该抽样不能代替任意主屏应用的全程焦点验证。
- 未显式显示预览时能取得真实计算器图像；隐藏后仍能取帧。
- 隐藏副屏 H.264 本地编码，3 秒 / 5 FPS，一轮取得 15 包、60312 字节，另一轮 14 包、59685 字节。该项不代表本轮验证了电脑解码或无线传输。
- 对本宿主已经拥有的同一副屏重复启动三次，PID、场景、context 与代次保持不变。
- 最后一轮独立源码验收通过：PID 27086，contextId 3129805059，隐藏编码 15 包 / 63377 字节。
- 已有计算器进程在主屏时另建场景，15.047 秒后明确返回 false；PID 27086 保留，失败 source 的 PID/context 清零、无可读帧，销毁后副屏不在列表中。未以重启掩盖接管失败。
- Go CLI、场景等待及 AX 轮询单元测试通过；新增原生实现通过 arm64 iOS 13 目标的 Clang 语法检查，并实际链接运行于上述手机。

**仍未完成的内容：**

- 已经由 SpringBoard 持有的任意 App，不重启迁移原场景到独立副屏。冷启动成功不能替代这个验收，原先 `cross-app` 失败记录仍然保留。
- 原生远程视图的宿主触摸回调，本轮脚本注入与主屏预览输入均观察到 0 个回调，但目标计算器实际变化正确。既有 UIKit 测试页回调验收与此不同；不合成人工回调冒充目标执行回执。
- 其他 iOS 版本、设备，以及全部 SDK 方法与组合尚未逐项测试。

## 复现

源码回归程序：`examples/native-vdisplay-acceptance/`。默认不结束已运行计算器；只有获准后才把 `restartCalculator` 改为 true。测试日志会给出设备临时证据目录，包含 PNG 和 H.264。

本机过程证据位于未入库目录 `out/ios/scene-ownership-probe-20261208/`：

- `initialization-service.log`：默认场景初始化修复后的首次成功。
- `retained-hidden-final.log`、`retained-secondary-before-show.png`：隐藏挂载修复及真实画面。
- `release-acceptance.log`：原生输入、主屏抽样、隐藏编码、同屏复用。
- `preview-callback-check.log`：主屏真实输入到预览后结果变化，但宿主回调仍为 0。
- `native-acceptance-verified.log`：最终源码验收；回调按现有可选观察约定单列，不宣称通过。
- `existing-rollback-final.log`：已有主屏进程的超时回滚、PID 保留和资源清理。

临时会话凭据和参考二进制不提交。

便携版 `AutoAgentIDE-portable-20261207-184502` 的 10 个原生/内部 SDK 文件及自有 `agov.exe` 已同步并逐个核对 SHA256。公开 SDK 壳子与对外 API 没有变化，不需要在用户项目复制原生实现。本轮未重建安装 IPA；独立运行程序由 CLI 重新编译上传。
