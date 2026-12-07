# Android 输入与图色性能接入记录

后续 images/ImGui 与统一帧缓存改造见 [IMAGES-IMGUI-PERFORMANCE-20261208.md](IMAGES-IMGUI-PERFORMANCE-20261208.md)。下面保留 uinput 这一批的实现和验证范围。

源码维护位置为本仓库 `android/sdk` 与 `android/java`。IDE 项目里的 SDK 仍为补全壳；便携版中的运行 SDK 是构建分发副本。公开方法与返回值未新增或修改。

## 参考与实际改动

本次核对用户提供的 AutoGo 2.0.9：`D:/work/AutoGo_2.0.9_更新包_Windows/files/autogo/bin/autogo.exe`，SHA256 `7254e13f61f41035be735263aa6c554e7776f200f6b0c7d3140fd7c176ac8ed7`。

- `android/sdk/internal/inputdevice/touch.h` 直接复用内嵌运行 SDK 的 `AutoGo/core/touch.h`，SHA256 `f20dac1433ba56258f83cd759a167a31d19e495458010047b8ba23a059a201cf`。它不是已编译的 SO。原 `motion/touch.h` 与旧包装移除，避免创建两套设备。
- `android/java/com/autogo/server/Touch/TouchDisplayBridge.java` 依据发布 DEX 中同包同名类恢复；修复反编译器生成的不可编译异常分支，显示信息改由现有框架反射接口获取。保留 `InputManagerGlobal` / `InputManager` 和 `ByPort` / 旧方法名的兼容分支。
- `internal/inputdevice` 是本项目的共享适配层；motion、Vdisplay.Click/Swipe、默认预览触摸共用它。既有 Java 桥继续负责能力不足的设备，uinput 不会绕过系统授权。
- 输入设备在创建副屏时注册，早于返回 displayId 与启动/迁移 App；销毁先由 Java 处理任务和屏幕，再释放输入设备。注册失败会撤销关联，不在 App 启动后反复热插输入设备。
- 副屏必须核对唯一标识、viewport、几何与系统实际关联的 displayId。仅创建了 `/dev/uinput` 设备不算成功。不允许失败的副屏输入退到主屏。
- 多指按下、移动、抬起固定后端与旋转快照；失败不把同一次原生事件重放成 Java。桥会话代次约束映射查询与端口关联，旧副屏不能接到新会话。Java 会话结束/进程退出清理关联，内核关闭 FD 销毁设备。
- 自定义 `SetTouchCallback` 保持优先，由用户决定如何注入；未设置回调时使用默认路由。接管已有 App 的任务迁移逻辑不变。

## 兼容范围

| 条件 | 输入选择 |
| --- | --- |
| ARM64、Android 10/API29+，内核节点允许读写，主屏初始化成功 | 主屏 uinput |
| 同上，副屏唯一标识绑定与系统关联检查通过 | 对应 displayId 的 uinput |
| API28、ARM32、x86/x86_64、群控 ROM 标记、无节点、无权限、隐藏接口缺失、关联检查失败 | 既有框架输入 |
| iOS | 保留 IOHID / 对应 displayId 的原生输入，不使用 Linux uinput |

文件存在不代表可写，root 也不代表 SELinux 一定放行；失败日志会显示副屏编号及初始化错误码。Java 回退仍可能被 ROM 拒绝 `INJECT_EVENTS`，本次没有声称无授权设备也能输入。Android 17 与其他厂商 ROM 尚未真机验证。

需要确认实际选择时，可在脚本首次输入/创建副屏前设置 `AGOV_INPUT_DIAG=1`，日志会输出每个 displayId 的 uinput 初始化结果。没有新增对外 Go 方法，也不会自动执行 su。

## 已做的性能处理

1. 原生连续手势减少每次移动的 Java 桥往返；C 层批量提交一组 input_event，使用单调时钟调度，短写失败取消，不重放事件。
2. 每屏内部 RGB 缓存复用窗口为 15ms，按采集完成时间计时；频繁读取不会无限续期。同屏并发读取合并成一次采集与 RGB 转换，不同屏独立缓存。
3. SDK 输入及副屏修改后使缓存失效；采用原子代次，不让触摸等待截图锁。采集期间发生输入时，该旧帧不会进入缓存。
4. 失效/销毁/替换的副屏源不能发布缓存帧。缓存只读，不复用仍可能被调用者持有的数组；失败不返回过期画面。
5. 公开截图与截图回调保持原来的独立图像语义。此补丁没有把公开图像变成可变共享缓存，也没有改 H.264 码率或视频链路。

PC 的 1080×2400 RGB 微基准观察到缓存命中 0 B/op、0 allocs/op；新帧转换约分配 7.8MB。该数据只衡量这一转换路径，不能换算成手机的整体 CPU、温度、延迟或帧率改善。每屏缓存保留一帧 RGB，会增加有上限的常驻内存；五块 720×1280 RGB 约 13.2MiB，不含公开截图及调用方保留的旧帧。

## 验证记录

- Windows 主机：手势状态机、并发合帧、15ms 过期、旧读者不被覆盖、输入打断采集、销毁/替换拒绝发布、非法帧布局测试通过；`go vet` 通过。
- Android ARM64/API28 构建目标：整个 SDK 编译通过；运行时 uinput 最低版本仍为 API29。
- ARMv7/API28、x86_64/API28：输入后端交叉编译通过，运行时选择框架路径。构建通过不等于这些设备已实测。
- Java：全部桥源码 javac 编译及 D8 生成 DEX 通过，最低构建 API28。
- 便携版 Go CLI：包含 motion、vdisplay、images 的验收脚本完成 ARM64 启动器与 Go 共享库链接，未部署或运行。
- 直接用 `go test -c` 链接 Android frame 测试二进制尚不能通过：框架 JNI 依赖启动器导出的 `AGOVRun`。正常 CLI 会生成该入口并已完成链接；本次没有把这个独立测试二进制标成通过，也未用空实现掩盖。
- 主机 race 测试尚未执行成功：当前主机没有配套 C 编译器。普通并发测试不等于 race 检查。
- 本次 `adb devices -l` 没有安卓设备。尚未验证 2b93586 的实际后端、连续滑动、多指、主副屏隔离、五屏 CPU/温度/内存。不能标记为真机通过。
- iOS 用户暂时不能解锁手机，未继续执行依赖解锁的触摸、跨 App 接管或持续投屏测试；原有 IOHID 路径保持不变。

现有便携版目录已同步本次运行 SDK 与 Java 源码，IDE 补全壳没有 API 差异。便携分发中的旧 motion 包装为保留备份而标记 `ignore`，不会参与编译；维护源码内旧包装已移除。旧 ZIP 未重新打包。

真机复验应记录：UID/SELinux、系统 API/ROM、uinput 打开与关联结果、每屏触点、主屏是否移动，并在相同 App/分辨率/帧率条件下比较五屏进程 CPU、PSS、温度与采集频率。仅靠某次编译或某张截图不能确认这些结果。
