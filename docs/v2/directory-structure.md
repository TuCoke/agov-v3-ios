# v2 重构目标目录与迁移说明

> 状态：目标设计，公共协议与部分核心契约已实施，整体目录迁移尚未完成。
> 更新：2026-10-28。
> 当前已进入代码实施；实际实现和验证边界见 implementation-status.md，不以目标树代替完成状态。
> 当前代码检查基线：v2 / ad04ae931fa5b464897569662fcc594e1a3fc15c。

## 1. 本文的作用

本文统一 v2 的目标目录、职责、依赖及旧目录迁移位置。
architecture.md 保留现状问题分析；其第 5 节的早期目标目录由本文替代。
architecture-revision.md 保留补充评审；其第 12 节的目录示意由本文替代。
状态机、表结构、接口字段、兼容策略仍需后续专项设计，不能仅凭目录认定重构完成。

## 2. 先认识整个项目

| 目录 | 通俗解释 | 主要职责 |
|---|---|---|
| protocol | 各端说同一种话 | 设备通信信封、命令、回执、版本协商 |
| capability | 系统能做什么 | 能力名称、输入输出、版本和执行属性 |
| core | 共用运行核心 | 设备管理、操作执行、任务、流程、AI、授权契约 |
| adapters | 接上具体技术 | MCP、设备 WS、数据库、第三方 API 等实现 |
| server | 云端入口与专有功能 | 用户租户、网络入口、批量调度、定时、媒体转发 |
| agent | 手机上的设备程序 | 连接、命令接收、执行调度、回执、自更新 |
| device | 真正操作设备的能力 | Android、iOS、硬件输入；供 Agent、SDK、单机复用 |
| apps | 各种使用入口 | 控制台、Android 壳、单机入口、SDK 和 IDE 工具 |
| business | 具体业务 | 发布等业务流程、参数及业务验证 |
| deploy | 如何交付运行 | 构建、安装、部署、升级、ROM、Magisk |
| tests / docs / tools | 如何开发维护 | 跨模块验证、文档、排查及迁移工具 |

这些是代码边界，不代表要部署同等数量的服务。云端初期仍为模块化单体，每台手机运行设备 Agent。

## 3. 完整目标目录

下列树是目标布局，已存在与待实现部分的对应关系见第 7 节。
只有真实代码迁入或功能实施时才创建对应目录。未来可选适配器不先建立空实现。

```text
agent-cgo/
├── go.work                           Go 多模块开发工作区
├── README.md                         项目介绍、组成、启动与文档入口
├── CONTRIBUTING.md                   开发约束、扩展流程与检查要求
│
├── protocol/                         设备通信公共协议
│   ├── envelope.go                   请求、响应、事件信封
│   ├── handshake.go                  注册、版本与能力协商
│   ├── command.go                    命令、取消、结果查询
│   ├── result.go                     回执、错误码与执行状态
│   ├── event.go                      心跳、能力及设备状态事件
│   └── binary.go                     截图、视频等二进制帧定义
│
├── capability/                       通用能力契约，不放平台执行代码
│   ├── definition.go                 能力名称、版本、输入和输出
│   ├── registry.go                   注册、查找及一致性检查
│   ├── policy.go                     所需权限、并发组、重试类别
│   ├── schema.go                     参数与结果结构约束
│   └── definitions/                  通用设备能力定义
│       ├── input.go                  点击、滑动、输入、按键
│       ├── screen.go                 截图及观察
│       ├── ui.go                     控件树及控件操作
│       ├── app.go                    应用管理
│       ├── file.go                   文件操作
│       ├── vision.go                 OCR、找图、目标检测
│       └── system.go                 设备及系统操作
│
├── core/                             云端与单机共用的运行核心
│   ├── identity/                     身份、租户、范围与授权接口
│   │   ├── principal.go              发起者、执行身份及租户
│   │   ├── scope.go                  资源访问范围
│   │   └── authorizer.go             统一授权接口
│   ├── devices/                      管理设备，不实现平台点击
│   │   ├── model.go                  档案、分组、标签
│   │   ├── service.go                设备管理用例
│   │   ├── presence.go               在线状态与连接代次
│   │   ├── session.go                人工、流程及 AI 控制会话
│   │   ├── ownership.go              控制权、接管及释放
│   │   ├── driver.go                 设备驱动接口
│   │   └── repository.go             设备存储接口
│   ├── operation/                    一次操作：手机动作、API、工具调用
│   │   ├── model.go                  操作、尝试、结果及错误
│   │   ├── target.go                 设备、外部连接等目标类型
│   │   ├── service.go                统一执行入口
│   │   ├── executor.go               操作执行器接口与路由
│   │   ├── validator.go              参数、授权及支持条件检查
│   │   ├── concurrency.go            按目标和资源限制并发
│   │   ├── retry.go                  重试、退避及未知结果处理
│   │   ├── idempotency.go            幂等键及参数摘要
│   │   ├── verifier.go               效果验证接口
│   │   └── repository.go             操作及尝试存储接口
│   ├── execution/                    持续任务的生命周期
│   │   ├── model.go                  Run、进度、终态
│   │   ├── service.go                创建、查询、暂停、取消和恢复
│   │   ├── state_machine.go          状态转换约束
│   │   ├── queue.go                  排队、全局及租户并发
│   │   ├── worker.go                 原子领取及运行
│   │   ├── executor.go               流程和 AI 执行器接口
│   │   ├── checkpoint.go             检查点及恢复依据
│   │   ├── recovery.go               重启、中断与结果核对
│   │   ├── event.go                  运行事件
│   │   └── repository.go             状态和事件的事务边界
│   ├── workflow/                     固定流程引擎
│   │   ├── model.go                  步骤、变量与结果
│   │   ├── service.go                流程管理
│   │   ├── version.go                不可变版本及发布
│   │   ├── compiler.go               变量、循环和插槽展开
│   │   ├── condition.go              条件与分支
│   │   ├── binding.go                上一步结果到下一步参数的映射
│   │   ├── wait.go                   等待事件、回调和人工处理
│   │   ├── validator.go              定义合法性检查
│   │   ├── executor.go               按步骤执行
│   │   ├── selector.go               通用目标选择
│   │   └── repository.go             定义及版本存储接口
│   ├── ai/                           AI 观察、决策和检查
│   │   ├── orchestrator.go           主循环
│   │   ├── state.go                  目标、计划及历史
│   │   ├── observer.go               读取设备观察数据
│   │   ├── planner.go                规划接口
│   │   ├── decider.go                下一步动作决策
│   │   ├── reflector.go              效果检查与纠错
│   │   ├── memory.go                 笔记及历史摘要
│   │   ├── budget.go                 步数、时间、费用上限
│   │   ├── guard.go                  非法动作和无进展检查
│   │   ├── model/                    模型接口与协议类型
│   │   ├── dialect/                  模型输出到统一动作的转换
│   │   └── prompts/                  提示词与版本
│   ├── integration/                  外部工具与连接契约
│   │   ├── connection.go             租户连接、端点及凭据引用
│   │   ├── tool.go                   外部工具版本及输入输出
│   │   ├── registry.go               工具查找及授权可见性
│   │   ├── credential.go             凭据解析接口
│   │   └── repository.go             外部连接存储接口
│   ├── artifact/                     证据元数据、授权及存储接口
│   ├── audit/                        谁在什么范围做了什么
│   └── events/                       公共事件信封与订阅契约
│
├── adapters/                         核心接口的具体技术实现
│   ├── agentws/                      设备 WS 驱动、连接及回执匹配
│   ├── localdevice/                  单机运行时对设备能力的调用适配
│   ├── mcp/                          对外 MCP Server，别人调用我们
│   │   ├── server.go                 MCP 服务装配
│   │   ├── registry.go               工具注册与发现
│   │   ├── middleware.go             身份、限流和审计接入
│   │   ├── toolsets.go               工具集和可见性
│   │   ├── result.go                 结构化结果与错误转换
│   │   └── tools/                    设备、输入、观察、文件、任务等薄适配
│   ├── mcpclient/                    调用外部 MCP 工具
│   ├── httpapi/                      调用已配置的第三方 HTTP API
│   ├── functions/                    执行已注册的内部 Go 函数
│   ├── models/                       实际模型 HTTP/SDK 调用
│   ├── persistence/
│   │   ├── sqlstore/                 数据库访问实现
│   │   └── migrations/               有版本的数据库变更
│   ├── artifactstore/                本地证据存储；需要时扩展对象存储
│   ├── credentials/                  凭据加密、读取和轮换实现
│   ├── eventstream/                  事件推送及断线续传适配
│   └── telemetry/                    日志、指标和链路追踪
│
├── server/                           云端专有能力
│   ├── cmd/
│   │   ├── server/main.go            云端启动入口
│   │   ├── migrate/main.go           数据迁移入口
│   │   └── admin/main.go             初始化与管理入口
│   └── internal/
│       ├── app/                      依赖装配、启动、优雅关闭
│       ├── config/                   配置及启动检查
│       ├── api/                      HTTP API
│       ├── consolews/                控制台 WS、订阅和推送
│       ├── agentapi/                 设备认证、握手和连接接入
│       ├── callbacks/                第三方回调：认证、去重、结果关联
│       ├── identity/                 登录、用户、角色、租户和凭据授权
│       ├── campaign/                 批量任务创建、配对与结果汇总
│       ├── scheduler/                计划、补跑、到点触发及事务
│       ├── materials/                素材库及使用记录
│       ├── media/                    视频、缩略图、订阅和流控
│       │   └── webrtc/               WebRTC 实现
│       ├── release/                  内核制品、签名、灰度与回滚
│       ├── discovery/                云端服务发现
│       ├── site/                     公开展示及下载页面的托管
│       └── health/                   存活和就绪检查
│
├── agent/                            Android 手机设备程序
│   ├── cmd/agent/main.go             手机端启动入口
│   └── internal/
│       ├── app/                      参数、配置和能力装配
│       ├── kernel/                   设备运行内核
│       │   ├── session.go            连接、注册、重连
│       │   ├── dispatcher.go         命令分发与版本检查
│       │   ├── executor.go           执行调度和资源限制
│       │   ├── receipt.go            回执与结果查询
│       │   ├── dedup.go              重复请求处理
│       │   ├── ownership.go          控制代次检查
│       │   └── heartbeat.go          心跳及实际能力状态
│       ├── commands/                 协议命令到设备能力的桥接
│       ├── transport/                网络、写队列、二进制传输
│       ├── discovery/                服务发现
│       ├── selfupdate/               校验、切换、启动确认及回退
│       └── keepalive/                保活
│
├── device/                           可复用设备能力源码
│   ├── android/
│   │   ├── input/                    点击、滑动、按键、输入法
│   │   ├── capture/                  截图及视频采集
│   │   ├── ui/                       控件树及平台选择器
│   │   ├── images/                   图像处理和匹配，含对应 cgo 源码
│   │   ├── ocr/                      OCR
│   │   ├── yolo/                     检测，含独立 native 库构建
│   │   ├── app/                      应用管理
│   │   ├── info/                     设备信息、电源及状态
│   │   ├── files/                    文件与存储
│   │   ├── media/                    相册等媒体操作
│   │   ├── system/                   系统及 Shell 能力
│   │   ├── network/                  网络请求
│   │   ├── resources/                UiAutomation、采集等共享资源协调
│   │   ├── assets/                   库、模型、资源清单
│   │   └── bridge/                   Java 助手及通信
│   │       ├── java/                 Java 源码
│   │       ├── protocol/             Go 与 Java 的本地通信契约
│   │       └── assets/               构建生成的配套桥接资源
│   ├── ios/                          平台后端及驱动适配
│   │   ├── driver/
│   │   ├── wda/
│   │   ├── coredevice/
│   │   ├── trollstore/
│   │   └── activator/
│   └── esp32/                        硬件输入适配、工具及固件
│       ├── otg/
│       ├── ble/
│       └── common/
│
├── apps/                             各产品入口
│   ├── console/                      React 控制台
│   │   ├── src/
│   │   │   ├── app/                  路由、初始化、租户切换和布局
│   │   │   ├── features/
│   │   │   │   ├── devices/          设备列表、分组与详情
│   │   │   │   ├── control/          人工控制、接管和群控
│   │   │   │   ├── screen/           投屏与解码
│   │   │   │   ├── workflows/        流程、编辑和版本
│   │   │   │   ├── runs/             进度、操作记录及执行证据
│   │   │   │   ├── ai/               AI 任务与人工交互
│   │   │   │   ├── integrations/     第三方连接与工具配置
│   │   │   │   ├── schedules/        定时任务
│   │   │   │   ├── materials/        素材
│   │   │   │   └── admin/            用户、角色、租户和审计
│   │   │   ├── services/             HTTP/WS 与结构化错误处理
│   │   │   └── shared/               公共组件和工具
│   │   └── src-tauri/                桌面及 Android 控制端壳
│   ├── local-kernel/                 手机单机版 Go 启动入口
│   │   ├── cmd/kernel/main.go
│   │   └── internal/                 本地装配、身份、API、事件与配置
│   ├── android-cloud/                云控设备 APK 壳
│   ├── android-local/                单机版 APK
│   └── sdk/
│       ├── go/                       Go SDK 真实实现
│       ├── stub/                     自动生成的开发空壳
│       ├── cli/                      初始化、构建、部署和运行
│       ├── generators/               空壳及契约生成工具
│       ├── ide/                      VS Code、JetBrains 插件
│       ├── examples/                 用户项目示例
│       └── integration/              SDK 集成验证与说明
│
├── business/                         业务实现，不能混入通用内核
│   ├── apps/                         独立业务程序
│   ├── workflows/                    发布等具体流程模板
│   ├── profiles/                     平台规则与参数
│   └── verifiers/                    业务完成与结果核对
│
├── deploy/
│   ├── build/                        统一构建入口
│   ├── server/                       服务端部署
│   ├── client/                       控制台打包
│   ├── android/                      APK、Agent、安装与烧录包
│   ├── rom/                          ROM 注入、机型配置与刷机
│   ├── magisk/                       Magisk 自启模块
│   ├── network/                      frp、TURN、反向代理配置
│   └── manifests/                    制品、资源和兼容版本清单
│
├── tests/
│   ├── contract/                     协议、能力与接口一致性
│   ├── integration/                  服务和数据库联调
│   ├── e2e/                          MCP/API 到模拟设备的完整调用
│   ├── tenancy/                      租户、角色、资源范围与撤权
│   ├── recovery/                     断线、重启、取消与重复请求
│   └── fixtures/                     模拟设备、流程和数据
│
├── tools/
│   ├── diagnostics/                  日志、命令和设备诊断工具
│   ├── migration/                    历史数据及配置迁移
│   └── adb/                          现有 ADB 开发工具
├── third_party/
│   ├── adbkeyboard/
│   └── licenses/                     第三方来源和许可
├── docs/
│   ├── README.md                     文档入口
│   ├── v2/                           当前重构评审工作区，评审结束前保留
│   ├── architecture/                 已确认架构
│   ├── proposals/                    待评审方案
│   ├── decisions/                    架构决策与原因
│   ├── contracts/                    协议、错误码和兼容规则
│   ├── development/                  开发与扩展指南
│   ├── deployment/                   部署和升级
│   ├── operations/                   排查、备份和恢复
│   ├── product/                      功能与交互
│   └── references/                   外部及历史参考资料
└── .github/workflows/                检查、构建及制品发布
```

## 4. 几个最容易放错的位置

| 容易混淆的目录 | 界限 |
|---|---|
| core/devices 与 device/android | 前者管理手机身份和控制权，后者真正调用 Android 能力 |
| core/operation 与 core/execution | 前者执行一次动作，后者管理由多个动作组成的持续任务 |
| protocol 与 capability | 前者描述如何通信，后者描述能力的参数、结果与执行属性 |
| core/events 与 core/audit | 前者传达执行变化，后者保存操作者、授权和关键行为证据 |
| adapters/mcp 与 adapters/mcpclient | 前者别人调用我们，后者我们调用外部工具 |
| core/integration 与 adapters/httpapi | 前者管理连接和工具契约，后者完成具体网络请求 |
| core/ai/model 与 adapters/models | 前者定义模型调用契约，后者实现厂商协议与网络调用 |
| server/internal/agentapi 与 adapters/agentws | 前者接入并认证设备，后者实现已认证连接上的设备驱动 |
| core/workflow 与 business/workflows | 前者解释通用流程，后者存具体平台业务 |
| core/identity 与 server/internal/identity | 前者提供共用身份授权契约，后者实现云端账号、登录、角色管理 |

## 5. 依赖规则与 Go 模块约束

```text
protocol / capability                 公共契约，不依赖 core、server 或 agent
core                                  应用核心及所需接口
adapters                              实现 core 接口，依赖公共契约
server / apps/local-kernel             装配 core 与 adapters
agent                                 依赖公共契约和 device/android
SDK                                   依赖公共类型及设备能力
device/android                        不依赖云端服务或 AI 编排
```

- core 不导入 server、apps、adapters 的具体实现。需要的存储、驱动、模型接口由消费模块定义。
- core 的模块相互依赖保持单向。例如 execution 定义执行器接口，由 workflow、ai 实现，不能双方互相 import。
- 共享业务代码不放 server/internal 或 agent/internal，否则外部单机入口与 SDK 无法导入。
- Android cgo 的 .c/.cpp 留在其 Go 包目录；Java 助手和独立 .so 采用明确构建步骤，不随意移动编译输入。
- 一层目录不等于一个 go.mod，也不等于独立服务。迁移前先验证 Go 模块依赖图与各发布入口的构建范围。
- 使用 go.work 方便本地开发，同时验证独立交付入口不依赖开发机绝对路径或未发布的本地替换。
- SDK 的 stub、打包资源是生成物；实际能力只维护一份源码，并验证生成物与源码版本一致。
- Go 操作、事件、工具契约共享不代表把数据库行结构直接作为对外 API。

## 6. 多租户与记录的归属

| 内容 | 归属位置 | 必须遵守 |
|---|---|---|
| 可信身份 | core/identity；云端身份实现在 server | 不采信模型或请求参数中的租户身份 |
| 设备控制权 | core/devices | 租户、资源范围与控制代次共同校验 |
| 任务及操作记录 | core/execution、operation | 保存原始租户归属、发起者及执行身份 |
| 流程及素材 | core/workflow、server/materials | 租户隔离，公共模板显式发布和引用 |
| 第三方连接和密钥 | core/integration、adapters/credentials | 按租户授权；流程仅保存凭据引用 |
| 实时日志与历史记录 | core/events、eventstream、consolews | 发送前授权；无设备 ID 不代表全局可见 |
| 截图和证据 | core/artifact、artifactstore | 查询、下载、导出均授权；保留期限与容量受控 |
| 审计 | core/audit 及持久化适配 | 日志脱敏；关键审计失败有明确处理策略 |
| 缓存和幂等 | 各自所属服务 | 键包含租户及资源范围；禁止跨租户复用结果 |

不要求每次点击都完整持久化底层 touch move。操作记录按业务动作聚合；高频调试日志可以采样，关键状态与审计不能靠采样保存。
设备转租后，旧日志和证据不按设备当前租户重新分配；新租户不能继承旧租户历史。
首期已发现的历史日志补发无过滤、空 deviceID 全局广播、同租户设备范围过滤不足，需要纳入 tenancy 测试；本轮尚未修复代码。

## 7. 当前目录迁移映射

| 当前目录/内容 | 目标位置 | 迁移性质与注意事项 |
|---|---|---|
| agent/main.go | agent/cmd/agent + internal/app | 拆入口与装配 |
| agent/core | agent/internal/kernel + protocol | 协议、连接、分发分离 |
| agent/commands | agent/internal/commands | 保留桥接职责，统一回执和取消 |
| agent/transport、discovery、keepalive、selfupdate | agent/internal 对应目录 | 保留行为，适配生命周期 |
| agent/motion | device/android/input | 需要更新 cgo 与 SDK 引用 |
| agent/capture、uiacc、images、ppocr、yolo | device/android 对应能力 | 采集与资源互斥需同时核对 |
| agent/app、device | device/android/app、info | 平台能力单一源码 |
| agent/files、storages | device/android/files | 合并前核对 API 语义 |
| agent/system、shell、https、media | device/android/system、network、media | 分别归属，不机械拼包 |
| agent/utils、resources、assets_dex.go | device/android/bridge、assets 及装配 | 核对 utils.dex 与原生库版本 |
| agent/pausegate | kernel 或共享资源协调 | 先区分任务暂停与能力互斥，不能直接整包搬移 |
| agent/webrtc | device/android/capture 下的平台媒体实现 | 仅保留设备侧职责 |
| server/proto 与 agent 中重复消息 | protocol | 先兼容迁移，不能直接改断旧设备 |
| 工具、权限等多处能力元数据 | capability + 对应适配映射 | 工具不与设备命令强制一对一 |
| server/main.go | server/cmd、internal/app、api、agentapi 等 | 必须按职责拆分 |
| server/hub | core/devices、adapters/agentws、server/media、events | 注册表、驱动、媒体、日志分别迁移 |
| server/router | server/internal/consolews + core 应用服务 | 路由不再直接绕过执行服务 |
| server/tasks、dispatch/queue | core/execution | 合并状态语义，不只移动文件 |
| server/dispatch 的配对及批次组装 | server/internal/campaign | 通用批量分配保留；业务平台规则移出 |
| server/flows | core/workflow | 流程模型、展开与执行 |
| server/flows/templates | business/workflows | 业务模板保留来源及兼容转换 |
| server/brain、agentv2、automation | core/ai + 对应能力/业务模块 | 先对照功能与行为，再逐条收敛 |
| server/mcp | adapters/mcp | 保留工具兼容，handler 薄适配 |
| server/perm | core/identity、capability、云端 identity | 权限判断与映射分别归属 |
| server/store | adapters/persistence | 业务存储接口由消费模块定义 |
| server/materials | server/internal/materials | 增加租户边界 |
| server/kernel | server/internal/release | 发布管理，与设备运行内核区分 |
| server/webrtc | server/internal/media/webrtc | 云端媒体职责 |
| server/discovery | server/internal/discovery | 按云端发布形态核对 |
| server/webapp | apps/console | 源码及 Tauri 构建一起迁移 |
| server/web | 控制台构建输出或历史前端 | 核对构建脚本与运行入口后定，不能误删部署资源 |
| server/site | server/internal/site | 明确公开内容与受授权下载入口 |
| server/cmd/* | 新 cmd 或 tools/diagnostics | 各命令逐项核对，保留 headless/brain 等实际用途 |
| local-kernel | apps/local-kernel | 改为共享 core，不复制云端处理逻辑 |
| locaAgent | apps/android-local | 单机 APK |
| AutoAgent | apps/android-cloud | 云控设备壳 |
| AutoGo-APK | 待确认：android-cloud 或历史参考 | 先核对与 AutoAgent 的功能差异 |
| agent-sdk/sdk、stub | apps/sdk/go、stub | 真实实现与生成物保持边界 |
| agent-sdk/agov、IDE、tools、testdemoSDK、integration | apps/sdk 对应目录 | 生成、构建、资源路径一起调整 |
| biz | business/apps、profiles、workflows | 保留独立业务边界 |
| agent-ios | device/ios | 保留已实现/未实现能力状态 |
| agent-esp32S3 | device/esp32 | 固件、工具与说明一起迁移 |
| agentRom、deploy-rom | deploy/rom | 构建工具、部署载荷与机型配置分清 |
| magisk-module | deploy/magisk | 打包资源引用一起调整 |
| deploy-phone、flash | deploy/android | 安装器和烧录包入口统一 |
| deploy-server | deploy/server、network、build | 部署静态文件与源码边界明确 |
| client-portable | deploy/client | 便携包构建 |
| frp | deploy/network | 配置模板；实际凭据不随仓库迁移 |
| mock | tests 或 tools/diagnostics | 有断言的验证与人工调试程序分开 |
| tools/adb | tools/adb | 构建时从明确资源清单取用 |
| third_party/adbkeyboard | third_party/adbkeyboard | 保留来源与许可 |
| locate-adapter | 待确认：模型适配或独立辅助服务 | 先核对是否仍被调用，不能凭语言判断删除 |
| android-agent/AutoGo | 待确认的历史工程 | 先核对运行/构建引用；确认后再归档 |
| design、handbook、docs/memory、HANDOFF.md | docs 对应分类 | 保留历史日期和状态，避免旧决定冒充现行规范 |
| docs/API、ios、autoglm 等参考资料 | docs/references 或 contracts | 自有契约与外部资料分别标记 |
| 根目录 .bat/.ps1 与 code-workspace | deploy/build、tools 及新工作区 | 入口可保留兼容包装；路径变更需要验证 |

## 8. 目录迁移的实施顺序

1. 文档：完成本文，确认未决目录及依赖关系。
2. 公共契约：协议与能力提取，保留旧设备兼容。
3. 设备能力：提取 device/android，验证 Agent、SDK、单机的构建及资源引用。
4. 统一应用服务：设备、操作、运行；补上多租户授权与记录。
5. 入口接入：WS、MCP、HTTP、AI、固定流程逐条切换，不允许两套状态同时权威。
6. 云端功能和产品入口：批次、定时、前端、APK、部署脚本随依赖迁移。
7. 历史清理：只有替代链路验收、构建引用清除并可回退后才归档。

每一步都有可运行入口。回退方案需同时考虑代码、协议、数据库和制品版本，不承诺仅回滚 Git 就能恢复。

## 9. 本阶段完成标准与后续设计

本阶段交付：目标目录、职责边界、依赖规则、多租户归属、全部现有一级目录的迁移去向及未决项。
本阶段不宣称完成：实际重构、功能实现、真机验证、对外兼容或数据迁移。

开始移动代码之前，仍需补齐：

- Go 模块依赖图及云端、Agent、单机、SDK 的独立构建矩阵。
- 身份、Run、Operation、ControlSession 的接口及状态转换。
- 事务、幂等、迟到回执、撤权、回调与故障恢复规则。
- 数据模型、迁移和兼容清单。
- 新增能力、模型和第三方工具各自的扩展示例。

树中核心目录表示确定的职责边界；文件拆分和未实现适配器在专项设计中收敛。不能用占位目录代替功能设计。
