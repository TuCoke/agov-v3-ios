# v2 实际目录与迁移状态

更新：2026-11-06（补充通用成果中心；其他迁移说明保留原核查结论）。代码根目录是仓库下的 `v2/`；旧目录保留。

此处列实际源码布局，不把尚未实现的目录画成已经完成。原完整规划保存在 [proposals/directory-target-original.md](proposals/directory-target-original.md)，代码缺项见 [implementation-status.md](implementation-status.md)。

```text
agent-cgo/
├── 原有全部目录                      保留，本轮没有删除旧代码
├── .github/workflows/v2-build.yml    手动触发的新版编译工作流
└── v2/
    ├── go.mod / go.sum / go.work     独立 autogov1/v2 模块及工作区
    ├── README.md / CONTRIBUTING.md
    ├── protocol/                    公共通信、能力协商、参数校验
    │   └── compat/                  迁入代码使用的协议别名
    ├── capability/
    │   ├── definitions/             设备参数 Schema 和能力定义
    │   └── schema.go                共用 JSON Schema 校验
    ├── core/
    │   ├── identity/access/         租户、角色、资源范围及权限映射
    │   ├── devices/                 控制会话、设备驱动接口及未知隔离契约
    │   ├── operation/               统一动作、幂等、并发与加密结果存储契约
    │   ├── execution/
    │   │   ├── dispatch/            持久派发、租约、挂起等待接续及注册处理器
    │   │   ├── tasks/               迁入的旧任务编排
    │   │   └── verification_job.go  持久后台核对计划、预约及轮次关联
    │   ├── workflow/
    │   │   ├── engine/              流程执行、条件、工具、加密检查点与等待接续
    │   │   ├── revision.go          不可变内容版本
    │   │   └── wait.go              人工/回调等待服务
    │   ├── scheduling/              调度定义、cron、时区和工作日历
    │   ├── ai/                      AI 决策、反思、记忆、模型与工具接口
    │   ├── integration/             工具配置和凭据引用契约
    │   ├── results/                 通用成果、分类、资料与归档配置契约
    │   ├── artifact/                证据、摘要和过期清理
    │   │   └── materials/           素材仓库契约、租户视图与旧文件迁移读取
    │   ├── audit/                   操作审计及诊断日志契约
    │   └── events/                  事件续传契约
    ├── adapters/
    │   ├── agentws/                 设备 WS、来源连接校验及回执匹配
    │   ├── localdevice/             单机身份与接入校验
    │   ├── mcp/                     对外 MCP 服务与统一工具入口
    │   ├── mcpclient/               外部 MCP 调用
    │   ├── httpapi/                 第三方 HTTP 调用
    │   ├── jsrunner/                平台 JS 模板、受控工具桥及独立进程生命周期
    │   ├── functions/               内部 Go 函数注册
    │   ├── integration/             集成配置与适配装配
    │   ├── models/                  模型 HTTP 协议
    │   ├── persistence/
    │   │   ├── sqlstore/            SQL 仓库、事务、租约及加密日志
    │   │   │   └── results.go       成果三表、私有归属、幂等与运行结果投影
    │   │   └── migrations/          原有 MySQL / SQLite 迁移定义
    │   ├── artifactstore/           共享证据后端与旧私有文件兼容读取
    │   ├── credentials/             运行时凭据解析
    │   ├── eventstream/             数据库事件 SSE 续传
    │   ├── telemetry/               HTTP 指标和请求关联标识
    │   ├── media/                   WebRTC 服务端适配
    │   ├── discovery/               服务发现
    │   ├── legacyvision/            旧识别链路的兼容实现
    │   └── legacyagent/             旧实验实现，尚待彻底收敛
    ├── server/
    │   ├── cmd/                     server、migrate、material-import、rotate-key 等入口
    │   ├── internal/
    │   │   ├── app/                 装配、HTTP 入口和当前业务服务
    │   │   │   ├── results.go       成果 API 和统一工具注册
    │   │   │   └── result_archiving.go  后台数据库归档投影
    │   │   ├── consolews/           控制台 WS 路由
    │   │   ├── campaign/            素材与流程的批量计划组装
    │   │   ├── scheduler/           有界调度工作池与取消
    │   │   └── release/             内核制品分发
    │   ├── site/                    迁入的官网资源
    │   └── web/                     控制台构建输出，不进 Git
    ├── agent/
    │   ├── cmd/agent/               启动入口
    │   ├── internal/app/            设备启动装配与内嵌资源
    │   ├── core/                    云控与单机共用的会话执行
    │   ├── commands/                共用命令处理器
    │   ├── kernel/                  请求摘要、执行日志、查询和执行前取消
    │   └── transport 等共用包       传输、升级确认/回滚、运行映像身份、发现及视频
    ├── device/
    │   ├── android/
    │   │   ├── input/ capture/ ui/ images/ ocr/ yolo/
    │   │   ├── app/ info/ files/ media/ system/ network/
    │   │   ├── bridge/java/         Java 桥源码
    │   │   └── resources/           模型及固定输入法；原生库按 ABI 构建
    │   ├── ios/                     既有 iOS 驱动和激活工具
    │   └── esp32/                   otg、ble、common 及烧录工具
    ├── apps/
    │   ├── console/src/
    │   │   ├── app/                 启动与全局状态
    │   │   ├── features/            设备、控制、投屏、流程、任务、AI、集成等
    │   │   │   └── results/         成果中心、详情、Markdown 展示与归档设置
    │   │   ├── services/            共用请求处理
    │   │   └── shared/              类型、样式和公共组件
    │   ├── console/src-tauri/       桌面壳
    │   ├── local-kernel/
    │   │   ├── cmd/kernel/          单机启动入口
    │   │   └── internal/app/        单机 API 与装配
    │   ├── android-cloud/           云控 APK 源码
    │   ├── android-local/           单机 APK 源码
    │   └── sdk/                     go、stub、cli、generators、ide、examples
    ├── business/
    │   ├── apps/                    原独立业务程序
    │   ├── scripts/                 平台只读 JS 模板清单与脚本
    │   ├── workflows/               产品随包模板与注册
    │   ├── profiles/                应用别名、合法包标识与唯一安装匹配
    │   └── verifiers/               人工签署、只读核对规则、业务关联及后台轮询策略
    ├── deploy/
    │   ├── build/                   新版统一构建
    │   ├── server/                  启动、Docker、Compose
    │   ├── android/                 新版制品安装及独立外部看护
    │   ├── network/                 反向代理配置
    │   └── manifests/               制品与 ABI 资源清单
    ├── tools/                       诊断、架构依赖检查、迁移和 ADB
    ├── tests/recovery/              栅栏恢复断言源码；包内另有租约、归属和日志断言，均未执行
    ├── third_party/                 第三方资源与来源说明
    └── docs/                        架构、决策、契约、开发、部署、运维与参考
```

## 尚未一一对应原目标树的部分

- `server/internal/app` 仍承担较多 API/身份/回调装配职责，需要继续拆分；不能说 server 的职责重构已经全部结束。
- Agent 的共用会话和命令层没有机械放进 `agent/internal`，因为单机入口仍要复用；Go 的 internal 规则不允许直接跨边界导入。后续需要进一步收敛到共用运行时适配器。
- 平台自动业务验证器及新版 ROM、Magisk、便携发布全链路尚未完成；没有建立空目录冒充实现，旧发布工程仍保留。
- 已新增 tests/recovery 和部分包内测试源码；按用户要求，本批没有运行编译、构建或测试，不能标记为验证通过。

源码迁入清单见 [source-map.json](source-map.json)。它记录复制基线与去向，不表示这些组件都已完成业务重构或真机验收。
