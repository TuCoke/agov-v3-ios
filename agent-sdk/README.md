# agent-sdk —— 安卓自动化 Go SDK 与工具链(框架 v4,2026-08-30)

> 基于真机验证(小米5X arm64)重立。核心结论已实证:**我们的 Go 编成 c-shared libagov.so,用户 Go 脚本 NDK 编译时链接它,双 Go 运行时在真机稳定共存**(4000 次并发跨调 + 信号/panic 全过)。

## 一句话
我们把"操作手机"的能力做成**预编译的 libagov.so(不发源码)**;用户拿到一套 **Go 壳子**(只告诉能调什么),用 Go 写业务脚本;IDE 插件用 **NDK 把用户脚本 + 壳子的 cgo 绑定 + 我们的 .so 一起编成一个二进制**,烧录到手机直接跑。现成 agent 的 so/bin/Go 代码**原样复用,不重写**。

## 合体原理(真机验证过)
```
用户 main.go(富 Go 类型)
  │  motion.Tap(0.5,0.5) / uiacc.New().Text("x").Click()
  ▼  sdk 壳子:_android.go = 薄 cgo 绑定(编组 Go→C 扁,无逻辑)
  ▼══════ C ABI 边界(cgo)══════
  ▼  libagov.so:export //export 层(C 扁→解回 Go 富)
  ▼  复用的 agent 能力 Go 代码(真身在此) + inject/capture 的 C 原语
```
两个 Go 运行时(用户二进制 + .so)并存 —— 已在真机压测/信号测通过。

## 闭源如何成立
- 开发者只拿 **壳子**(签名 + 薄 cgo 绑定,零逻辑)+ **预编译 libagov.so**(二进制),**拿不到源码**;
- 值钱的能力全在 .so 里;`native`(inject/capture)是 C;可加 `license` 运行时授权;
- 产物可 garble 混淆。

## 产物(6)
| # | 目录 | 是什么 |
|---|---|---|
| ① | `sdk/` | 给用户的**壳子**:**纯 Go**(签名/类型/文档,函数体空,零 C/cgo)+ resources;桌面对着它编,不需 NDK |
| ② | `sokernel/` | 编出 **libagov.so**(c-shared;复用 agent Go + `export` 扁包装 + `native` C 原语);闭源真身 |
| ②b | `binding/` | **我们这边**的 cgo 绑定(同 module 路径,签名同 sdk):agov build 时 replace 换它、链 libagov.so;用户拿不到。cgo 只在这里 |
| ③ | `tools/gen/` | **中枢**:一份签名表 → 富API/安卓绑定/桌面空壳/.so导出 四份 + 文档 + CI 比对 |
| ④ | `agov/` | CLI(照 ag):init/build/run/deploy/stop/push/connect/nodes/logs/version/update/doctor/mcp;`template/` 用户项目 |
| ⑤ | `agov-jetbrains/` `agov-vscode/` | IDE 壳(内嵌 agov + libagov.so,启动释放) |
| ⑥ | `integration/` | 主仓库改动:能力包复用(推荐抽 sdk-impl 供 agent 与 .so 共用)、script_run 交接、server dev 组 |

## 编译烧录(照 ag)
```
agov build -t arm64-v8a [-g]
  CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC=<ndk>/aarch64-linux-android21-clang \
  agov build: 把用户 go.mod 的 replace 从 ./sdk(纯Go) 换到 binding(cgo),再 NDK 编、链 libagov.so
  → build/arm64-v8a/<name>
agov deploy  推 libagov.so + 第三方 .so + resources + assets → /data/local/tmp/<name>/
agov run     build + deploy + push 二进制 + LD_LIBRARY_PATH 起进程 + 跟日志
```

## 唯一的新工程量:C-ABI 编组层
c-shared 只能导出 C 函数,Go 富类型(选择器链、[]Node、图像字节)不能直接过 C 边界:
- 简单值(坐标/开关)直接过;
- 富类型走 `cabi` 约定:对象↔int64 句柄、字节/字符串封送、复杂参数用 JSON。
- .so 侧 //export 包装 + 壳子侧 cgo 绑定,**两侧都由 tools/gen 从签名表生成**。

## 分期
| 期 | 内容 | 验收 |
|---|---|---|
| P0 | 抽/复用一个能力(motion.Tap)→ sokernel 编 libagov.so → tools/gen 出 Tap 的三份 → agov init/build/run 打通端到端 | 用户 `motion.Tap` 经 NDK 编译烧录、真机点下去 |
| P1 | 12 包能力全量过 gen;uiacc/images 富类型编组;JAR 插件(内嵌 agov+so);doctor/NDK 下载;garble;server dev 组(远程) | GoLand 右键 F7 跑真机;富类型链路通 |
| P2 | build -t apk;license 授权;VS Code;libs 瘦身;快速调试(可选) | 打出能装 APK;授权卡点生效 |

## 待拍板
1. **能力复用方式**:sokernel 直接 import agent 包(A,省)/ 抽中立 `sdk-impl` 供两者共用(B,干净,推荐)。
2. **编组约定**:富类型走 JSON(省事,略慢)/ 句柄+专用编解(快,复杂)。P0 建议 JSON。
3. module 路径 `autogov.dev/sdk`。
4. 与云控 agent 同机运行的交接规则(agent 让出 / 有 agent 拒跑)。
5. 授权(在线 token / 离线 license / 先不做)。
6. 开给谁 + 收费。

## 不做
IDE 内置下载 SDK(agov 内嵌)· 脚本库落库 · 三 ABI 全塞 APK · iOS(暂无设备)· 自研编译器(用系统 go + NDK)· C++ 重写能力(已证明 c-shared 复用 Go 即可)

## 依据
真机 PoC:scratchpad/goso-poc(链接/压测/信号三轮通过);记忆 docs/memory/closed-sdk-stub-model.md(2026-08-30 条目)。
