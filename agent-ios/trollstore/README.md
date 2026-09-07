# trollstore — TrollStore 后端(不用证书,iOS 14–16.6.1)

**无横幅、系统级、永久有效、不用苹果证书**(TrollStore 靠 CoreTrust 漏洞永久签)。把我们自研的 cgo→IOKit agent 装进旧机,它在设备上开 HTTP 服务,host 侧通过 HTTP 指挥。控件树没有(走视觉)。

## 两层结构

- **host 侧**(`driver.go`,已实现):标准库 HTTP 客户端,实现 `driver.Driver`,对设备上 agent 发请求。平台无关,本机可编译。
- **设备侧**(`onagent/`,跑在 iPhone 上):cgo→IOKit 原语。

### 设备端 agent 的 HTTP 约定(自研,不依赖第三方)

```
POST /tap        {x,y}
POST /swipe      {x1,y1,x2,y2,ms}
POST /longpress  {x,y,ms}
POST /text       {text}
POST /button     {name}
POST /launch     {bundleId}
GET  /screenshot → image/png 原始字节
GET  /info       → DeviceInfo JSON
```

## onagent 状态

| 原语 | 状态 |
|---|---|
| `InjectTouch`(IOHIDEventCreateDigitizerFingerEvent) | 🔬 cgo 参考实现已写(`primitives_ios.go`),私有符号签名/坐标归一化需真机对照 AutoGo 核对 |
| `CaptureScreen`(CARenderServer + IOSurface → PNG) | ⏳ 待做:需 Objective-C 桥 |
| `LaunchApp`(FBSSystemService / SpringBoardServices) | ⏳ 待做:需 Objective-C 桥 |
| agent HTTP main(把上面 HTTP 约定接到原语) | ⏳ 待做(iOS-only main) |

`primitives_ios.go` 带 `//go:build ios && cgo`,**仅 iOS 交叉编译参与**;本机(Windows/Linux)走 `primitives_stub.go`,保证仓库可编译。

## 构建设备侧(需 Mac + iOS SDK)

```
# 触摸原语(cgo)交叉编译到 ios/arm64:
GOOS=ios GOARCH=arm64 CGO_ENABLED=1 \
  CC="$(xcrun --sdk iphoneos -f clang) -isysroot $(xcrun --sdk iphoneos --show-sdk-path) -arch arm64" \
  go build ./trollstore/onagent

# 截图/起 App 的 ObjC 桥另加 .m 文件;打成 .app;用 TrollStore(ldid 盖权限 + ct_bypass)签名安装。
```

## 参考

AutoGo/Ailin 的 iOS 真身(见记忆 ailin-ios-teardown):cgo→IOKit 四原语(IOHIDEvent 点击、CARenderServer+IOSurface 截图、SpringBoard 起 App、MobileGestalt 设备信息),我们照其配方自研。
