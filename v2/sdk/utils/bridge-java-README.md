# 这里不再是 Java 桥的源码目录

Java 桥（utils.dex 的来源）的**唯一源码**已收敛到：

    v2/sdk/utils/Utils.java
    v2/sdk/utils/VideoEncoder.java
    v2/sdk/utils/build.bat      ← 手工编 dex

构建入口 `v2/deploy/build/build.ps1` 从 `v2/sdk/utils` 读源码编 dex，
产物写到 `v2/device/android/resources/utils.dex`（agent 与 SDK 共用同一个 dex）。

## 为什么删掉这里的副本

这里曾经另存一份 Java 源码（971/572 行），而 SDK 里那份停在旧版（912/516 行）。
结果是同一个桥有两份实现：motion/images/uiacc 用的 SDK 版没有
「关键帧 1 秒」「三输入/媒体辅助通道」「UA 线程生命周期」这些修复，
只有实机 dex 有 —— 属于典型的"改了不生效 / 换个地方用就坏"。
