# 跨 App 同步采集缓冲复用

本轮修改 `runtime/app/display_host.m`。不修改公开 API、displayId 或输入路由。

每块副屏保存一个仅用于同步复制的 IOSurface。相同尺寸、generation 和 UIView 身份才可复用；换源立即释放，销毁随副屏对象释放。每屏保留容量限制为16MiB，超出容量仍走原来的一次性分配。

复用前通过 IOSurfaceLock/Unlock 清空底层存储，避免失败时沿用上次画面。缺少锁定接口或锁定失败时使用一次性表面回退。仍沿用原来的 CARenderServerRenderLayerWithTransform → UICreateCGImageFromIOSurface → CGContextDrawImage 链路，未改变私有合成器 ABI。

所有调用限制在宿主主线程，临时 UIImage/CGImage 由局部 autoreleasepool 在同步复制完成后释放。该表面不会作为返回给预览的 UIImage 或编码的异步输入：预览仍用独立图像，编码仍读拥有独立存储的 BGRA 缓冲。因此无需猜测下游消费者何时释放共享像素。

这是减少 IOSurface 反复创建的优化，不是零复制，也不是截图缓存。仍然每次重新合成；未实现多个消费者合并采集或副屏原生帧直接进编码池。这两项需要另外实现异步帧持有和新鲜度协议，不能把这里的可变表面直接分发出去。

编译及验证记录保存在忽略目录 `out/performance/20261209-ios-batch/secondary-surface-check.log`、`surface-calculator.log`。本地副屏 RGBA/BGRA 三尺寸透明图层回归及四方向编码池检查通过；跨 App 最终结果以计算器日志为准。没有取得本轮跨 App 前后性能数据前，不宣称 CPU 或帧率提升数值。前轮本地 UIKit 的12.8%数据不代表本轮效果。

最终源码已交叉编译并部署；计算器回归在发送任何 App 操作前检查到锁屏，返回 `unlock the device normally before this test`，没有重启应用。因此跨 App 的表面复用仍待解锁后验收，不能记为真机通过。工作区修改尚未提交。

## 解锁后复测

随后解锁并重新运行。首次因计算器已经运行且默认禁止重启而退出；依据此前“仅计算器/抖音允许多轮调试”的授权，本次仅临时开启计算器重启测试开关，执行结束已还原示例源码。

`surface-calculator-authorized.log` 记录三轮全部通过：每轮27个节点，节点点击、displayId坐标点击和滑动得到 `0 → 7 → 78 → 7`；预览放大还原后源分辨率828×1792；重复LaunchApp没有改变测试期间PID44907；释放一个节点采集器没有影响同屏其他采集器，全部释放后旧节点不可继续操作。主屏所选对照区域像素不变（不代表检测过整屏所有时刻）。

截图 `calculator-secondary.png` 人工核对显示正常计算器、结果7，无套娃或整屏黑帧。`calculator-primary.png` 显示主屏上的计算器预览。回归结束已隐藏预览、销毁测试副屏。

因此此次跨App操作与截图功能回归通过；尚未做缓冲命中次数统计、跨App前后CPU对照或长期多屏压力测试，不能据此量化表面复用的性能收益。

## 连续采集补测

`surface-calculator-stress.log`：再次执行三轮节点点击、坐标点击、滑动、预览放大还原和PID复用，均通过。新增 `examples/calculator-vdisplay-regression/capture_stress.go`，在静态结果7页面连续取120帧，每帧间隔至少20ms，验证所有帧828×1792、SHA256像素相同，且保留的第一张截图未被后续采集覆盖。通过，采集循环总耗时8.345秒（包含等待、校验与末尾GC，不是纯采集耗时或视频帧率）。主屏所选区域仍不变。

本轮Go总分配1371.29MiB、GC62次。GC后堆从11.57MiB到17.24MiB；测量结束有意额外保留了一张828×1792×4的截图，约5.66MiB，不能把这一个样本的增长当作泄漏，也不能据此排除原生泄漏或长期增长。未测原生RSS、IOSurface命中次数或同负载旧版CPU，因此不作这些结论。

结论：当前跨App计算器的功能和短时连续采集回归通过；公开截图仍有原始帧和调用方副本造成的分配压力，尚不能宣布性能优化完成。多屏长测、原生内存、共享采集和直接编码仍需继续验证/实现。本轮结束隐藏预览并销毁测试副屏，测试用的计算器重启开关已恢复false。
