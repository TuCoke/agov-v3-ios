# iOS 原生 AX 源码接入与验收

## 源码来源区别

- AutoGo 2.0.9 更新包内的 `AutoGo/core/uiacc_ax_ios.m`：可读取的 Objective-C 实现。本次直接复用其快照元素注册、稳定句柄、原生节点动作、单次动作校验及句柄清理代码，放入 `sdk/uiacc/uiacc_actions.h`。
- [nst/iOS-Runtime-Headers 仓库](https://github.com/nst/iOS-Runtime-Headers) 的 [AXElement.h](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/AXRuntime.framework/AXElement.h)（[原始文件](https://raw.githubusercontent.com/nst/iOS-Runtime-Headers/master/PrivateFrameworks/AXRuntime.framework/AXElement.h)）：由运行时导出的苹果私有 AXRuntime 类接口声明。不是 AutoGo 源码，没有方法体；仅用于核对 ABI，不作为功能已实现的证据。配套的 [AXUIElement.h](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/AXRuntime.framework/AXUIElement.h) 用于核对底层元素、缓存与消息接口；声明较旧，实际使用前必须动态核对设备上的选择器和类型。
- 更新包的 `agoverlayd`：已编译产物，只用于分析，不作为 v3 的运行依赖。

本机参考 `uiacc_ax_ios.m` 的 SHA-256：`09D1B1170F6CF06883E9BB903F82ECB3C3D30AA054CBEEEFC50315546E0FDABC`。

适配部分：行 JSON 的 `parent` 对应现有 v3 `parentIndex`；保留本项目的节点字段和 displayId 来源校验；补充诊断文字。没有添加 Go 对外 API。

## 本次修复

1. 自有 FrontBoard 脚本签名增加 `com.apple.accessibility.api`。单独增加此项即可在本机恢复主屏 AX 查询；无须合入实验 TCC 列表、look-me-up 声明或提前改变 UID 的构造函数。
2. 公开节点 Click、长按、显示、编辑、选择、剪贴板与滚动动作接入原生节点句柄。ClickCenter 保留显式坐标点击语义；原生动作失败不自动重复坐标点击。
3. 节点消失、来源更换或租约释放后拒绝旧节点；最后一个租约释放才清理原生句柄。
4. 增加同屏退役屏障，避免新采集器刚建立就被旧采集器的清理删除。
5. 禁止把外部 App 的预览容器节点当成 App 节点；无渲染 context 时拒绝代码触摸。
6. 失败采集采用退避，可用性通过私有诊断报告。曾经添加的 1 秒 AX 消息超时覆盖已在后续[兼容修复](AX-snapshot-fix-20261208.md)中移除，当前使用框架默认消息策略。

## 正式源码真机结果

设备 iPhone12,1，iOS 16.5.1。编译根目录为本项目，没有使用实验平台副本。

宿主 PID 24890，程序摘要 `05b326a8d010326723a02f44b981306347288c8f72b29d911c0278fcfcf6d820`。

| 测试 | 结果 |
| --- | --- |
| 原生编译、上传和运行 | 通过 |
| 三轮 New/Release，每轮三次读节点 | 九次均为 27 个节点 |
| 释放一个租约，另一租约继续读取 | 通过 |
| 原生清除按钮、数字 7 press | 返回成功；实际结果节点为 7 |
| 释放后旧节点 IsValid 和 Click | 均为 false |
| 验收脚本汇总 | failures=0 |
| 截图核对 | 计算器实际显示 7，无空预览覆盖 |

复现源码：`examples/ax-native-acceptance`。本机证据保存在忽略目录 `out/ios/ax-native-acceptance-20261208/runtime.log` 和 `calculator-native-press.png`。

## 未通过的独立项目

已有主屏 App 的无重启副屏迁移仍失败：计算器 PID 24349 和抖音 PID 24160 保留，但新场景 context 为 0。开启 AX 客户端访问后重新测过，结果相同。实验中的默认场景 ID 替换也未获得画面，未合入正式运行实现。

本次通过的是主屏原生 AX 采集和按句柄点击，不是系统场景迁移。编辑、剪贴板、长按和滚动已接入源码，但尚未逐项真机验收，不能把数字按钮点击当成这些动作已通过。
