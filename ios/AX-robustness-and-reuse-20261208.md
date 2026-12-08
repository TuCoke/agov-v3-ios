# AX 稳定性、性能与副屏复用

## AutoGo 2.0.9 的实际逻辑

对照本机更新包中的 Go/Objective-C 源码及重新提取的原生宿主：

| 项目 | AutoGo 的已有处理 | v3 本次处理 |
| --- | --- | --- |
| 节点采集 | 按 displayId 共享采集器、引用计数、后台缓存 | 保留，无公开 API 变化 |
| AX 查询 | 从副屏元数据取得 PID，串行查询，前后复核来源 | 已接入 PID 路径并保留 bundle 校验 |
| 服务初始化 | mobile helper，限制等待，合并初始化请求 | 使用我们自己的可执行文件子进程，不运行 AutoGo 二进制 |
| 失败恢复 | 再读一次、合并恢复、短时间重试，失败清缓存 | 保留，并加入跨屏恢复冷却，避免多个失败屏轮流恢复 |
| 扫描频率 | 成功/失败均约 100ms 等待 | 成功维持 100ms；失败等待 200/400/800/1600ms，最多 2s，成功立即恢复正常周期 |
| 定时器与日志 | 每轮 time.After，按错误次数输出 | 每个采集器复用定时器；重复错误按时间限流，恢复成功输出一次 |
| 重复 LaunchApp | 存在活动状态与重复目标的检查 | 同一副屏复用有效/待连接来源，不重建场景、不重置节点代次 |
| 其他副屏已占用同一 App | 宿主可返回 application is already active or launching on display | v3 明确拒绝重复创建，不抢其他副屏，不隐藏重启 |

## 不能误称为免重启接管

最新 2.0.9 宿主 `agoverlayd` SHA-256：`4013E2C58CD4CDA27CA84A810A99BED333B79A206C5B46CD291A7EF7F26F1BE7`。

其 `_AGVLaunch` 的既有目标进程路径中，`0x10001e3e8` 传入目标 PID，`0x10001e3ec` 传入信号 9，`0x10001e3f0` 调用导入的 `_kill`，随后 `0x10001e4a0` 调用 `_AGVWaitProcessExit`。因此不能以该发布版为依据承诺任意已打开 App 均无重启接管。

证据位于忽略的 `out/ios/black-screen-live-20261208/autogo209-termination.txt` 和 `autogo209-launch.txt`。只分析该二进制，实际运行仍使用 v3 自有源码。

本次修的是同一宿主、同一 displayId 上已打开 App 的重复调用复用。已有来源没有 render context 且已非 pending 时明确报错，不重启目标掩盖失败。跨 IDE 脚本进程复用宿主、接管 SpringBoard 已打开的任意 App，仍是独立缺口，不能据此标为完成。

## 验证边界

AX 退避策略的 Windows 单元测试通过；包含长错误序列的请求频率上界及恢复正常周期检查。原生代码和重复启动另行编译、真机验收，不能把策略单元测试当成 AX 真机通过。

此前读到 196 个节点只证明一次亮屏采集成功，并非多次运行和息屏情况下的稳定性证明。

## 本次验收与保留缺口

- 真机同一 Vdisplay 连续调用 LaunchApp 三次，返回成功，PID 23846、context 2957281596、generation 1 保持不变。只证明同一宿主、同一副屏的复用。
- connectBundle 对已有 RunningBoard PID 直接连接，不再提交启动事务；失败不自动杀进程重试。此路径仍会创建本宿主管理的场景，不能当成迁移 SpringBoard 原有场景的证明。
- IDE 示例 restartTargetBeforePreview 默认改为 false；冷启动必须显式开启。
- frontboard_scene.m、display_host.m 使用 iOS arm64 工具链静态语法检查通过；axpoll 和 vdisplayhost Go 单元测试通过。
- 最新节点验收仍失败：PID 23846 无 AX snapshot，初始化 helper 返回 0。初始化成功不等于节点可用；退避只减少失败时的消耗，并没有解决此权限/快照故障。
- 主屏现有页面迁移、跨脚本进程继续持有原副屏仍未通过验收。当前预览保留运行；未因本次修改重启目标 App。
