# iOS 壳架构（对标 AutoGo）

> 记录时间：2026-11-10 · 状态：**计划中（未实现）**
> 依据：实测 `E:\Code\golandCode\iosNew` 与 `app-release.ipa`

## 一、AutoGo 的形态（实测证据）

```
AutoGoRunner.app
├── AutoGoRunner（0.5 MB 壳，ObjC/Swift）
│     · WKWebView → http://localhost:65005/index.html
│     · dlopen Runtime/libgoeval.dylib
│     · posix_spawn Runtime/app
│     · overlay 守护 /tmp/autogo_overlay.sock
├── Runtime/libgoeval.dylib（39.7 MB）   ← yaegi + 全部 SDK 实现
│     证据：内嵌 Dasongzi1366/AutoGo 符号 27,415 处；
│           yaegi/interp 1379、yaegi/stdlib 1221；
│           __cgo_*_Cfunc_ppocr_ocr 等 C 包装
├── Runtime/app（5.0 MB，Go）            ← 0 个 AutoGo 符号，只有 gin/exec
├── Runtime/libppocr|libncnn|libyolo|libdotocr|libopencv_*|libimgui
├── frpc-ios（12.8 MB，frp v0.67.0，platform=iOS 13.0+）
└── ldid（2.2 MB）

AutoGo/*.go（源码）= 纯声明桩：func Click(x, y, fingerID int) {}
```

## 二、这样做的好处（为什么值得抄）

### 1. 热更新分成四层，每层的替换成本不同

| 层 | 替换方式 | 需要重装吗 |
| --- | --- | --- |
| UI | 换 `index.html` | 否 |
| 脚本 | 下发 Go 源码 | 否 |
| SDK / 解释器 | 换 `libgoeval.dylib` | 否 |
| 壳 | App 更新 | **是** |

**收益**：修一个 OCR 阈值、加一个 API，不用走 App 发版；只有"壳"本身的改动才发版。
发版是最慢的一环（审核/TrollStore 重装/用户升级），把它压到最小是这类工具的生命线。

### 2. 壳小 = 出问题的面小

壳 0.5 MB，只做 UI、进程、文件、网络。它不跑业务逻辑，
所以"线上脚本写错了"和"App 挂了"是两件事，不会互相牵连。

### 3. 脚本能直接用 Go 写，且有强类型

因为整个 SDK 作为二进制符号注册进解释器，脚本写的是：

```go
import "github.com/Dasongzi1366/AutoGo/ppocr"
res := ppocr.New("v5").Ocr(0, 0, 0, 0, "")
```

**类型检查、跳转、补全在 IDE 里都成立**（靠空壳源码提供签名），
运行时命中 dylib 里的真实实现。空壳源码就是"给 IDE 看的接口文档"。

### 4. 识别栈与主程序解耦

`libppocr` / `libncnn` / `libopencv` 是独立 dylib：
升级模型、换 OCR 版本、甚至换推理框架，都不用动 App 本体。

### 5. C ABI 稳定，跨语言可复用

`ppocr_new / ppocr_load / ppocr_ocr / ppocr_close` 这种命名意味着：
任何语言（Go/ObjC/Swift/Python）只要 dlopen 就能用同一套识别能力。

## 三、代价（为什么不是所有人都这么做）

1. **包体变大**：39.7 MB 的解释器 + SDK，比"编译进去"多一份冗余（解释器必须带上全部符号）
2. **首次启动慢**：yaegi 要装载符号表、编译脚本
3. **调试难**：脚本在解释器里跑，堆栈是解释器的，不是源码行号
4. **签名/权限要求高**：dylib 要签名，`posix_spawn` 要 `run-unsigned-code`
5. **构建链复杂**：要维护"空壳源码 + 真实实现"两份，且必须保持签名一致（漂移就是运行时 panic）

## 四、我们的现状与差距

```
现在：AgovHost.app
        └── AgovHost（Go c-archive + SwiftUI）
              · SDK 全部实现编进主程序
              · yaegi 编进主程序，只暴露 api.Call
        └── frpc-ios
```

| 能力 | 他们 | 我们 |
| --- | --- | --- |
| 脚本 import SDK 包 | ✅（符号注册） | ❌（只能 api.Call） |
| SDK 单独升级 | ✅（换 dylib） | ❌（重装 App） |
| UI 热更 | ✅（WebView） | ❌（SwiftUI） |
| 壳与业务分离 | ✅ | ❌ |

## 五、我们要做的三步

### 第 1 步：符号表生成器（前提）

- 用 `go/ast` 扫 `sdk/ios/*` 的公开 API，生成 `interp.Exports`
- 脚本即可 `import "autogov1/v2/sdk/ios/motion"` 并 `motion.Click(500, 800, 0)`
- 保留 `api.Call` 作为兜底（两种写法共存）
- **本地可完整验证**（yaegi 在 Windows 上能跑）

### 第 2 步：SDK 编成 dylib

**实测结论（2026-11-10，CI 报错）：**

```
$ GOOS=ios GOARCH=arm64 go build -buildmode=c-shared
-buildmode=c-shared not supported on ios/arm64
```

**Go 在 iOS 上不产出 dylib。** 参考实现能出 `libgoeval.dylib`，走的是另一条路：

```bash
# 1. 先出静态库（Go 原生支持）
go build -buildmode=c-archive -o libagovios.a ./cmd/ioshost
# 2. 用 clang 把它包成动态库
clang -dynamiclib -arch arm64 -isysroot "$SDK" -mios-version-min=14.0 \
      -Wl,-all_load libagovios.a \
      -framework Foundation -framework UIKit -framework CoreFoundation \
      -framework CoreGraphics -framework ImageIO -framework VideoToolbox \
      -framework CoreMedia -framework CoreVideo -framework Security \
      -o libagovios.dylib
```

**符号完全不变**（`agov_ios_invoke` / `agov_ios_free`），宿主照旧 `dlopen` + `dlsym`。

**两个已知限制：**

1. `-all_load` 会把整个 Go 归档都拉进 dylib —— 体积和静态链接一样大，这是必然代价
2. dylib 必须与宿主用同一套 framework 版本；漏一个 framework 会在 dlopen 时报符号缺失

### 第 3 步：壳瘦身

- Swift 只留：UI、文件、进程、网络
- 全部业务逻辑搬进 dylib
- 目标：壳改动频率 ≈ 0

## 六、判定标准（做完怎么算成功）

```
① 只换 dylib，App 不重装，脚本里新增的 API 立刻可用
② 脚本写错只影响脚本，App 不崩（配合 Runtime/app 进程隔离）
③ 壳的代码行数 < 1000 行
```

## 七、如果不做

```
· 每次改 SDK 都要重新打包 + 重装（TrollStore 用户要手动重装）
· 脚本只能用 api.Call 这种弱类型写法，IDE 无法补全
· 我们与 AutoGo 的脚本不兼容（同一份脚本两边跑不了）
```
