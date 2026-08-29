---
name: user-programmability
description: "是否给用户可编程层(对标 AutoGo 的 Go SDK + JS 脚本双轨);待定,记录备选"
metadata: 
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T04:45:48.231Z
---

**问题(用户 2026-07-22 提出,待定)**:我们要不要像 AutoGo 一样,给用户一个"可编程"层,让用户自己写自动化逻辑?

**AutoGo 的双轨(已核实源码)**:
- **Go SDK**:`android-agent/AutoGo` 的 motion/device/uiacc… 是**给用户写 Go 的 API(纯空壳,函数体空/返回零值,无 cgo)**;用户自建工程 `go mod replace => ./AutoGo` 内置空壳本地开发,**真身由 AutoGo 用同 import 路径换成闭源实现重编**(不是我原来记的"真实现在 libAutoGo.so cgo、用户自己编译跑" —— 更正:能力包是空壳,靠 replace 换真身;分发机制详见 [[closed-sdk-stub-model]],已 PoC 验证)。给开发者。
- **JS 脚本(rhino)**:`apkctl.Eval` 执行 **JavaScript**、能 `importClass` 调 Java,**不编译、写完即跑**。给终端用户。(go.mod 无 yaegi,故"写 Go"那条确实要编译。)

**对我们的可行性结论**:
- **给开发者(写 Go 编译)= 可行性中**:我们的 `agent/motion`、`agent/images`、`agent/uiacc`、`agent/device` **是真实现,本身就是现成 Go SDK**,暴露即可;**门槛在 NDK/cgo/OpenCV 交叉编译**(我们自己靠 run.bat 才编得过),得给开发者配好工具链或提供云编译。受众窄。
- **给终端用户(写 Go 编译)= 可行性低**:NDK 门槛劝退。要用户可编程就走**解释型脚本(调我们 MCP 能力、云端执行,不编译)**,= AutoGo rhino 的精神。
- **我们独有(不用写代码)**:LLM 自然语言 + React/Tauri 云控多机——护城河。

**待定决策**:目标用户是"开发者"还是"普通用户"决定走哪条。**可能的最终形态 = 三层并存**:①LLM/控制台(零代码,现状)②解释型脚本调 MCP(普通用户,可行性高)③Go SDK 编译(开发者,我们 agent 包已具备,缺打包 NDK 构建)。现在只记录,不动手。见 [[framework-business-separation]](MCP=冻结能力边界,三层都站它上面)、[[architecture-scope]]、[[autogo-reference]]。

## 2026-08-30 更正:AutoGo 有端上 Go 解释器
autogo.cc changelog 1.9.03/1.17.4 实锤"快速调试"是**端上解释器**(不满足时自动重编解释器、可预编 cgo 三方包),发布时才真编译成二进制。所以 AutoGo 开发者日常迭代**不过 NDK**。→ 我们若开"开发者写 Go"轨,正解是 **agent 内嵌 yaegi 类解释器、把 agent/motion|images|uiacc|device 用 goexports 导出成符号**:用户脚本纯文本、服务端下发、零工具链、闭源不破(真身已在 agent 二进制里);比 .so+空壳轨门槛低一个量级。见 [[autogo-cc-docs-and-mcp-npm]]。

**2026-08-30 PoC 实锤(scratchpad/yaegi-poc)**:yaegi v0.16.1(最后 release 2024-04,但 master 到 2026-02 仍有提交;官方只声明支持 go1.21/1.22 语义)在 **Go 1.25.1 下能编、能跑、宿主用 `map[string]map[string]reflect.Value` 导出自定义包(autogov.dev/sdk/motion)脚本能调回来**;`Eval` 一个 package main 会自动执行 main()(别再 Eval("main.main"),会报 undefined selector)。**android/arm64 纯 Go 交叉编译 OK,体积 20.2MB vs 空程序 1.8MB = 解释器+全量 stdlib 符号 ≈ +18.5MB**(agent.bin 现 12.1MB)→ 产品里必须裁 stdlib 白名单或做成按需下载的独立 runner。用户脚本须写 go1.22 语义(无 range-over-func、泛型少用)。
**补:AutoGo 生产实锤** —— ag.exe v1.17.5 内含 yaegi(2416 处字符串)且工具链是 go1.25.5,快速调试 = `libgoeval.so -run autogo.zip`(解释器按 ABI 独立可执行,推到 /data/local/tmp)。yaegi 在 Go 1.25 上生产可用不再是我们的孤证。
**2026-08-30 晚更正**:用户拍板走 **Go SDK 编译轨为主(NDK,照 AutoGo)**,yaegi 解释器降为 F6 快速调试的 P2 可选项;"解释器为主/脚本当 IPC 客户端"两案作废。见 [[closed-sdk-stub-model]] 8-30 晚条目。
