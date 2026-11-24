# SDK 整体自测（真机/模拟器）

推荐用法（不动项目根的 main.go）：把 `main.go.txt` 复制到项目的 `tests/e2e/main.go`，然后：

```bat
agov run -t arm64-v8a -pkg ./tests/e2e
agov run -s emulator-5554 -t x86_64 -pkg ./tests/e2e
```

如果想像普通脚本一样跑，再把它复制成项目根的 `main.go`：

```bat
agov run -t arm64-v8a              :: 真机
agov run -s emulator-5554 -t x86_64  :: 模拟器
```

或在 IDE 里点 ▶「构建到设备（自动 ABI）」，输出在 Run 窗口。

## 覆盖范围（29 项）

| 分组 | 用例 |
|---|---|
| 设备 | size / battery |
| 截屏 | capture（并存一张 jpg） |
| 颜色 | pixel / cmpColor / findColor / countColor |
| 找图 | findImage / findImageScaled |
| OCR | load / screen（没有模型时自动跳过） |
| 控件树 | dump / find（按前台包名） |
| 触控 | init / tap / swipe / longPress |
| 按键 | home（校验回到桌面）/ back |
| 剪贴板 | 写入后读回比对 |
| 应用 | installed / launch / currentPackage / forceStop |
| 文件 | roundTrip（写读比 md5）/ listDir |
| 存储 | storages roundTrip |
| Shell | shell / shellTimeout |

末尾打印汇总与 `RESULT: PASS/FAIL`；有硬失败时退出码 1。

## 上次实测

- 模拟器（Android 8.1 x86_64）：**29/29 PASS**，总耗时约 6.4s
- 真机（小米 14 / Android 14 / arm64）：单项（截屏/颜色/节点/按键/剪贴板/应用/文件）均通过；
  完整 29 项因 USB 连接反复断开未能一次跑完（换线/换口再试）
