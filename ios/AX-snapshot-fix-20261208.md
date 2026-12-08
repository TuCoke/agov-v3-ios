# iOS 副屏 AX 采集兼容修复与计算器验收

## 定位结果

画面和 AX 是不同通道。FrontBoard 已提供非零 contextId、有真实像素，不代表 AX 快照请求也已完成；`helperStatus=0` 只表示 mobile 初始化辅助进程成功退出。

本次对照本机 AutoGo 2.0.9 更新包中可读取的源码，确认并修正了两处差异：

1. **节点树被提前剪断。** 原版 `ax_row_from_attrs` 将空/非法边界归零，保留结构节点并继续遍历子节点。v3 曾对空边界或屏外父节点直接返回 nil，`aguiRows` 因而跳过全部后代。现已保留结构，`visible` 单独表示该节点是否位于屏内，子节点仍按自己的边界计算。
2. **私有消息等待策略被额外覆盖。** 原版快照路径没有调用 `AXUIElementSetMessagingTimeout`。v3 添加的短消息超时覆盖在本机出现连续 `-25216`：一次查询耗时约 2 秒，后续约 4 秒，等待 30 秒仍无法读取。移除这项覆盖、使用框架默认消息策略后，能连续读取有效快照。文本编辑器路径也取消同类额外覆盖，仍保留来源校验、串行后台队列及未确认不重发。

没有把主屏节点充当副屏结果，没有放宽 PID、bundle、scene、context、generation 校验，没有增加公开 Go API。没有以 `uid=0` 或辅助进程成功作为 AX 已可用的判断。

对失败轮次还做了同进程对照：同一个 PID 和 context 可以取得原始 AX 快照，窗口 context 与来源一致，说明不能一概归因为手机未 root、没有画面或抓错屏。`uiApplicationForContext:` 的独立探测并未稳定改善结果，没有将其加入正式取节点路径。

## 原版参考与源码位置

原版参考来自本机 `out/autogo209-native-review/extracted/archive-03/AutoGo/core/`：

- `uiacc_ax_ios.m`：SHA-256 `09D1B1170F6CF06883E9BB903F82ECB3C3D30AA054CBEEEFC50315546E0FDABC`。
- `uiacc_ax_snapshot.inc`：SHA-256 `6469436058CDC103F94EC440B5B3824F9BC07ED41E363E75D6BC8BF286482327`。

正式实现仍维护在本项目：

- `sdk/uiacc/axcore.m`：结构节点和几何转换。
- `sdk/uiacc/ax_snapshot.inc`：AX 消息和恢复路径，采用系统默认消息等待策略。
- `sdk/uiacc/uiacc_actions.h`：已有原生节点注册与动作；本次只补充可选的行数诊断。
- `runtime/app/text_input.m`：同一显示来源的编辑器查找和一次性文字发送。

`AGOV_AX_TRACE=1` 可在自己的脚本中临时开启采集耗时、PID 和行数日志，默认关闭，不记录节点文字。该诊断不会自动点击或重复执行动作。

## 真机结果

iPhone12,1，iOS 16.5.1；直接使用更新后的便携版 CLI 和 `platform/ios` 运行源码编译，没有使用 AutoGo 编译器或其原生二进制。

按用户要求，最终目标换为系统计算器，停止使用抖音验收。以下结果是计算器通过，不扩展为所有第三方 App 兼容性已通过。

| 检查 | 结果 |
| --- | --- |
| 真实解析器回归：空父节点、屏外父节点、非法父节点 | 三项通过；有效子节点、parentIndex、childCount、visible 和像素坐标均正确 |
| 原生文字路由边界检查 | 11 项通过，routing-failures=0；使用两个假 AX 编辑器 |
| 真机键盘 | UIKit 键盘显示，系统 digitizer 点按 Q，编辑框实际收到 Q |
| 计算器完整验收两次 | 两次均通过；第一次为完整编译运行，第二次重放同一产物 |
| 每次三轮采集与输入 | 六轮均读取 27 个节点，实际结果 `0 → 7 → 78 → 7` |
| 原生节点动作 | 清除、数字 7 按句柄执行并验证真实结果 |
| 按 displayId 输入 | 数字 8 的坐标点击、横向滑动删除一位均验证真实结果 |
| 节点租约 | 释放一份不影响另一份；全部释放后旧节点不能再执行 |
| 放大/还原与已有副屏复用 | 每轮通过，源分辨率 828×1792，单次运行中 PID 和 displayId 不变 |
| 主屏 | 预览外静态采样区域一致，主屏截图显示桌面及计算器浮窗 |

第一份完整成功日志的 21 次 AX 采集耗时为 24–59 ms，平均约 32 ms；这是本机计算器样本，不是性能承诺。验证的 PID 分别为 30664、30694。

最初主屏采样选在动态时钟图标附近，精确像素比较失败。现已换到预览外、避开时钟的静态区域；比较失败仍会输出前后小图及整屏，不会通过放宽像素相等条件掩盖变化。

抖音测试中确实出现过应用自己的“连续异常提示”和“优化程序”弹窗，不能将“未找到搜索框”一律解释成 SDK 没节点。本次没有点击“优化程序”或清理该 App 数据。两个初始化实验未改善结果，已撤回。

## 复现及证据

- `examples/calculator-vdisplay-regression`：仅使用公开 SDK。重新启动计算器前必须明确开启该例子的 `restartCalculator`；默认关闭。`holdPreview` 可以保留浮窗，供手动操作。
- `examples/native-text-input-tests/ax_structure_probe.m`：将真正的解析实现作为独立测试单元编译并重命名其 C 导出；不是另写一个相似解析器。不会替换正式 SDK 的 AX 注册表。
- 本机 `out/ios/calculator-regression-20261208/calculator-3.log`、`calculator-4.log`：两次完整成功日志和最终截图编码。
- 本机 `out/ios/keyboard-acceptance-20261208/native-parser-keyboard-final.log`：解析器、文字路由和实际键盘触摸结果。

原始会话凭据、编译产物和大量失败轮次日志不入库。最终运行资源与 canonical 源码逐文件核对哈希后同步便携版，项目里的 `sdk` 继续保持公开声明。
