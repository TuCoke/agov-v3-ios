---
name: mcp-framework-for-users
description: "MCP 框架化给用户开发(定向未实现):用户 import 我们的 mcp 框架+sdk 能力包写自己的工具,换身编译只拿空壳;不用服务端;AutoGLM 不吃 MCP"
metadata:
  node_type: memory
  type: project
  modified: 2026-09-03
---

**2026-09-03 探讨定向,只有方案没实现**("先记录这些,后期再看")。这是 [[mcp-partner-extension]] 那四层里 **D(SDK 空壳)** 方向的定案版,A/B(并置/挂载外部 MCP server)被明确否掉——用户原话:"我们是想让我们这个 mcp 作为框架可以给用户开发,而不是一堆用户挂载"。见 [[open-to-users-means-framework]]。

## 定向:MCP 当框架,用户在其上开发

和 [[closed-sdk-stub-model]] 同一个模型:用户 `import` 我们的包 → 写自己的代码 → 我们的工具链换身编译 → 他手上只有空壳。

```
agov mcp init myagent    释放空壳+模板(mcp 框架空壳 + sdk 13 包空壳 + dev 门面空壳)
go build ./...           桌面对着空壳编:纯 Go、零 agent、零 C、不需 NDK
agov mcp build           换身编译 → 他自己的 MCP server 二进制
```

用户的模型(他的 key、他的宿主)连他自己的 server,看到"我们的设备工具 + 他的业务工具"一个面。**我们的 brain/flow/控制台/小红书链路一个都不在这条链上**——他的 server 是他的业务层,和我们的业务层平级,站同一条能力边界(即 [[framework-business-separation]] 那条纪律)。

## 三层复用(用户"基于我们已有的继续扩展")

- **L1 工具级**:`dev.Observe(c)` / `dev.TapElement(c,i)` / `dev.FindText` / `dev.ImeOn` / 弱类型 `mcp.Call(c,"yolo",…)` —— 复用我们 79 个工具里封装的踩坑经验(编号定位、查表点击、用时切 IME),不让他从 `uiacc.Dump()` 重写。
- **L2 能力级**:现成 13 包 148 API(`uiacc.New().Text("登录").Click()` / `images.FindImage` / `ocr.Region` / `motion.Swipe`)。
- **L3 组合**:他把 L1/L2 串起来注册成自己的工具,里面接他自己的 CRM/数据库。
- **可见性**:`s.UseDeviceTools(mcp.Standard|Full|Only(...)|None)`。**`None` 那档很值**:我们的能力纯当库用,模型只看见他那几个业务工具——全量工具定义 43KB/16.5k token 且每轮重发,我们 brain 被坑过。

框架 API 面:`mcp` 包(NewServer / Tool[结构体 tag 反射出 schema] / Use 中间件 / Call / ServeStdio / ServeHTTP[token 可选] / Ctx / Text·Image·JSON·Errf / Prompt / Resource)+ `dev` 包(79 工具的 Go 门面 + 预设)+ `sdk/*`。

## 关键事实:这条几乎零额外成本(2026-09-03 查证)

- `server/mcp/tools.go` 那 **1222 行 79 个工具的封装,只依赖 hub 的 6 个方法**:`SendCmd` / `Devices` / `Query` / `CaptureScreenshot` / `CaptureScreenshotRegion` / `CaptureUITree`。抽成接口后**同一份封装两处用**(我们云端 MCP + 用户框架),不是新写一套。
- **`server/hub` 不依赖数据库**,只 import `perm/proto/webrtc`,租户/档案全靠注入的三个 resolver(`TenantResolver`/`ProfileResolver`/`RosterResolver`)→ **hub 可以内嵌进用户的二进制**,不要 MySQL、不要账号。
- 79 个工具**全是纯设备能力,零业务工具**(`flowassist.go`/`vision.go` 只是 flows 的 AI 兜底实现,不注册工具)→ "和我们业务无关"现状就成立,不用剥离。
- mcp-go v0.48 零件齐:`AddTools`/`SetTools`/`DeleteTools`(运行时动态)、`AddSessionTools`(会话级工具面)、stdio/http/sse **client**(要做聚合也行)、MIT。

## 不用服务端(用户提的,成立)

三种形态都不需要我们的 server:①**跑手机里**(`-t android`,零通道零服务端,同 [[lamda-teardown]] 的"设备即服务器"拓扑) ②**跑电脑内嵌 mini-hub**(`-t host`,hub 不依赖 DB) ③纯 adb(退化,不推荐)。
**服务端只为**:远程设备(公网/4G 穿透)、多人多设备、WebRTC 投屏 SFU、审计计费。

⚠️ **硬限制:agent 必须在**。值钱能力都在设备端 agent 里(cgo OpenCV 找图 / ncnn YOLO / PP-OCR / C 触控注入 / UiAutomation 桥),纯 adb 只有 `screencap`+`uiautomator dump`+`input`(= `agov nodes` 现在的水平)。"不用服务端"成立,"不用 agent"不成立。

## ⚠️ AutoGLM 这类模型不吃 MCP(别混两条对接线)

用户举例"直接用 autogml 对接",但见 [[open-autoglm-reference]]:AutoGLM 是**思考+JSON 动作同段文本输出+规则解析**,固定 10 个人类粒度动作,**不用 function calling**(实测不遵守 `tool_choice:required`)。MAI-UI/UI-TARS/gelab-zero 同理,各有自己的动作协议。

| 模型 | 对接方式 | 我们的现状 |
|---|---|---|
| Claude/GPT 等通用模型 + 宿主 | **MCP 工具面** | `server/mcp` 79 工具,现成 |
| AutoGLM/MAI-UI/UI-TARS | **文本动作协议**(解析+动作分发表) | `server/brain`+actproto,已跑通两套方言 |

**想用 AutoGLM 的用户,给他 MCP 框架没用**——他要的是"动作协议框架"(用户注册自己的动作,我们给解析器+分发器)。这是另一套东西,是否一起做待拍板。

## 待拍板(实现前须定)

1. **编译目标先做哪个**:`-t host`(跑电脑:`go run` 就能调、宿主本来在电脑上、够得着他的数据库/内网、一个 server 管多台) vs `-t android`(跑手机:最纯粹零依赖、识别性能最好、但要交叉编译)。**我建议先 host,android 二期,API 签名不变**(空壳只有签名,真身按目标换)。
2. **要不要同时规划动作协议框架**(给 AutoGLM 那类模型),还是先只做 MCP 这条。

## 顺带挖出的隐患(和本方案无关但要记)

**卡密验过就是 `RoleOwner + ScopeAll`**(`server/store/rbac.go:174`),而 `tokens` 表没有 scope 字段。所以**任何时候把 token 当"给外人的 key"发出去,等于给了租户内全权**(含 `install_app`/`write_file`/`restart_agent`/`uninstall_app`)。真要对外发 key,必须先加凭证类型(kind + 工具集 + 设备组 + 到期 + 限速)。
另:本地无 token 模式应默认 **stdio 不开端口**;开 HTTP 又不鉴权 = 本机任何进程(含浏览器靠 DNS rebinding)都能点手机。
