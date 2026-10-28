---
name: libs-slimming-todo
description: 原生库瘦身待办(2026-08-30 对比 AutoGo 三 ABI libs 得出):OpenCV 只编三模块 -13MB/ABI、ncnn 抽独立 .so 共享 -4MB、x86 系 72/86MB 明显未裁;不依赖 SDK 方案可单独做
metadata:
  type: project
---

**待办(用户 2026-08-30 认可"我们应该也需要")**:agent/resources/libs 瘦身两刀。
- **OpenCV**:我们带 libopencv_java4 整包(arm64 21.6MB / x86 39.5 / x86_64 53.2),AutoGo 只编 core+imgproc+imgcodecs 共 8.7MB → 改自编三模块,**-13MB/ABI**;aa.bat:263 的 CGO_LDFLAGS `-lopencv_java4` 要跟着改成三个 -l。
- **ncnn**:libyolo(5.6)和 libppocr(6.3)各静态塞一份 ncnn(见 [[yolo-ncnn-own-so]] 的 whole-archive/static-openmp 构建法),AutoGo 独立 libncnn.so 4.4MB 共享 → 抽出来,**-4MB**;构建脚本 agent/yolo/native/build.bat、agent/ppocr/native/build.bat 都要改。
- **x86/x86_64** 72/86MB 明显未 strip/未裁,顺手处理。
- 目标:arm64 36MB → ~19MB。模型(17MB)保持外置不动(可热更是优点)。

**Why**:装机推送与热更新体积、APK 瘦身([[apk-size-hotupdate]])都吃这个;AutoGo 的数字证明能做到。
**How to apply**:独立任务,不依赖 [[closed-sdk-stub-model]] 的 SDK 方案;先 arm64 真机验证再动 x86 系;改完对照 [[all-platform-packaging]] 四处 ABI 表同步。
