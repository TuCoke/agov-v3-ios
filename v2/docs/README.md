# v2 文档入口

当前事实以[实际目录](directory-structure.md)与[实施清单](implementation-status.md)为准。原评审文档和原目标树保留作为历史设计输入，不代表全部已经实现。

- [当前架构](architecture/overview.md)
- [iOS SDK 接入 Agent：完整方案、视频首阶段与备份回退](proposals/ios-agent-integration.md)
- [iOS 后台运行：视频、脚本、宿主 JS 与进程生命周期梳理](proposals/ios-background-runtime.md)
- [iOS SDK：AutoGo 对标状态与剩余缺项](ios-autogo-status.md)
- [iOS SDK：新增能力、脚本示例与更新流程](ios-sdk-features.md)
- [iOS SDK：本地编译与 GitHub 四项验证记录](ios-sdk-ci-20261111.md)
- [源码隔离决策](decisions/0001-isolated-v2.md)
- [新增运行接口](contracts/runtime-additions.md)
- [MCP 手机操作手册：按功能查找工具、参数与示例](contracts/mcp.md)
- [MCP 第一次使用：查看手机并保存截图](contracts/mcp/getting-started.md)
- [扩展开发](development/extensions.md)
- [内置 JS 脚本模板：插件、定时与多设备执行](development/builtin-js-templates.md)
- [通用成果中心：数据库归档、API 与脚本接入](development/results-center.md)
- [工作流执行方式：AI、固定 JS 与组合使用](proposals/workflow-execution-modes.md)
- [工作流模板实机验收（2026-11-06）](operations/workflow-template-validation-2026-11-06.md)
- [番茄炒蛋跨应用脚本实机测试（2026-11-06，发现缺陷）](operations/recipe-script-validation-2026-11-06.md)
- [构建与隔离](deployment/build-and-isolation.md)
- [故障核对](operations/recovery.md)
- [用户可见记录](product/records.md)
- [定时任务：配置、编辑与触发规则](persistent-schedules.md)
- [控制台 UI 重构备忘（暂缓）](proposals/console-ui-refactor.md)
- [多平台通知渠道与用户 JSON 配置方案（待实现）](proposals/notification-channel-json.md)
- [Android 无权限 App 执行脚本：漏洞案例与框架适用性（研究记录）](references/android-zero-permission-script-assessment.md)
- [统一设备执行会话与 Agent 完善方案](proposals/device-execution-sessions.md)
- [Session 修复与真机验证记录（2026-11-05）](operations/session-validation-2026-11-05.md)
- [手机任务执行验收 mgk-2b93586（2026-11-06）](operations/employee-acceptance-2026-11-06.md)

旧批次的设计与接口记录继续保留在本目录。新版运行配置以 `AUTOGO_V2_` 为前缀；历史文档中的旧目录和环境变量不能直接当作新版启动方式。
