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

## 便携资源同步补正

随后从 IDE 运行双屏示例时暴露了更早一批运行资源未同步：新入口桥导入 SDK 根包，但便携资源缺少 `ios/sdk/runtime_ios.go` 及 `internal/idehost`。因此此前只核对本次修改文件还不足以保证整套运行资源完整。

已对比 canonical 与便携版的全部 `ios/sdk`、`ios/runtime` 源文件，补齐/更新 9 个差异文件，并逐项核对哈希；包括根包、IDE 通信包，以及 core/stream 的遗漏更新。项目中 `sdk` 仍为公开声明，未复制私有实现进去。

CLI 增加构建前运行 SDK 入口检查；缺根包或 IDE 服务入口时直接报同步不完整。便携版 SDK 在 `GOOS=ios GOARCH=arm64 CGO_ENABLED=1` 下用 `go list -deps` 静态解析根包及传递依赖通过。本次按用户要求未编译示例或操作手机，实际双屏运行由用户点击 IDE 验证。

## 后续获准的双屏冷启动验收

用户从 IDE 运行后只出现计算器。读取实际日志确认：已有抖音 PID 24894 的新场景 contextId=0，15 秒后回滚；计算器独立副屏就绪。并非窗口相互重叠。

随后用户明确允许仅重启一次抖音来验证两个副屏。停止本项目旧测试脚本，示例对目标执行已获准的冷启动，等待旧进程退出，取得真实帧后才计入已打开数量。未修改 SDK 对外接口。

真机结果：抖音 PID 27753 / displayId 1，计算器 PID 27756 / displayId 2；各自 828×1792，有实际原始帧。两个窗口缩放 39%，位置分别为 `(253,129)` 和 `(253,933)`，主屏截图已人工检查，分别显示抖音视频和计算器，未重叠，保留运行供用户手动操作。没有自动执行点击测试，也不把本次结果称为无重启接管通过。

项目入口：`C:/Users/hb/agov-ios-ide-live-20261207/main.go`。当前示例对两个目标启用冷启动，重新运行会重启这两个 App，启动日志会明确说明。

证据目录：`out/ios/ide-two-displays-20261208/`，含 `two-displays-authorized.log`、`two-displays-0.png`（主屏）及 `two-displays-1.png`、`two-displays-2.png`（两副屏原始帧）。

## IDE 重复运行暴露的初始化顺序问题

用户下一次 IDE 运行仍然只有一个窗口。日志确认是最新冷启动代码，抖音新 PID 27815，计算器 PID 27825；抖音场景 contextId 为 0，不能归因于 IDE 未更新，也不能以此前单次成功证明稳定修复。

获准对抖音和计算器多轮调试后，第一轮带诊断的复现仍失败（抖音 PID 27994）。设备系统日志显示抖音把关键窗口绑定到了 `com.apple.frontboard.systemappservices` 的默认场景，另一个本宿主场景完成逻辑创建，却没有渲染内容。初始化端点已发布，但客户端 PID 和请求数均为 0；不能把端点发布当作初始化请求已执行。

与原版原生调用序列对比后，修正了两处顺序差异：

- 场景几何和前台属性通过初始参数一次提交；不再在 scene-create 回执前追加第二个 `updateSettingsWithBlock:` 事务。
- 先激活 presenter，再读取 `presentationView`，与参考序列一致。

同时补充初始化请求计数及目标进程退出检查；退出的进程直接报错，不再当作仍在等待画面。

这两项顺序调整后，重新编译运行取得抖音 PID 28084、计算器 PID 28086 的两个真实帧；同一个程序停止后再次启动，PID 28111 / 28112，两屏再次就绪。连续验证仍以对应日志和图像为准，不扩展为其他设备及无重启接管通过。

最后再执行一次完整编译运行，PID 28146 / 28148，两屏均有真实帧。因此修正后连续三轮成功（两轮完整 `ios run`、一轮同一产物的 `ios start`）。最后保存并人工检查主屏截图，两窗口分别显示抖音内容与计算器，位置不重叠；两块副屏原始 PNG 也分别读取成功。

原生静态检查、CLI 单元测试、场景等待和 AX 轮询测试通过。`application_support.h/.m`、`frontboard_scene.m` 已同步便携资源并核对哈希。结束后停止测试脚本，设备宿主返回 `running=false`，由用户在 IDEA 自行运行；本次未自动点击两 App 的页面。

本机日志：用户失败的 `two-displays-idea-latest.log`、修正前复现 `two-displays-repeat-1.log`、修正后的 `two-displays-repeat-2.log` 与 `two-displays-repeat-3.log`（位于上述 IDE 项目根目录）。完整系统日志仅留在未入库的本机证据目录。

所有轮次日志已复制到证据目录；最后一轮为 `two-displays-repeat-4.log`，截图为 `repeat-4-display-0.png`（主屏）及 `repeat-4-display-1.png`、`repeat-4-display-2.png`。
