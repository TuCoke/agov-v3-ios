# iOS 失败项修复与真机复测（2026-12-08）

后续亮屏补测见 [剩余功能真机复测](SDK-remaining-device-tests-20261208.md)。以下保留此前锁屏状态下的历史结果；微信接管仍未通过，最新取帧已能取得启动图。


基于 12 月 7 日的 34 项验收，使用同一台 iPhone12,1 / iOS 16.5.1 / TrollStore 宿主 6.8（68）复测。运行自己的源码与 Go CLI，没有替换 AutoGo 的原生二进制，也没有使用 Python。公开 SDK 签名保持不变。

## 当前结果

合并原验收和本次逐项复测后：34 项中 28 PASS、2 FAIL、2 SKIP、1 PREVIEW_OPEN、1 INCONCLUSIVE。原来的 6 个失败项中，4 项已通过：`main-images`、`imgui`、`ime`、`h264`。`imgui` 通过的是 Metal 回调和控件布局断言，不代表物理触摸验收。副屏 `images`、`uiacc`、`motion`、`vdisplay`、`live-vdisplay` 回归通过。

| 仍未通过 | 本次证据 |
|---|---|
| live-h264 持续主屏投屏 | 已收到真实锁屏画面和数百个视频包，随后屏幕再次熄灭、最后解码图为黑色，因此整项仍为 FAIL；不能宣称已可稳定云控。通过同一连接提交了上滑，尚未证明主屏消费了手势。 |
| cross-app 微信原进程接管 | 同一微信进程可以取得新场景及 contextId，但该 context 的 AX 快照仍不可用，没有原页面节点与真实页面操作证明，仍为 FAIL。 |

设备实际停在系统锁屏；主屏启动 `com.apple.Preferences` 被系统拒绝。使用者已确认暂时无法操作手机，因此停止依赖正常解锁的后续测试。通知返回的 `unlocked=true` 也不能替代实际画面与应用激活证据。没有设置密码、修改锁屏策略或结束微信进程。

最终证据在本机 `C:/Users/hb/Downloads/AutoAgentIDE-packages/ios-acceptance-final-20261208/`。`live-h264/before-control.png` 是已解码的真实锁屏图，`decoded-frame.png` 是最终黑帧，两者均保留。34 个用例不等于所有公开 API 均已逐参数验收。

## 已定位和修复

1. 独立 Program.app 的签名配置缺少 IOSurface/GPU 客户端权限、屏幕采集权限及后台 Pasteboard 权限。补入相关能力后，真机 IOSurface 从分配失败变为成功，剪贴板读写往返通过。没有复制参考配置中的其他账号、钥匙串或设备抹除权限。
2. 主屏渲染回执被当成 `kern_return_t` 解读。真机 LCD 返回 1，却被丢弃并改读不存在的 TVOut（返回 0），得到黑缓冲区。修正布尔判断，并保留像素内容的独立验收，不能只看回执。
3. 对外 `WakeUp()` 的旧桥连续发送两次电源键，造成刚唤醒又熄屏。接到既有的按状态唤醒逻辑，只在确认为息屏时发送一次；`IsScreenOn()` 改读亮屏通知状态，避免后台 UIKit 的零亮度误报。独立脚本的常亮使用进程持有的显示休眠断言，进程退出自动释放，不修改用户自动锁屏设置。
4. ImGui 忽略独立插件已有的悬浮窗口，并创建未注册的新窗口。独立插件改在已注册窗口中绘制，使用可停止的主线程定时器驱动渲染，正常 App 场景仍用原来的窗口路径。关闭时只移除 ImGui 的视图，保留宿主窗口；触摸仅命中 ImGui 内容。
5. 电脑视频端口转发可以在手机监听端口尚未就绪时接受本地 TCP 连接。验收程序新增 `videoReady` 回执，控制器确认手机端监听后才连接；避免偶发的 accept timeout。
6. 外部副屏节点查询不能遍历宿主 UIView 来代替。新增内部按 render context 查询 AX 的路径，校验页面 token、连接代次、场景和 bundle；外部节点点击走与触摸相同的定向输入路径。查询失败不回退主屏节点。这一项仍需以外部 App 的真实帧和交互验收为准。
7. 输入源枚举正确解包 `IOHIDServiceClientGetRegistryID` 返回的 CF 数值对象；触点 index、transducer identity 和按下/移动/抬起的 mask 对齐本地参考调用点，同时保留多指状态与退出恢复。这些改动还不能被记为真实主屏点击、滑动通过。

## 构建与测试

```powershell
agov ios native-imgui
agov ios accept --no-wake --wake-screen --cases main-images,imgui,ime,h264,live-h264 --out C:/evidence/ios
```

`native-imgui` 使用自己的 Dear ImGui、绑定和 renderer 源码构建静态库。`--no-wake` 表示不用 Instruments 反复激活安装的宿主；`--wake-screen` 表示在测试进程中按真实状态唤醒并持有常亮断言。均由 Go CLI 编排。

仅对用户明确授权的无密码测试手机，可在 `live-h264` 中显式增加 `--unlock-no-passcode`，经同一视频控制连接提交一次底部上滑。此选项默认关闭；提交成功本身不是手势生效证明，需要检查前后解码帧。

视频验收必须同时有收到的数据、实际浏览器解码帧和可见画面。仅有有效的黑色 H.264 流不会通过。原始流、解码 PNG、逐项 JSON 和手机日志保存在本机证据目录，不提交设备日志或会话密钥。

## 参考边界

剪贴板后台限制可见 [Apple 开发者论坛的同类问题](https://developer.apple.com/forums/thread/679587)。AX context 查询的动态签名参考 [系统运行时头文件](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/AXRuntime.framework/AXUIElement.h)，实际调用前仍核验设备上的方法签名。

本地 `third_party/autogo-reference/ios-2.0.4/sdk/shell/AutoGoRunner.app/agoverlayd` 的 `_AGVLaunch` 中，`0x10001a2b8` 设置 signal=9，`0x10001a2bc` 调用导入的 `kill`，随后进入 `_AGVWaitProcessExit`。这说明该参考路径会结束旧进程，不能用来证明“保持已经打开的微信原进程并接管页面”。本轮没有杀死或重启微信。该证据针对本地 2.0.4 样本，不外推为所有发布版本的行为。
