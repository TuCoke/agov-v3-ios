# AutoGo 2.0.9 iOS 副屏启动复核

日期：2026-12-09。本次只分析本地文件，没有运行原版或自有手机程序，没有重启目标App。

## 样本身份

- 更新包：`D:/work/AutoGo_2.0.9_更新包_Windows/files/autogo/bin/autogo.exe`。
- EXE SHA256：`7254e13f61f41035be735263aa6c554e7776f200f6b0c7d3140fd7c176ac8ed7`，与已归档的2.0.9提取清单一致。
- 内嵌原生宿主：`out/autogo209-native-review/extracted/archive-03/platforms/ios/shell/AutoGoRunner.app/agoverlayd`。
- 宿主 SHA256：`4013e2c58cd4cda27ca84a810a99bed333b79a206c5b46cd291a7ef7f26f1be7`。
- 该文件与旧2.0.4样本哈希不同；以下地址专指上述2.0.9内嵌样本。

## 已确认的启动路径

公开Go层 `AppLaunch(bundle, displayId)` 调用 `vdisplayLaunch`，向宿主发送 `launch` 和两个ID，本身没有无重启场景迁移算法。

原生 `_AGVLaunch` 位于 `0x10001ddd8`。ARM64反汇编及Mach-O导入桩解析显示：

| 地址 | 指令/调用 | 含义 |
| --- | --- | --- |
| 0x10001e310 | identityForEmbeddedApplicationIdentifier: | 按目标Bundle取得进程身份 |
| 0x10001e35c | handleForPredicate:error: | 取得对应进程句柄 |
| 0x10001e384 | pid | PID保存到X28 |
| 0x10001e3cc～0x10001e3e4 | getpid及比较分支 | 排除PID 1、宿主自身，对不存在进程跳过结束步骤 |
| 0x10001e3e8 | MOV X0, X28 | 第一个参数为目标PID |
| 0x10001e3ec | MOV W1, #9 | 第二个参数为SIGKILL |
| 0x10001e3f0 | BL 0x10002479c (_kill) | 结束已运行目标；非ESRCH错误进入失败分支 |
| 0x10001e4a0 | BL _AGVWaitProcessExit | 异步等待旧进程结束 |
| 0x100021b74 | kill(pid,0) | 等待函数检查存活；这里不是再次结束进程 |
| 0x1000220bc | startForBundle:context: | 后续启动初始化服务 |
| 0x10002320c | createSceneWithDefinition:initialParameters: | 创建目标场景 |
| 0x1000233e8 | presentationView | 获取展示视图 |
| 0x10002384c | _AGVFindRemoteContext | 创建场景完成回调继续查找远程上下文 |

还能看到 `setLaunchToken:`、`setLaunchDeadline:`、`_AGVLaunchIsCurrent`、`_AGVFailLaunch` 和 `_AGVCancelTransaction`。说明其异步启动有代次/取消/截止时间检查；本次不将未完整恢复的枚举与时间常量冒称为已还原源码。

结论：这个2.0.9样本中，走到该新启动路径且目标已有有效PID时，会结束旧进程再走初始化和场景创建。它不是保持原PID/当前页面的无重启接管证明。已有副屏会话、重复请求和其他分支应分别看待，不能把它概括为每次任何调用都无条件重启。

## 与当前失败的对应

用户日志中PID=48240，v3选择 `connecting existing process ... without relaunch`。
当前 `frontboard_scene.m` 的该分支为现有进程生成新的sceneID，没有走冷启动进程的初始化服务环境。
展示容器已挂载，但 `contextId=0`，最终15秒等待超时。日志不足以区分客户端没有提交新场景和上下文层级未被识别。

因此不能把此失败简单归因于内存不足、性能优化或超时太短。
应区分两种目标：

1. 对齐上述AutoGo新启动路径：显式选择冷启动，等待旧PID退出、初始化服务、创建场景、验证真实context，失败回滚并返回可读错误。
2. 保留原App页面无重启迁移：这是额外的已有场景枚举、权限、所有权及展示迁移工作，不能拿上述路径当作已实现证据。

本次没有改变v3生产代码、示例启动策略或公开API，也没有执行手机测试。
完整本地审计输出：`out/autogo209-launch-check/launch-arm64.txt`；该目录为忽略的分析产物。

## 后续实施（同日）

用户随后明确要求对齐这条路径，v3已修改：

- `runtime/app/frontboard_scene.m`：预检ABI和几何信息后结束旧目标，异步最多3秒等待退出，再启动初始化服务和进程事务；10秒内没有真实context则失败清理。弱引用与断开标记阻止取消后的回调继续启动。
- 新启动保留原有场景创建几何、远程展示和displayId输入链路；不会把空展示容器当成功。
- 同屏成功会话及进行中事务继续复用，不重复结束进程。失败事务仅在下一次显式LaunchApp时重新创建；没有自动重启循环。
- 错误带启动阶段、旧PID、是否已结束旧进程；SDK删除不再准确的“target was not restarted”固定后缀。
- IDE本地示例继续绑定v3源码，移除脚本层提前ForceStop，避免双重实现。保留用户当前只启用抖音的targets配置。

检查：宿主两份Objective-C修改通过ARM64 iOS语法检查（不输出目标文件），相关Go状态/超时测试通过。未构建手机程序、未部署、未操作或重启真机App；实际抖音出画面仍由用户在IDEA执行验收。

## 用户冷启动复测：初始化未连接

用户随后提供的日志确认旧PID 48240已结束、新PID 48537创建，但初始化端点requests=0、clientPID=0，context仍为0。因此“结束旧进程”本身没有解决全部问题。

继续反汇编核对得到：

- `_AGVFindRemoteContext` 在0x1000153ec对CALayerHost执行valueForKey:，key为contextId；随后递归sublayers。v3此前仅在respondsToSelector(contextId)成立时调用getter，现对齐为KVC优先、getter回退，仅在对应远程图层查找，不把主屏context作回退。
- UI初始化监听器在0x100009b60和0x100009b84分别KVC读取endpoint、_endpoint，v3现按同样方式获取。
- 初始化环境key APPLICATION_SUPPORT_SERVICE_MACH_NAME、进程setEnvironment:及动态域Services结构经核对相同，没有据此猜测改名。特别是0x100038060的导入符号为___NSDictionary0__，服务值是空字典，不是布尔true。
- 原版字符串0x10003c0a0为launch timed out after 15 seconds。原生等待改为15秒；客户端20秒覆盖3秒旧进程退出、15秒初始化及传输余量，不将延长时间当作已经修好的证据。

本轮增加：执行上下文使用原版类型化setter并核对环境readback、provider异常处理与返回PID；Mach端点在宿主自身bootstrap中的lookup验证；连接尝试与拒绝计数。能区分provider未执行、环境未保存、无连接、连接被拒绝和已初始化仍无context。宿主可lookup不等于目标进程已有lookup权限。

三个原生文件ARM64 iOS语法检查、相关Go测试通过。仍未构建/部署手机程序，也未在真机证明出画面。本轮修正具体实现差异和诊断缺口，根因不能在没有下一次实际观测时冒称完全确定。
