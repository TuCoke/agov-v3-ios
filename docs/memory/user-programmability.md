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
