# 第三方来源与许可

ADBKeyBoard 来源说明保留在 `../adbkeyboard`。Android 原生依赖的来源与恢复方式见迁入的构建说明，以及 OpenCV、ncnn 等依赖各自的许可文件。

本目录不重新声明第三方许可证，也不表示所有外部分发依赖的许可清单已经核对完成。发布 APK、ROM、SDK 或原生库时，需要按实际制品补齐对应许可文本和来源记录。

## iOS 图像处理依赖

`github.com/disintegration/imaging` v1.6.2：来源 <https://github.com/disintegration/imaging>，MIT 许可全文见 `imaging-MIT.txt`。用于按样本核实的 Lanczos 缩放和任意角度旋转。间接依赖 `golang.org/x/image` v0.38.0 的 BSD 许可随 Go 模块保留，发布制品时一并收录。


2026-11-11 iOS 运行链路补充依赖：

- `github.com/mattn/go-sqlite3 v1.14.27`：MIT，见 [go-sqlite3.LICENSE](go-sqlite3.LICENSE)。
- `howett.net/plist v1.0.1`：BSD 系列许可（含 Go 许可条款），见 [plist.LICENSE](plist.LICENSE)。
