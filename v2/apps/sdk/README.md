# agent-sdk —— 安卓自动化 Go SDK 与工具链(v5,2026-08-30)

> v5 照 AutoGo 内核重立:**单 Go 运行时**——SDK 真身是普通 Go,和用户脚本编成一个二进制,直接调用 agent 能力包;
> 没有 .so 边界、没有 JSON。用户项目里放的是从真身自动剥出的**纯 Go 空壳**。
> 设计与流程见 docs/sdk-v5-design.md、docs/how-it-works.md、docs/plan-autogo-model.md;对标 AutoGo 差距见 docs/autogo-gap.md。

## 分层
```
用户 main.go            import "autogov.dev/sdk/motion" …
sdk/  真身(唯一源)      像素坐标、*image.NRGBA、实例式 ocr/yolo;函数体一行调 agent 能力包
stub/ 生成物            stubgen 从 sdk/ 剥函数体 → agov init 释放为用户项目 ./sdk(纯 Go,桌面编译/补全对着它)
agent/{motion,images,uiacc,capture,device,app,files,storages,https,system,media,shell,ppocr,yolo}   能力核(直接复用,零改)
utils.dex(桥)+ 原生 .so(opencv/yolo/ppocr)+ cgo(inject.c/match.cpp)   系统 API 的手 + 重活
```
- **壳子层无“通讯”**:sdk→agent 是普通函数调用;通讯只在 agent→设备(桥 socket + 帧,见 plan §6/§10)。
- **闭源**:值钱的在 utils.dex(可 R8)/ 原生 .so / cgo 机器码;Go 真身随 agov 分发,可 garble。

## 目录
| 目录 | 是什么 | 状态 |
|---|---|---|
| sdk/ | 真身:13 包(motion/images/ocr/yolo/uiacc/device/app/files/storages/https/system/ime/media/utils),直调 agent | OK |
| stub/ | 空壳:stubgen 生成,纯 Go 零 agent/零 C,桌面编译通过 | OK 生成 |
| tools/stubgen | sdk → stub(剥函数体 + 复制 //agov:shared 文件 + 重算 import);-check 供 CI 校验 | OK |
| tools/agov-build.ps1 | 换身编译(两行 replace:真身 + agent)+ NDK + deploy + run;CLI 落地前的过渡 | OK 真机换身编译通过 |
| testdemoSDK/ | 用户样板(AutoGo 式 resources 布局) | OK 桌面编空壳 + 换身编真身通过 |
| agov/ | CLI(照 ag,待 Go 落地) | TODO |
| agov-jetbrains/ agov-vscode/ | IDE 壳 | TODO |
| docs/ | 设计/流程/对标/原理 | OK |

## 加一个能力(两步)
```
sdk/<pkg> 写真身函数(调 agent)+ 文档  →  go run ./tools/stubgen(空壳自动更新)
```
//agov:shared 首行的文件 = 纯 Go 真实现(类型、Selector 链、utils、files.Path),原样进空壳;
其余文件的导出函数由 stubgen 剥成零值体、丢掉 agent import。

## 用法
```
go run ./tools/stubgen                                  # 生成/刷新空壳(在 agent-sdk 目录)
cd testdemoSDK && go build ./...                        # 桌面对着空壳,纯 Go,不需 NDK
powershell -File tools/agov-build.ps1 -Project ./testdemoSDK -Abi arm64-v8a -Deploy -Run
```

## v5 相对 v4 的变化
- 删除 sokernel/、binding/(cabi)、libagov.so、tools/gen(JSON 那套):**去掉第二个 Go 运行时和 JSON 边界**。
- sdk/ 从“空壳”升级为“真身”;空壳改为 stub/ 生成物。
- 坐标改**全像素**(对标 AutoGo);images 加 *image.NRGBA(Capture)。

## 已验证 / 待办
- 已验:stub 桌面纯 Go 编译;换身 NDK 编出单二进制(3.5MB,DT_NEEDED = opencv/yolo/ppocr/c++,**无 libagov**)。
- 待做:真机实跑(设备重连后 -Run 一条命令)。分期见 sdk-v5-design.md §8:**P1 帧源(共享内存,当前仍用 screencap,最大性能项)** · P2 桥共享单例(解同机与 agent 抢 UiAutomation)· P4 API 补 ~35 项 · P5 agov CLI · P6 抽 core。
- 待拍板 4 项(§9):真身分发+garble / 先直接 import agent / 全像素 / 桥多客户端。
