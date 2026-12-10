# v4 iOS：IDEA 手动运行

更新日期：2026-12-10。本次没有编译、部署或运行 iOS 测试程序，也没有操作手机。

## 当前绑定

- 实现源码：`C:/Users/hb/Documents/Codex/agent-cgo-v4/ios/sdk`，配置时基于 `bcad904`。
- 项目 `sdk/`：从 v4 的 `ios/ide-sdk` 同步的公开补全声明；不含原生实现。`go.mod` 保持 `replace gomaton.dev/sdk => ./sdk`。
- 编译运行 CLI：`C:/Users/hb/Documents/Codex/agent-cgo-v4/out/agov-v4.exe`，由 v4 的 Go 源码构建。
- `.openidea/run.toml` 的运行、停止、连接、上传、编译、打包和更新 SDK 均绑定这个 CLI。`autogo.local.json` 的 `SDKRoot` 指向 v4。
- CLI 内部仍使用历史环境变量名 `AGOV_V3_ROOT`，配置值已经是 v4；不是回退到 v3。
- iOS 工具链使用 `D:/Program Files/OpenIDEA`；Go 编译器和 Go USB 工具使用现有便携版中的工具。

这次绑定范围是当前项目。其他旧项目和便携版内置模板没有自动切换；在其他电脑使用时需要调整上述路径。

## 点击运行

1. IDEA 打开本目录，保持 iPhone 解锁亮屏。已有连接可继续使用；若连接失效，先选择「iOS · 连接 iPhone」。
2. 选择「iOS · 在 iPhone 上运行」，由你们点击运行。不要用普通 Go 主机运行配置执行补全空壳。
3. 脚本先记录 15 秒基线，再按 `targets.go` 启动应用。当前启用计算器、时钟、抖音、小红书、红果，单个 `enabled` 改为 `false` 可关闭目标。
4. 五屏按两列三行靠右布局，标题显示名称、displayId 和源分辨率。缺失或匹配不唯一的 App 不猜包名；启动失败会释放本次对应副屏。
5. 原生 SDK 首次启动副屏可能结束目标旧进程再建立场景，会中断这些 App 的当前页面。成功会话复用；测试脚本不另行强停，也不反复自动重试。
6. 你们手动检查画面、点击、滑动、放大还原和主屏隔离。本例不自动注入，也不把触摸回调或取得像素当成点击成功。
7. 预览没有退出倒计时。结束时点 IDEA 停止按钮，由同一个 v4 CLI 执行 `ios stop`；正常退出清理本次副屏。

手机已安装宿主的版本本次没有查询。若需要更新宿主侧实现，仍需安装相应 v4 IPA，单独更新补全 SDK 无法更新手机上的宿主。

## 性能报告

- 预热 30 秒后每 5 秒记录宿主与成功启动 App 的进程 CPU、RSS、宿主 Go 堆和 GC、亮屏解锁状态以及温控等级。
- CPU 为累计进程时间差除以真实间隔，100% 代表一个逻辑核；汇总平均值按时间加权。无权限、找不到进程和首个样本不伪装为 0%。PID 变化单独记录。
- 每 30 秒额外读取每屏 64×64 ROI，记录延迟及失败数。这是采集探针，会有额外开销，不能当成原生预览 FPS。
- 每 60 秒和正常停止输出汇总。没有有效 CPU 样本标记 `INSUFFICIENT_DATA`；部分副屏成功标记 `PARTIAL`。
- 手机脚本工作目录 `test-output/<时间>/performance.jsonl` 保存原始采样、目标映射和汇总，Windows IDEA 控制台同步显示摘要。文件不自动出现在 Windows 本地；强制杀进程可能没有最后汇总。
- 长时间运行内存中的汇总保留最近有限窗口，JSONL 保留全部记录。不是整机功耗或温度测量，不自动宣称性能提升百分比。

建议使用相同页面、亮度、网络、充电条件连续观察 15 分钟。视频播放和交互会影响目标 App CPU，不能全部归因为副屏开销。

## 测试文件

- `main.go`：副屏创建、预览、布局、停止清理与统计入口。
- `targets.go`：启用目标、Bundle ID、应用匹配及 PID 定位。
- `performance.go`：采样、分阶段记录及汇总。
- `perf_native_ios.go` / `perf_native_ios.m`：本测试自己的进程采样探针，不增加 SDK 公开接口。
- `sdk_checks.go` / `acceptance.go`：保留的单独 SDK 检查，本轮没有在 main 中启用。

## 本次准备检查

25 个补全文件逐一与 v4 源目录哈希核对一致，Go 文件通过 gofmt 语法解析。v4 Go CLI 已在 Windows 构建；未执行 iOS 项目的编译、链接或真机测试，不代表这些测试已通过。

五个 iOS 原生静态库沿用现有源码构建缓存：已比较 v3/v4 对应源码、头文件和脚本 Git 输入一致，并核对复制后 SHA256。记录在 `agent-cgo-v4/out/ios/native-cache-provenance.json`。不代表本次重新编译了这些库。暂不要删除 `v4/out/agov-v4.exe` 及 `v4/out/ios`，当前配置依赖它们。
