# iOS SDK 接入 v2 Agent 完整方案

日期：2026-11-12。状态：设计待实施；本文件不代表 iOS 已接入云控。

## 1. 目标与备份基线

目标是让同一个云控平台管理 Android 和 iOS。SDK 负责设备能力，Agent 负责连接、命令、执行和资源管理，服务端继续负责租户、会话、任务与媒体转发。第一阶段先实现 iOS 上线和视频投屏，后续分批开放操作与自动化。

已通过 fetch 确认 Gitee v2 与本地 HEAD 一致，并创建、推送及核对以下 annotated tag：

| 项目 | 值 |
| --- | --- |
| 仓库 | https://gitee.com/Lovely_Rabbit/agent-cgo.git |
| 备份标签 | backup/v2-before-ios-agent-20261112 |
| 实际代码提交 | 8cc7c0c8ada46addab8e61043e7d71a9cdfb2ed3 |
| 标签对象 | 799404e3548173194dddf867e6981b98f9bab6dc |

这是 Gitee 已提交代码的回退点，不包含本机已有未提交修改、未跟踪样本、数据库、服务器配置、密钥和已安装 IPA。已有本地修改不删除、不覆盖、不混入本次提交。后续 frpc 源码修复在此基线之后提交，与 iOS Agent 业务接入分别说明。

建议后续实施使用 `feature/ios-agent-integration` 分支，按阶段提交，Android 回归通过后再合并 v2。标签保持不动。

## 2. 当前事实和设计边界

- `v2/sdk/ios/` 是 iOS 能力源码，独立于 Android SDK，不引入租户或云控业务依赖。
- `v2/ios/sdk/ios/` 是 Apple 构建镜像，不是另一套实现；修改必须同步，避免两份逻辑分叉。
- `v2/ios/cmd/ioshost/` 是现有 C ABI 装配入口，ObjC 宿主加载 Go SDK 动态库；这个入口可以装配 Agent，但 SDK 包不能反向 import Agent。
- `v2/agent/core/core.go` 仍直接依赖 Android `sdk/capture`、`sdk/device`：注册、心跳、缩略图和默认视频源需要抽离平台依赖。
- `v2/agent/commands/capture_cmds.go` 仍使用 Android 屏幕尺寸、编码设置；不能直接作为 iOS 实现。
- `v2/agent/webrtc/publisher.go`、transport 和现有服务端媒体网关可以评估复用；需处理 H.264 完整帧边界，不能直接认定格式相同就没有问题。
- 现有设备注册主要包含 androidVer，需补充平台、系统版本和实际能力，不按型号字符串猜平台。
- 用户提供的真机结果证实部分截图、AX 和注入成功；70 项探针中的参数拒绝、跳过、入口存在均不能算作实际业务能力通过。连续视频、跨 App、后台和长稳仍需专项验收。
- 不加载参考样本闭源 libgoeval.dylib，不使用其 frpc 成品作为我们的实现。开源和预编译依赖分别登记来源、许可证、摘要和验证范围。

## 3. 最终依赖关系

```text
MCP / JS 工作流 / Python 客户端 / 定时任务 / 控制台
                         │
                 现有服务端执行治理
            租户 → 设备 Session → 排队 → Operation
                         │
                现有 Agent WS 协议与回执
                         │
                   平台无关 Agent
              连接 / 分发 / 日志 / 媒体发布
                         │
                   小型平台能力接口
                 ┌───────┴────────┐
             Android 适配       iOS 适配
                 │                │
          现有 Android SDK     v2/sdk/ios
```

只在启动装配处选择平台实现。命令处理器按能力调用，不在每个命令内增加 `if ios`。Android 专有能力只在 Android 入口注册；iOS 不支持的命令明确拒绝，不能静默模拟成功。

不是建立覆盖所有平台的巨型 SDK 接口。先抽出 DeviceInfo、Screenshot、VideoSource，再逐步增加 Touch、TextInput、Application、UITree 等小接口，命令只声明自己需要的依赖。

## 4. 运行载体与后台：先验证再承诺

2026-11-12 补充：宿主已新增统一后台音频运行需求管理，并接入视频、调试服务、worker、宿主 JS 和 frpc 生命周期。实现及仍待验收范围见 [后台运行专项梳理](ios-background-runtime.md)。这不是生产 Agent 独立常驻进程的完成声明，以下载体/后台验收门槛仍有效。

第一轮使用现有 ObjC 宿主和唯一的 Go 动态库，由 `cmd/ioshost` 装配 iOS Agent，提供 agent.start/status/stop 的宿主控制入口。这样复用当前已验证的 UIKit 主线程、SDK 加载和签名链路，先验证前台视频闭环。云控连接逻辑位于 Agent 包，不放入 SDK 能力包。

同一进程不能为了插件化再加载第二个独立 Go runtime。现有 SDK 动态库的 C ABI、版本状态和健康探针保留；新增装配能力与 SDK 共用一次构建和一次加载。

前台闭环后，必须单独验证切换 App、锁屏和后台暂停。新 goroutine、后台线程、普通后台任务、单独 spawn 均不自动保证 iOS 常驻。禁止用无限重拉掩盖系统限制。

若宿主退后台会暂停，生产路线再增加独立 `cmd/iosagent` 执行体，由宿主管理启动、停止和状态。执行体需有正确的原生初始化/事件循环、签名与运行身份，复用平台接口和 SDK；对截图、AX、IOHID、视频和前台方向分别在该进程验收。设备环境不支持时显示限制，不能宣称全系统保活成功。该项是生产长期自动化的发布门槛。

宿主、Agent、脚本 worker 的职责与进程身份需要明确：Agent 是常驻连接和设备动作入口，脚本 worker 是受控任务，调试接口不是第二个绕过执行治理的生产控制入口。

## 5. 设备注册、鉴权与能力

新增注册信息建议包含 platform=ios/android、osVersion、agentVersion、sdkVersion、architecture、显示尺寸/方向、协议版本及 capability 清单。字段名称在实施时统一写入 protocol，不由前后端各自手写一份。

- 设备 ID 使用注册后持久化的身份，不使用随机连接 ID、IP 或易变化的型号；IDFV 等标识的重装变化要明确处理，不能保证永不变化。
- 租户和用户归属由服务端验证设备凭据后绑定，不信任设备自行申报 tenantId。
- 每次连接有新的 connection sessionId，旧连接不能覆盖新连接状态；它与业务 Device Session 是不同概念。
- commands 表示已注册的协议命令；capability 表示平台支持情况；实际启动/授权失败仍通过错误上报，不能只看探针布尔值。
- 不支持的能力、未验证、暂时失败、实际可用分别展示；第一阶段仅开放真实接入的媒体与观测命令。
- 生产使用现有可撤销设备凭据与 WSS。调试 token、frps token、用户登录 token、设备接入 token 分开；不把固定调试口令用于生产云控。
- 设备列表、缓存、数据库、详情 API 和前端类型一起增加平台字段。数据库采用可回退的增量迁移；已有 Android 设备的回填依据原记录，缺失来源记录不能盲猜成 iOS。

## 6. 第一阶段：先接视频

```text
云控台打开投屏
 → 服务端校验租户、设备和媒体访问权限
 → WS 下发 video_start
 → iOS Agent 调 sdk/ios/video.Start
 → 原生采集 + VideoToolbox 编码
 → 读取完整 Annex B H.264 Packet
 → 现有 WebRTC 发布端
 → 现有服务端媒体网关
 → 浏览器播放器显示首帧
```

WS 承担注册、心跳、视频命令和 WebRTC 信令；WebRTC 承担正式视频媒体。frpc 用于调试访问，不是云控上线或投屏的必经通道。Agent 主动向服务端建立连接，不要求电脑直连手机端口。WebRTC 网络不通时需要明确诊断 STUN/TURN、防火墙及媒体路径，不能以 WS 在线冒充媒体连通。

首批命令：video_start、video_stop、video_key、video_cfg、webrtc_answer、webrtc_ice。以上已核对 agent/commands/capture_cmds.go 的注册表；码率通过 video_cfg 下发，不新增 video_bitrate 同义命令。

### 视频契约

| 项目 | 设计要求 |
| --- | --- |
| 数据 | 每个 iOS Packet 是完整访问单元，不能把每个 VCL NAL 都当成一帧 |
| 时间 | SDK PTS 为 time.Duration，由微秒生成；转换到发布端 ptsUs 时只转换一次；每次启动重置时间基准 |
| 新观众 | 请求 IDR；关键帧包含 SPS/PPS，协商完成后仍需有效首帧 |
| 格式 | iOS 当前 Baseline、实时编码、禁用帧重排；核对 SDP profile/packetization、RTP 打包与浏览器解码 |
| 队列 | 限制字节数并增加时长预算；落后时清理 GOP、请求关键帧，不能只靠大缓冲防卡顿 |
| 背压 | 编码读取与网络写入隔离；媒体阻塞不能占住命令处理或控制 socket 锁 |
| 屏幕 | 保存自然像素、显示方向、scale、当前编码宽高；转屏重配后从新关键帧恢复 |
| 缩略图 | 投屏与缩略图协调采集资源；不再独立高频截图造成重复负载 |
| 控制 | 运行中码率调整、请求关键帧、停止使用独立短超时；出错返回真实原因 |
| 生命周期 | 一台设备一个采集/编码所有者，多观众在服务端分发；断线、停止和失败清理编码器/track/PC |
| 内容限制 | 锁屏或受保护画面可能黑屏；不将系统内容保护当作网络故障无限重启 |

现有 SDK 缓冲默认 4 MiB，在 1 Mbps 时理论上可容纳很长积压，不能把“有字节上限”当作“低延迟已保证”。先以 maxSize=960、15 FPS、约 1 Mbps 为联调起点，再按真机与网络调整，不直接上最高分辨率/帧率。

Publisher 保留 Android 原数据入口，同时新增明确的完整访问单元入口或适配器。先测 Android 分片输入和 iOS 完整帧两种情况，避免此次修复破坏安卓。

UI 区分：设备在线、正在启动采集、媒体协商、等待关键帧、浏览器已解码、已停止/失败。采集无帧、编码失败、ICE 失败、无 RTP、解码失败分别给原因。

## 7. 后续全部能力的接入矩阵

下表“SDK 有代码”不代表云控已实现或全部真机通过。

| 能力 | iOS SDK 来源 | Agent/服务端接入 | 限制与验收 |
| --- | --- | --- | --- |
| 型号、系统、电量、显示 | device、system | 注册、心跳、设备详情 | 信息缺失不能编造为 0 或 Android 版本 |
| 视频 | video、native/video_ios.m | 视频命令、WebRTC、观众管理 | 连续编码、首帧、转屏、限速、后台 |
| 单张截图 | capture | 现有截图协议、AI 观测、成果附件 | 真实图像、尺寸、方向、超时、内容保护 |
| 点击/长按/滑动/多指 | motion | 共同手势协议转 iOS 轨迹 | 坐标单位转换、取消抬手、旋转、部分执行 |
| 输入/系统按键 | ime、device | 文本与按键命令 | 中文、组合字符、焦点、部分输入失败；无 Android IME 安装动作 |
| AX 节点/查询 | uiacc | 统一节点 DTO、查询与观测 | 跨 App、刷新、资源释放；禁止缓存无效节点继续点击 |
| 启动/前台/安装 | app、apkctl | 应用命令和前台验证 | 使用 bundleId；IPA/DEB 与 Android APK 不混用，安装工具能力按环境声明 |
| 锁屏/亮度/唤醒 | device、system | 系统操作命令 | 唤醒不是密码解锁，不复用 Android 解锁脚本 |
| 图像/找色/识别 | images、opencv、ppocr、yolo、dotocr | 识别命令、模型与资源配置 | 模型/原生库独立交付，校验平台和 ABI，不复用 Android .so |
| 文件与存储 | files、storages、https | 任务沙箱、附件和素材传输 | Documents 根目录、配额、上传校验、路径穿越与生命周期 |
| 固定脚本/AI/混合工作流 | 云端现有执行器 + iOS 动作适配 | 继续使用现有工具和 Session | 不支持的 Android 工具提前拒绝，不让 AI 猜不存在的能力 |
| 本地 Go/JS 脚本 | script、apkctl | 后续显式增加受控任务能力 | 与云端 JS 工作流是两种环境；内置权限、版本、取消、隔离分别设计 |
| HUD/ImGui/宿主 UI | hud、imgui、console | 默认不作为云控公共动作 | 依赖自身场景，不能当作已实现全局悬浮窗 |
| 调试/隧道 | selftest、tunnel、debugapi | 维护入口、日志下载 | 默认不暴露生产控制能力，不代替云控鉴权和审计 |
| 升级 | update、现有 Agent 升级治理 | 单独的 iOS 包类型和版本策略 | 平台/架构/签名、健康确认、回退和升级中任务策略 |

Android 专有 root shell、DEX、ADB、输入法安装、ROM/Magisk、驱动管理不映射成 iOS 功能。平台相同用途可以共享对外语义，但无对应能力就返回 unsupported。

## 8. 操作执行、Session 与任务队列

继续使用当前租户、设备 Session、排队、写凭据/栅栏、执行日志和回执。iOS 不另做一套抢设备锁。

1. 人工、MCP、工作流和定时任务先经过服务端相同的权限和排队入口。
2. 同一任务连续动作继承 run/session，不能每步重新抢占设备导致自锁。
3. 同一设备写动作串行；不同设备可并行。多设备任务仍保留每台设备独立状态和失败原因。
4. 视频是观测资源，不应默认占据业务写会话，但仍受媒体授权、并发和设备负载策略控制。
5. 指令未开始、确定失败、执行中、返回、结果未知分清；原生动作可能已经提交时映射 unknown，不自动重放点击/输入/发布。
6. journal、写栅栏、端点配置必须放原生解析的可写数据目录，不能依赖当前目录或 App 包路径；需要检验 iOS 现有文件锁实现。
7. 网络重连不清除设备端执行证据；取消先停止新动作并等待执行退出，不能直接释放锁造成两个动作同时执行。

SDK ErrUnsupported/Invalid/Busy/Unavailable/Timeout/Unknown/Closed 映射结构化错误类别，而非按中文字符串猜重试。Timeout 必须结合动作是否已开始分类。

## 9. MCP、JS、Python、AI 与素材

对外继续以 deviceId 选择设备；服务端根据登记能力路由。通用点击、截图、输入等工具尽量保持同一语义。现有脚本若使用 Android 包名、ADB、坐标或输入法等平台专用内容，需要迁移；不能承诺所有 Android 脚本无需修改。

MCP 工具清单和参数的单一来源保持现有设计，不为 iOS 再手写一整份工具表。AI 只看到当前设备允许的工具，平台专用工具显式命名/限制。JS 和 Python 示例分别补 iOS 用法，不强制改变 HTTP/MCP 调用方式。

素材继续使用服务端素材库；下载、校验、导入相册、App 发布分别确认。iOS 文件下载成功不等于照片已经进入相册，也不等于发布成功。成果中心、截图证据和运行记录沿用现有数据库与存储接口，不另外建立 iOS 专属结果表。

## 10. 数据、隔离与可观测性

- 数据库增量扩展设备平台/版本和能力快照，具体字段先核对现有表和迁移，禁止直接改生产表后不留迁移。
- 视频帧默认不落数据库或日志；运行状态、失败原因、关键诊断和审计写现有体系。录像是单独功能，需要配额、权限、保留期和对象存储。
- 宿主和 Agent 日志包含 deviceId、connectionId、runId/operationId（适用时）、mediaSessionId、版本、错误类别；不打印令牌、用户输入正文或整帧 Base64。
- 媒体指标包括采集/编码/发送/接收/解码帧数、FPS、码率、队列年龄、丢帧、关键帧、RTT、丢包与 ICE 状态。跨端时钟不一致时不以时间戳直接计算单向延迟。
- 服务端内存会话、媒体凭据、订阅及旧连接失效继续走现有租户隔离。撤销账号/设备后主动断开媒体，不仅禁止下一次打开。
- 缩略图、截图、AX 和视频的采集优先级明确，默认控制动作优先，避免媒体把命令队列拖慢。

## 11. 热更新与发布

Android 的 Linux ELF/bin 更新不能直接用于 iOS Mach-O/dylib。SDK 版本与 Agent 组合产物必须有兼容关系；更新后重启/重新注册才确认云控健康，不能只凭文件下载或 SDK health 成功就认定 Agent 上线。

保持当前不在进程内卸载 Go runtime 的原则，使用不可变版本目录、摘要核验、候选启动、健康确认和回退。升级前明确排队任务、正在执行任务和视频的处理：排队可等待，写动作未确认结束不得切换，媒体先释放后重建。

包类型至少区分 ios-device/ios-simulator、arm64、host/SDK/Agent。所有独立执行体在签名前设置权限，发布后验证 IPA 权限和依赖；执行文件和原生库列出来源/许可证。参考成品不允许作为隐藏回退。

frpc 是独立开源依赖，不是 Agent 视频接入的组成部分。当前将官方源码入库并校验，不再临时 clone；它的构建/穿透验收另见 [frpc 配置与故障记录](../ios-frp-settings.md)。

## 12. 建议新增目录与改动清单

以下为目标设计，不表示目录已创建。优先改最小边界，不搬动 Android SDK。

```text
v2/
├── agent/
│   ├── platform/                 新增：小接口、公共设备/视频数据契约
│   ├── platforms/
│   │   ├── android/              新增：现有 SDK 的薄适配，保持既有行为
│   │   └── ios/                  新增：iOS 能力适配、错误/坐标转换
│   ├── commands/                 分离共同媒体命令与 Android 专用命令注册
│   ├── core/                     注入设备信息、采集、路径；保留执行治理
│   ├── transport/                复用，核对 iOS 编译与存储依赖
│   ├── webrtc/                   复用，增加完整帧输入约定和诊断
│   └── cmd/iosagent/             后续后台路线需要时增加，不是首轮前台前提
├── sdk/ios/                      保留能力边界，按联调修缺陷
├── ios/
│   ├── cmd/ioshost/              装配 Agent；C ABI 控制入口
│   ├── host/ios/Sources/         服务器/设备凭据配置、启停、状态与生命周期
│   ├── sdk/ios/                  同步构建镜像，禁止独立维护业务逻辑
│   └── .github/workflows/        云控装配与产物构建、签名、权限检查
├── protocol/                     平台、能力、媒体元数据与注册消息
├── core/devices/                 设备领域字段按需要扩展
├── adapters/agentws/             登记、心跳、能力校验与媒体信令
├── adapters/media/               共用发布订阅和撤权，补状态诊断
├── adapters/persistence/sqlstore/ 平台字段、能力快照、增量迁移与回退兼容
├── server/internal/              设备 API、consolews、应用装配按实际引用修改
└── apps/console/src/features/    设备类型、平台功能可见性、投屏阶段和错误
```

关键实际文件：agent/core/core.go、agent/core/endpoints.go、agent/core/execution.go、agent/core/command_lanes.go、agent/commands/capture_cmds.go、agent/webrtc/publisher.go、protocol/messages.go、protocol/capabilities.go、adapters/agentws/hub.go、adapters/agentws/video.go、adapters/agentws/webrtc_bridge.go、adapters/media/gateway.go、adapters/persistence/sqlstore/device_registration.go、adapters/persistence/sqlstore/migrate.go。前端首先检查 features/screen/useWebRTC.ts、videoWorker.ts、VideoSettings.tsx 和 features/devices/DeviceGrid.tsx；共享类型及 API 服务跟随引用检查，不凭空指定不存在文件。

不复用另一套 `v2/device/ios/driver` 的 WDA/CoreDevice 控制路径作为本次手机内原生 SDK 的必经层。两种部署形态如需同时支持，在明确适配边界后共用能力契约，不能重复发送同一动作。

独立 GitHub Apple 构建仓目前只有 iOS 构建相关源码；接入 Agent 后还需明确同步 agent/platform、platforms/ios、core、transport、webrtc、protocol 及其必要依赖。通过显式同步清单与构建检查发现漏项，不把整个服务端依赖塞进手机。

## 13. 实施阶段与验收

| 阶段 | 范围 | 完成判据 |
| --- | --- | --- |
| P0 | 备份与基线 | Gitee 标签可拉取、工作区修改保留、设计可审阅 |
| P1 | 平台接口与上线 | Android 无行为变化；iOS 注册、鉴权、心跳、平台展示和撤权通过 |
| P2 | 前台视频 | 真机连续编码、云端收到 RTP、浏览器解码、关闭释放、重复开关成功 |
| P3 | 视频可靠性/后台 | 转屏、多观众、限速、断网重连、切换 App、锁屏分别验收；限制明确 |
| P4 | 基础动作与观测 | 截图/点击/滑动/输入/应用/AX 接入相同 Session、回执与取消体系 |
| P5 | 工作流与高级能力 | MCP/JS/Python、定时、AI、素材、识别与成果证据逐项验收 |
| P6 | 生产维护 | 升级/回退、任务恢复、租户隔离、长稳和发布清单闭环 |

初始视频测试矩阵：单观众、第二观众加入、快速开关、空闲后重开、静态页面/快速滚动、横竖屏、Wi-Fi 切换、弱网、服务器重启、设备凭据撤销。正常画面与受保护画面分别记录。目标可先设正常网络首帧约 3 秒内、交互画面延迟约 500 ms 内、连续 30 分钟无持续积压，作为待实测目标而非已承诺指标。

必须同时回归 Android 投屏、手势、写会话、定时任务与重复任务，不能只验证 iOS 出图。模拟器负责编译、协议和基本逻辑，真机负责跨 App、权限、后台、编码效果和输入生效。

## 14. 回退方案

代码回退先在新 worktree 检查基线，不在存在用户修改的目录执行 reset --hard：

```powershell
git fetch origin --tags
git worktree add --detach D:\work\ttt\agent-cgo-before-ios backup/v2-before-ios-agent-20261112
```

路径需不存在，且该命令只用于取出基线副本。生产回退使用已验收的服务端/前端和设备安装包；Git 标签本身不能恢复已部署二进制或数据库。iOS 接入按独立提交回退，不连带撤销后续独立 frpc 修复。

数据库初期只增字段/表、保留旧读取所需内容，避免删列改义。升级前单独备份数据库与配置；新版本写入后的数据兼容性要验证，不盲目执行破坏性 down migration。设备热更新保留上一健康版本，服务端/设备协议增量扩展，回退时未确认动作先核对而非重放。

## 15. 当前结论

整体路线可行：复用云控执行治理和媒体链路，新增小型平台适配，SDK 保持独立。最需要先验证的是连续视频、完整帧协议、平台依赖抽离和后台运行环境。第一步不是开放全部命令，而是用真实 iOS 设备打通上线与视频闭环；本文件仅完成备份记录和实施设计，不代表上述 Agent 接入已实现。
