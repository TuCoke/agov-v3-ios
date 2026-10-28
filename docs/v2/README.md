# v2 重构文档入口

当前已开始分批实施；目标目录尚未迁移。实际完成内容见[实施记录](./implementation-status.md)。

## 阅读顺序

1. [目录规划与迁移映射](./directory-structure.md)：当前目标目录的统一说明。
2. [架构补充评审](./architecture-revision.md)：控制权、恢复、租户、版本等修订建议。
3. [原架构评审](./architecture.md)：现状分析和最初方案；部分目标设计已被修订。
4. [条件与第三方工具调用](./tool-execution.md)：已实现的函数、HTTP、外部 MCP 及未知结果核对接口。
5. [历史资源迁移](./tenant-migration.md)：旧全局流程、素材的离线预览和显式租户导入。
6. [流程版本与运行快照](./workflow-revisions.md)：第9批代码接口、逐操作明细和兼容入口变化；本批尚未验证。
7. [设备执行与隔离](./device-execution-safety.md)：第10批设备 Operation、动作回执、管理员核对及分页接口；尚未验证。
8. [持久定时调用](./persistent-schedules.md)：单次/间隔调度、幂等触发与固定版本流程预约；尚未验证。

## 文档优先级

- 目标目录以 directory-structure.md 为准，替代其余两份文档中的早期目录树。
- architecture.md 的问题证据仍需结合检查基线及当前代码核对；不能将历史行号当成永久有效。
- architecture-revision.md 的非目录内容为专项设计输入，不表示相关功能已经实现。
- 已编写接口以 run-journal.md、tool-execution.md、tenant-migration.md、workflow-revisions.md、device-execution-safety.md 和 persistent-schedules.md 为准；验证情况单列于 implementation-status.md。遇到冲突先核对实现，不同时维护两套权威状态。

## 当前实施范围

已开始代码迁移：共享协议、身份范围与派发运行状态已提取核心契约，并接入现有入口。旧目录与兼容入口继续承载服务，尚未完成目标目录整体迁移。

具体完成内容、验证结果与剩余工作见[实施记录](./implementation-status.md)。派发运行记录的实际接口和恢复限制见[运行记录说明](./run-journal.md)。目录树表达最终目标，不能据此认定所有能力已经实现。
