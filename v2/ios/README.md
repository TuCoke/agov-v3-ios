# v2/ios —— iOS 端源码（对标 AutoGo 的实现）

当前完整对标与缺项：[iOS SDK 状态总表](docs/ios-autogo-status.md)。

> 这个目录是 **iOS 端源码的镜像**，方便在 v2 主仓库里直接看代码。
> 完整仓库（含二进制与 CI）在 GitHub：**https://github.com/TuCoke/iosBuild**（分支 main）

## 为什么这里少了大文件

`v2/.gitignore` 里有 `/dist/`，而完整仓库原本就在 `v2/dist/ios-build-repo`（被忽略）。
为了把源码纳入 v2，这里只放**源码**（约 4.4 MB / 126 个文件）。
下面这些二进制**不放**，需要时从 GitHub 仓库取，校验用 SHA-256：

| 文件 | 大小 | SHA-256 / 说明 |
|---|---|---|
| `reverse/libgoeval.dylib` | 39.74 MB | `b4e157737a9bba0de49fd98ad5d9b5e30519118cacbd63df46e807b0e6f5af48` |
| `reverse/AutoGoRunner` | 0.48 MB | 参考实现的壳（ObjC，0.5 MB） |
| `host/ios/Runtime/libppocr.dylib` | 22.84 MB | `108faab4e3b2dd9ec9b105db2bd4fffee0a9e8db1f3c0662844e8e0e4f10bed2` |
| `host/ios/Frameworks/frpc-ios` | 12.76 MB | `7d0003342e19dab1808b6bc24d549c67cbdb2428c40bfc02544aee344299390e` |
| `host/ios/Runtime/libncnn.dylib` | 3.03 MB | `0df097cb0f5642b2ae855aaea7a832ba7619de4aa58eda01156ca5d1eb149792` |
| `host/ios/Runtime/libopencv_imgproc.dylib` | 2.75 MB | `e3443025d4e66529204e042b3e87195fa9a37a41b21ebc88bce5dcfdefe8f6d7` |
| `host/ios/Runtime/libopencv_core.dylib` | 2.25 MB | `5805d88d05bce47f8f777d65e66bf4385d6dc3f6b4ba292aae07baccf89ff028` |
| `host/ios/Runtime/libopencv_imgcodecs.dylib` | 1.28 MB | `0d86a47375d951e9965f93315c075e94659a1a56a882fdc816a2787ea5af7135` |
| `host/ios/Runtime/libyolo.dylib` | 0.09 MB | 目标检测 |
| `host/ios/Runtime/libdotocr.dylib` | 0.14 MB | 点阵 OCR |

**这些二进制的作用**

- `reverse/` —— 逆向分析用的参考实现二进制（`libgoeval.dylib` 是 AutoGo 的 SDK 主库）
- `host/ios/Runtime/lib*.dylib` —— 识别栈（ppocr / ncnn / opencv / yolo / dotocr），**原样使用参考实现的产物**
- `host/ios/Frameworks/frpc-ios` —— frp v0.67.0 的 iOS arm64 客户端（隧道）

## 目录结构

```
host/ios/                壳（ObjC，零 Go 符号）
  Sources/               11 个 .m/.h：AppDelegate / RootViewController / SDKLoader / Bridge / WebConsole
  objc/                  2 个 .mm：ag_rec（识别栈）/ imgui_overlay（imgui + Metal 悬浮层）
  Runtime/               识别栈 dylib（二进制不在此镜像）
  Frameworks/            frpc-ios，以及 CI 产出的 libimgui.dylib
  entitlements.plist     970 行权限（TrollStore 用）
  project.yml            xcodegen 工程（壳不链 Go）

sdk/ios/                 能力包源码（数量不代表真机功能通过）
  internal/native/       原生实现（触摸 / 采集 / 视频 / 设备 / 应用 / 悬浮层 / AX / Bridge …）
  internal/bridge/       原生调用封装
  imgui/                 cimgui 的 Go 绑定（ag_bridge.h + cgo）
  script/                yaegi 解释器 + 符号表

cmd/
  ioshost/               编成 libagovios.dylib（含 //export GoMain / agov_ios_invoke …）
  runtimeapp/            编成 Runtime/app（:8989）
  symbolgen/             yaegi 符号表生成
  precheck/              10 项静态自检

.github/workflows/
  ios-sdk.yml            go-test / ios-sdk / ios-host（ipa + deb）/ ios-sim（截图）
  reverse.yml            逆向分析（nm / otool 报告）
```

## 关键文档

最新截图/AX 根因、修复和 SDK 原生 JPEG 验收记录：[截图与节点树失败定位](docs/ios-capture-ax-diagnostics.md)。模拟器结果与真机验收边界分别记录。

最新技术对照、修正与验收边界：主仓库 `v2/docs/references/memory/ios-autogo-sdk-alignment.md`。`ios-autogo-stack-audit.md` 保留上一轮核查记录；不能据此认为本轮新代码已经通过 Apple 编译或真机验证。

完整技术说明、12 条构建坑、与 AutoGo 的逐层对标都在主仓库：

**`docs/references/memory/ios-autogo-implementation.md`**

## 本地校验（不需要 Mac）

```bash
go run ./cmd/precheck                              # 10 项静态检查
CGO_ENABLED=0 go build ./sdk/... ./cmd/precheck    # 纯 Go 编译
```

## 编译（需要 macOS，用 GitHub Actions）

推送后自动跑 4 个 job。产物：`AgovHost.ipa`（TrollStore 安装）+ `AgovHost.deb`（越狱机直装）+ 模拟器截图与 `app.log`。
