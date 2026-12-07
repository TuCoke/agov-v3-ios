# Android images / ImGui 性能改造

本轮只改 Android，维护源码仍在 `android/sdk`、`android/java`、`android/native`。IDE 对外补全壳与既有方法签名未改；iOS 未改、未操作连接的手机。

参考为本机 AutoGo 2.0.9 内嵌 SDK 的 `core/screen_frame_android.go`、`screen_frame_store.h`、`resource/image_cache.go` 与 images 匹配实现。JNI 的类名、启动过程与会话所有权按本项目桥接方式适配；不是直接使用 AutoGo 已编译的 DEX/SO。ImGui 绘制数据比较是我们自己的实现，没有声称拿到了参考库中未公开的渲染循环源码。

## 图像取帧

- `java/com/autogov/utils/NativeFrames.java`：ImageReader 通知只发布最新 Image 的所有权，不在每个通知里生成整帧 byte[]。主屏复用现有 DisplayMirror 兼容层，尺寸/旋转变化重建；没有读取请求超过 2 秒时停止主屏镜像采集，后续读取重新建立。
- `sdk/internal/bridge/native_frames_android.c`：按 displayId 分到 16 个锁桶，持有 JNI 全局引用与单调帧序号。新帧替换时关闭旧 Image；读者复制期间不会被关闭。直接 ByteBuffer 按实际 position、rowStride、pixelStride 拷贝；非直接缓冲保留回退。
- 原生拉帧区分“未准备/失败”“新帧”“未变化”“需要匹配尺寸的缓冲”。序号没变时不再复制像素。主屏不正常的透明帧拒绝进入缓存；同一坏帧不重复复制，连续三个坏帧后释放镜像并冷却两秒，期间走既有截图回退。
- 副屏只允许当前脚本拥有的 displayId，销毁释放原生 Image 与 Go 源注册；帧回退走原有对应副屏桥，不能改读主屏。
- `sdk/internal/frame/image_cache.go`：每个源独立 15ms 缓存与内部双缓冲。读者在租约内完成操作；内部数组不向脚本暴露，因此可以安全轮换。输入后通过原子代次失效，触摸不等待截图锁；采集/读取期间源被替换或失效的结果不会对外返回。
- 公开截图、Vdisplay.Capture 和回调仍得到独立图片。区域截图只在最后一步复制请求区域；原生新帧当前仍是整帧拉取，没有声称硬件只采集 ROI。
- RGB 与灰度从同一个 NRGBA 帧源获取；RGB 额外绑定源版本，源更新立即转换，源不变不重复转换。原始 RGBA 兼容回退保留，不递归调用新缓存。

## 找色、找图、资源

- Pixel、CmpColor、绝对多点比色直接采样同代 NRGBA；不先生成整屏 RGB。
- FindColor、CountColor、GetColorCountInRegion、相对多点找色及找全部使用 `color.c/kit_scan_rgba` 直接扫描带行间距的 NRGBA；保留原 C 算法的容差、方向和坐标。FindColorFromImage 也不再先转换整张图片。
- `resource/image_cache.go` 参考原版首次解码缓存：别名共享同一个 once，失败缓存 nil，替换资源包整体换代。内部模板只读，资源找图直接交给 decoded matcher，避免每次重新解码 PNG/BMP。普通可变字节模板仍每次解码，避免错误缓存调用方修改过的数据。
- 解码前先检查尺寸；单张解码像素最多 32MiB，一个资源快照累计最多 256MiB。预算用原子预留，解码失败归还。
- DFT 匹配内核、数值计算和相似度规则保持原样；增加进程内匹配预算，按 GOMAXPROCS 同时最多 1～2 个任务，在分数平面分配前获取配额。每个内核自己的最多 4 个工作线程不变。这不是整个手机、多个脚本进程共享的全局线程上限。

## ImGui

- `internal/pixelbuffer` 检查像素布局，紧凑 NRGBA 直接同步上传；子图或带行间距图片按行整理。OpenGL 上传保留并恢复绑定、UNPACK_ALIGNMENT、UNPACK_ROW_LENGTH。没有改变 Texture 的创建/删除所有权，也没有跨调用方共享纹理 ID。
- `native/imgui/render.cpp` 保存精确的顶点、索引、裁剪、纹理及命令数据；几何和纹理代次均未变化时跳过 GPU 重绘。比较数据有 2MiB 上限，超出则正常绘制，不缓存命中；不用哈希判断画面相等。
- 字体纹理创建/更新/销毁会推进纹理代次。自定义绘制回调和未知外部纹理保守地强制刷新。窗口 Surface 未重绘时也不反复交换缓冲，避免显示未绘制的后台缓冲。
- 新增内部原生 frame-version 符号。宿主路径在画面版本未变化时直接跳过 glReadPixels、图像分配和传输；旧原生库缺少该可选符号时保留原路径。
- 用户绘制回调、动画与输入处理频率保持现有行为。公开 ReadFrame 被显式调用时仍独立读回。变化画面的宿主传输仍需读回，不是整个宿主协议都变成 Surface 直出。
- 副屏预览继续走现有系统显示镜像，没有改回截图后上传纹理的路径。

## 验证

| 项目 | 结果 |
| --- | --- |
| 资源首次解码、别名、并发与资源换代 | 主机单元测试通过 |
| 原生序号未变化、双缓冲轮换、失效/替换拒绝发布 | 主机状态机测试通过 |
| ROI 快照行间距、独立像素所有权、新帧覆盖时间缓存 | 主机单元测试通过 |
| 紧凑纹理借用与子图整理、匹配任务预算 | 主机单元测试通过 |
| 上述 Go 包 go vet | 通过 |
| RGBA 找色与原 RGB C 算法 | Windows 实际 C DLL，800 组布局/方向案例通过；首点、计数、相对多点输出一致 |
| Android ARM64/API28 整个 SDK | 编译通过 |
| ARMv7/API28、x86_64/API28 bridge/images/imgui 源码包 | 交叉编译通过；不等于对应启动器或真机验收 |
| Java 全部桥源码、D8 | 编译通过；完整 CLI 构建再次验证 |
| 自有 ImGui 原生库 | 从源码编译并完成 no-undefined 链接；新 frame-version 符号存在 |
| ARM64 Go CLI 验收项目 | 完整启动器、Go 共享库及依赖链接通过；未部署运行 |

源码包交叉构建与完整 ARM64 启动器验证是两种范围；不据此声称其他 ROM、Android 17 或 GPU 驱动已实测。缓存增加了每屏常驻缓冲，减少的是重复分配/复制，不能直接宣称所有场景内存都降低。CPU、温度、延迟、画面正确性与 GPU 缓存行为还需后续真机对比；本轮没有操作 Android 或 iOS 手机。

## 可复现检查

Windows 在仓库根目录执行（NDK 路径替换成本机的）：

```powershell
go run tools/validation/color_windows.go "D:/Program Files/OpenIDEA/android/ndk-r27c"
```

该 Go 工具自行调用 NDK clang/lld，生成临时 Windows C DLL 并运行新旧算法对比；不依赖 Python，也不连接手机。Go 单元检查在 `android/sdk` 执行：

```text
go test ./resource ./internal/frame ./internal/pixelbuffer ./internal/matchwork ./internal/inputdevice
go vet ./resource ./internal/frame ./internal/pixelbuffer ./internal/matchwork ./internal/inputdevice
```

本机完整静态验收产物：`out/images-validation/project/build/arm64-v8a/project`；原生渲染库：`out/images-validation/native/arm64-v8a/libagov_script_imgui.so`。它们是忽略的本机构建产物，不作为参考闭源库提交。便携目录同步维护源码及自有构建的渲染库，旧 ZIP 未重打包。
