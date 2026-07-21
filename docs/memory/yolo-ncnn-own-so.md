---
name: yolo-ncnn-own-so
description: YOLO用ncnn(仿AutoGo)但自研libyolo.so(不用它闭源那个);自编三平台.so雷电x86真机验证通过
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-20T02:54:55.594Z
---

YOLO 目标检测:后端选 **ncnn**(实测才知 OpenCV dnn 在移动端太慢,ncnn 才是正解,也是 AutoGo 的选择)。但**绝不用 AutoGo 闭源的 libyolo.so**(没法改没法修),**自己编 libyolo.so**——全链可控可扩展。

**关键事实(都验证过,别再猜)**:
- 我们的 `libopencv_java4.so` 其实带 dnn 且能链(NDK 真编真链 rc=0 验证);但 ncnn 更快,故用 ncnn。`nm` 查那个 .so 的 C++ 符号查不出来(matchTemplate 也显示 0),**别用 nm 下结论,要真编真链**。
- ncnn 官方 Android 预编译只有静态库 `libncnn.a`(非 .so);AutoGo 的 libncnn.so 被 strip、版本不明,复用是坑。
- 模型:yolov8n 的 ncnn `.param/.bin` 从 FeiGeChuanShu/ncnn-android-yolov8 下(模型+解码配对经验证);解码=DFL(每边16bin softmax)→ltrb×stride→中心解框→sigmoid类分→NMS,strides{8,16,32},输入 blob "images"(RGB→BGR、letterbox 到32倍数、/255),输出 blob "output"。

**布局(仿 AutoGo,运行时只 .so)**:`agent/resources/libs/<abi>/libyolo.so`(arm64/x86/x86_64,自编,ncnn 静态打包进去)+ `agent/resources/models/yolo/yolov8n.{param,bin}`;源码 `agent/yolo/native/yolo.cpp` + `build.bat`(一键三平台);构建输入 `agent/yolo/native/ncnn/<abi>/`(仅编译)。yolo.go = cgo `-lyolo` 绑定(仿 AutoGo Result)。

**构建坑**:`-Wl,--whole-archive libncnn.a -Wl,--no-whole-archive`(否则缺算子)+ `-fopenmp -static-openmp`(缺则未定义 omp_*)+ `-llog -lm -landroid -ljnigraphics`。

**已全链路接通(2026-07-20)**:yolo.go(cgo `-lyolo`)链进 agent;main.go `yolo` 命令(capture.ScreencapRGB→DetectRGB→归一化框回 `yolo_result`);server 转发(ForwardYolo);控制台 🎯 按钮 + `#yoloOverlay` 画布叠绿框。**雷电 x86 整 agent 真机验证**:相册开 bus.jpg → 检测到 bus+3person(177ms)。x86 OpenCV 已补(下 OpenCV4.11 SDK 提取 x86/x86_64 libopencv_java4.so 放进 SDK+resources/libs)。相关 [[motion-inject-c-32bit]] [[llm-vision-integration]] [[open-app-direct]]。
