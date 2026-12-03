# AutoGo 2.0.4 iOS 发布参考

来源为 Windows 版 autogo.exe，SHA-256 为 670e06987f5d566a41cfb14c0efa5841f072ff7e166325f8a2a6a25005ce6433。sdk 和 resources 分别对应 EXE 内起点为 26970044 和 50306447 的 ZIP。两个归档分别包含 326 和 76 个普通文件。inventory.tsv 保存解包路径、字节数和 SHA-256。

## 虚拟屏调用路径

1. sdk/AutoGo/vdisplay/vdisplay.go 管理公开对象、预览尺寸和触摸回调。sdk/AutoGo/core/vdisplay.go 按 displayId 封装请求，处理取帧序号和连接代次。
2. sdk/AutoGo/core/core.m 进行 JSON 与 Foundation 类型转换，把控制请求交给 STKit，把两种回调接回 Go。sdk/AutoGo/core/STKit.h 记录了帧字节的生命周期、FIFO 容量和断连语义。
3. libSTKit.a 的 STKit.o 包含三个原生入口。recovered/STKit-vdisplay-arm64.txt 记录 ARM64 指令和外部重定位符号。两个 setter 的 ARC 语义恢复在 recovered/STKit-vdisplay-callbacks.inc，共用初始化和锁，分别复制并替换触摸和帧回调。该片段需要原生运行层提供共享状态。
4. sdk/shell/AutoGoRunner.app/agoverlayd 导出了 AGVDisplayHostPrepareConnections、AGVDisplayHostServeConnection、AGVDisplayHostAttach 和 AGVDisplayHostHitTest 等宿主函数。符号证据在 recovered/agoverlayd-vdisplay.symbols.txt。符号能定位宿主侧实现，具体调用顺序需进一步验证。

## 可维护范围

发布的 Go、Objective-C 桥接和头文件可直接阅读。STKit、宿主、PPOCR、YOLO、NCNN 和 OpenCV 等编译产物按原样保存。原始 STKit.m 未随这两个归档交付。当前只恢复了两个注册方法的可读逻辑，控制请求、宿主创建与投送、算法库的完整可构建源码仍待恢复。此目录供版本对照，v3 的运行源码仍在 ios/sdk。
