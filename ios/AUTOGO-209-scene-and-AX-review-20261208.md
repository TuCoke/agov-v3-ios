# AutoGo 2.0.9：已有 App、副屏和 AX 故障路径

本次依据本机 2.0.9 更新包重新提取的 SDK 源文件，以及原生宿主反汇编。没有将反汇编称为原始 Objective-C 源码，也没有把原版二进制当成 v3 实现使用。

## 已确认的实际处理

| 位置 | 处理 | v3 状态 |
| --- | --- | --- |
| core/vdisplay_ios.go，vdisplayLaunch | 返回宿主请求是否成功，未等首帧 | 保持接口语义；显示预览后另行验证 context、PID、scene、附着状态 |
| 原生 _AGVLaunch | 会话状态检查；拒绝其他活动副屏占用同一 App | 保留已有副屏复用和重复归属拒绝 |
| 原生 _AGVLaunch | 清理失败返回 display cleanup failed; destroy before launching again | 不把失效场景当成新场景成功，不隐式杀目标恢复 |
| 原生 _AGVLaunch | launch token、deadline、取消旧事务 | 增加 10 秒事务截止；超时取消事务，迟到完成不再安装场景 |
| 原生 _AGVLaunch | 既有目标的一条路径调用 kill(pid,9)，再等进程退出 | 不作为默认接管实现；示例默认关闭 ForceStop |
| core/uiacc_ax_snapshot.inc | 同一 PID 包装 AXUIElement，5039 快照，服务失败重试 | 已参考接入；保留源身份复核 |
| core/uiacc_axcore.inc | mobile helper、初始化互斥、冷却、超时回收 | 用自有可执行文件实现；不运行原版 helper |
| core/uiacc_ios.go | 按 displayId 共享采集器、引用计数、错误清缓存 | 保留；另加失败退避、复用计时器和日志限流 |
| core/uiacc_ax_ios.m | 一次快照本地遍历；保留节点句柄；Release 清理本屏句柄 | v3 仍主要使用快照坐标点击；未声称完整复用其原生节点动作层 |

原生宿主 SHA-256：4013E2C58CD4CDA27CA84A810A99BED333B79A206C5B46CD291A7EF7F26F1BE7。
_AGVLaunch 地址 0x10001ddd8；0x10001e3e8 传 PID，0x10001e3ec 传信号 9，0x10001e3f0 调用 _kill；0x10001e4a0 调用 _AGVWaitProcessExit。
重复占用错误字符串位于调用链 0x10001e038；状态清理错误位于 0x10001de6c。

## 本轮真机记录

设备 iPhone12,1 / iOS 16.5.1。设备自身时间与电脑不一致，记录使用 PID、context 和测试顺序关联。

1. 未强停目标的冷启动实验：抖音 PID 24072，context 263366691；实际截图有视频，初次取得 195 个节点，连续三次 LaunchApp 的 PID、context、generation 1 相同。
2. 后续重新查节点出现空结果，原始 AX 属性查询返回 -25215；初始化 helper 为 0。不能将第 1 项的单次成功当成稳定通过。
3. 主屏先打开抖音：PID 24160；副屏连接后 PID 保留，但 context 一直为 0。下一轮同一路径仍为 PID 24160，没有通过强停解决；没有拿到副屏画面。
4. 原实现会回退到预览 UIView 树并返回 3 个容器节点。已禁止此回退；外部场景无有效来源时应报未就绪，不应显示容器节点为 App 节点。
5. 计算器回归 PID 24349：旧进程存在、context 为 0，未取得画面和有效节点，节点点击未执行。测试空预览已停止，目标进程未被本轮主动强停。

## 仍然缺少的实现

- 从 SpringBoard 取得原有场景的控制权、在不重启进程的情况下迁移原页面，以及离开副屏时恢复所有权。
- 独立渲染来源与 AX 场景的精确绑定；仅 PID 相同不足以证明多场景节点属于副屏。
- AX 查询在多次创建/释放、亮屏及前后台变化后的稳定性。

当前创建新 UUID 场景与接管原有场景不同。不能只把 SIGKILL 去掉，就把新场景黑屏称为已支持接管。

补充 ABI 对照资料：[FrontBoard 运行时头文件](https://github.com/nst/iOS-Runtime-Headers/blob/master/PrivateFrameworks/FrontBoard.framework/FBSceneManager.h)、[FrontBoardAppLauncher](https://github.com/khanhduytran0/FrontBoardAppLauncher)。这些资料支持理解场景创建与呈现，不是任意原场景无重启迁移已经可用的证据。
