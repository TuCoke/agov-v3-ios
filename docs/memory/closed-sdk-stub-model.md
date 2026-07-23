---
name: closed-sdk-stub-model
description: 我们自研的空壳SDK分发模型(空壳公开包+闭源真身同import路径+go-mod-replace重编,纯Go PoC已验证)。⚠️AutoGo本身【不用空壳】——公开仓是完整真cgo+闭源libAutoGo(2026-07-23二次git clone公开仓与AutoGo-src逐字一致复核)
metadata:
  node_type: memory
  type: project
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T12:00:54.632Z
---

**决定(用户 2026-07-23):后期要"把能力给别人用/开发者写自己的自动化逻辑"时,走这套「空壳 + 闭源真身 + 独占构建」模型。现在只记录,不拆分。**

**⚠️ 重大更正(2026-07-23,git clone GitHub 真源码后)**:早先"纯空壳+构建时 replace"的判断**错了**——那是基于本地 `android-agent/AutoGo` 那份**被掏空的 mock 副本**。**GitHub 上游 `github.com/Dasongzi1366/AutoGo` 是能跑的真 Go 代码**:
- `utils/utils.go` 顶部有 `#cgo LDFLAGS -lAutoGo` + `char* shell(...)`——**真实分发模型 = 真 Go SDK + cgo 静态链接闭源 `libs/<abi>/libAutoGo.a`**(闭源静态库,含 shell/shmem/OpenCV 等原语)。
- device/motion/ime 等**函数体是真的**(shell 解析 / net / `rhino.Eval` JS 桥 / `utils.Send` socket)。
- 详见 [[autogo-architecture]](docs/autogo-architecture.md,源码实证全解)。
- **所以 Go 做"公开API+闭源核心"的正解 = cgo 包装 + 预编译 `.a`**(不是发 .so、也不是 replace 把戏)。下面旧记录(基于 mock 的"空壳+replace")保留作历史,但以本更正为准。

---
（以下为早先基于本地 mock 副本的记录,已被上方更正,仅存档）
- `android-agent/AutoGo/`(本地 mock 副本)的能力包 **device/motion/uiacc/app… 全是纯空壳**——函数体空 / 返回零值(`device.GetDisplayInfo` 直接 `return 0,0,0,0`;`motion.TouchDown` 空;`core` 打印假"✓成功")。**没有 cgo、没有 linkname、没有解释器**在这些能力包里(cgo 只在第三方 imgui 绑定)。
- **空壳唯一作用 = 让用户写代码不报 undefined、能 IDE 补全、能 `go build` 过**;零真实行为、零 IP。
- 真身怎么接上:开发者自建工程(如 `android-agent/`,`module app` + 自己的 main.go 调 `AutoGo/device`)用 **`go mod replace github.com/Dasongzi1366/AutoGo => ./AutoGo`** 内置空壳本地开发;**真正上真机由 AutoGo 用同 import 路径、换成闭源真身重编**(其 go.mod 注释原话:"AutoGo SDK 随工程内置(含 core 桩),真实实现由 com.auto.go 运行时提供")。

**我们的落地方案**(= 抄这套):
- `sdk-public` = 空壳包(agent/device、motion、uiacc… 的空实现,签名+注释齐),可公开 / go get。
- `sdk-private` = 现在的 `agent/device`、`agent/motion`… **真实现,闭源只在我们仓库/构建机**。
- **同 import 路径 + 同签名**;构建时 `go mod replace 空壳 => 真身` 重编;用户 main.go **零改动**。
- **闸门/护城河 = 我们独占真身 + 独占那步重编**:别人能编译(空壳)但**编不出能真跑的** → 必须过我们(授权/收费点)。
- **不碰 Go 闭源库死结**(1.12 后无 binary-only package):我们从不发真身,只发空壳,所以死结不成立。

**PoC 已验证**(本会话,纯 Go,`scratchpad/sdk-demo/`:sdk-public/sdk-private/userscript 三工程):同一份 main.go,`replace=>空壳` → `ScreenSize()=0x0`、`Tap` 静默;`replace=>真身` → `1080x1920`、`Tap` 注入真像素 (540,960)。链成立。

**Why**:这是最干净的闭源模型——公开 API 零泄漏,全部价值留在私有真身 + 独占构建;正好卡住授权闸门,又绕开 Go 无法发闭源库的死结。和 MCP 边界互补(MCP=远程调能力已闭源;这套=开发者写设备端 Go 逻辑我们编译)。
**How to apply**:要对外开发者轨时,把 `agent/` 拆成「空壳公开包 + 真身私有包(同路径)」+ 建构建入口(`go mod replace`+`go build`,注意仍需 NDK/cgo/OpenCV 交叉编译工具链,门槛见 [[user-programmability]])。现在别拆,agent 保持一整块。

关系:解决了 [[user-programmability]] 的"Go SDK 开发者轨"分发机制;[[framework-business-separation]](MCP=另一轨,冻结能力边界);[[architecture-scope]]、[[autogo-reference]]、[[prefer-mature-solutions]]。
