# 内置 JS 模板插件（Q1）

更新：2026-11-06。代码已接入；本轮未部署线上、未调用真实手机。首次使用需在服务端安装 Node.js 22 或以上。

## 使用方式

控制台「Agent 自动化 → 内置脚本模板」可以查看平台模板、填写参数、多选设备并预约运行。「定时任务 → 新建 → 内置脚本」可以把同一模板保存为每日、每周、间隔或单次计划。旧流程编辑器继续作为独立页签提供。

当前提供「设备状态检查」「查询城市天气」。天气模板通过现有 `ai.task` 调用账号配置的模型，不在脚本里保存 Token。脚本返回后显示执行结束、业务效果待验证，不把模型汇报直接当作独立业务验收。

## 文件边界

```text
v2/
├── business/scripts/
│   ├── catalog.go                    嵌入平台模板，无业务执行逻辑
│   └── templates/
│       ├── device-check/
│       │   ├── manifest.json         ID、版本、参数、允许工具与预算
│       │   └── main.mjs              固定业务逻辑
│       └── weather-search/
│           ├── manifest.json
│           └── main.mjs
├── adapters/jsrunner/
│   ├── catalog.go                    校验清单、固定源码与摘要
│   ├── register.go                   注册异步提交能力与原队列处理器
│   ├── runner.go                     Node 生命周期、限额与 stdio 工具桥
│   ├── bootstrap.mjs                 注入参数与 tools.call，返回结果即结束
│   └── process_*.go                  Linux/macOS 进程组、Windows Job Object
├── server/internal/app/
│   └── script_templates.go           一次性依赖装配、只读元数据 API
└── apps/console/src/features/workflows/
    ├── ScriptTemplates.tsx           模板选择、多设备提交
    └── TemplateParameters.tsx        按参数定义生成表单
```

新增业务模板只新增一个目录下的 `manifest.json` 和 `main.mjs`，随服务端发布。不增加任务表、队列、服务进程或独立 SDK，也不为每个模板修改调度器。运行器启动时加载全部内置模板；清单错误或 Node 不可用时停用插件，其他能力继续提供服务。

框架本次只增加可复用的接入点：能力声明设备参数位置及是否提交异步任务；保存定时时复用能力注册的校验器；运行结果允许携带最多 16KB 的 JSON。后续其他执行器也可以复用这些接入点。

## 执行链路

```text
浏览器 / MCP invoke_tool / 定时触发
  → script.dispatch（快速预约，返回 batchId）
  → 原有持久 Batch / Run / 每设备队列
  → 领取原有租约与根 Session，前置唤醒/解锁
  → 受限并发下启动独立 Node 进程
  → tools.call → stdio → Go operations.Execute → 原有 AI / 设备 / HTTP / MCP 工具
  → 回收 Node 及所属子进程、等待进程退出、清理临时目录
  → 保存结果 / 释放任务资源 / 同设备下一任务
```

身份、设备、根 Run、Session 和租约保留在 Go 上下文中。Go 根据服务端清单绑定工具目标、检查工具版本和最新权限，并为每次工具调用生成根 Run 下的幂等键。JS 不接受客户端传来的会话 ID、目标路径或账户凭据。

同一手机上的工具按 `await` 顺序调用，不允许 `Promise.all` 并发争抢同一屏幕。不同设备各自建立 Run、按现有队列额度并行，不承诺跨手机原子成功。

## 模板编写

```js
// main.mjs：只使用 Node 标准库与注入的工具 API。
export default async ({ params, tools, log }) => {
  log('开始查询天气');
  const result = await tools.call('ai.task', {
    prompt: `打开天气应用，查询 ${JSON.stringify(params.city)} 的天气并汇报结果。`,
    maxSteps: 30,
    timeoutSec: 240,
  });
  return { city: params.city, message: result.message };
};
```

工具需在清单 `tools` 中声明能力名及固定版本。HTTP/MCP 第三方接口仍先由现有集成配置登记端点、租户和凭据，再声明为模板允许的工具；不用脚本自行携带密钥。新增已登记工具不需要更换执行队列。

没有每任务的 `npm install`，也不允许用户上传源码、指定 npm 包、脚本路径或运行 URL。首次仅支持 Node 标准库；如确需新运行库，应由平台统一审核并扩展固定运行环境。

模板的 ID、版本、源码摘要同时固定。改代码必须发新版本，保留仍被计划引用的旧版本。排队任务恢复时逐项检查版本和摘要；未开始任务可以重新领取，已开始的脚本不从头自动重播。模板被删除、摘要变化、运行器缺失都明确失败，不悄悄替换脚本。定时计划也保存摘要，防止服务升级后同版本代码变更。

## API / MCP 对接

1. 认证后 `GET /api/script-templates` 获取 `{available, items}`。每项只有元数据、参数 Schema、工具声明及摘要，没有源码或路径。
2. 通过现有 `POST /api/operations`，或 MCP `invoke_tool` 提交能力 `script.dispatch`，目标为 `function:script.dispatch`：

```json
{
  "templateId": "weather-search",
  "version": "1.0.0",
  "digest": "从模板列表复制对应的64位摘要",
  "deviceIds": ["当前账号有权限的设备ID"],
  "params": {"city": "杭州"}
}
```

同一次提交重试沿用同一幂等键。改变参数是新的提交，不能复用旧键。能力成功输出 `{batchId, accepted, status:"queued"}` 仅代表入队成功。

3. 沿用 `/api/dispatch/status`、`/api/runs`、运行事件和取消入口。脚本小型 JSON 结果位于 `outcome.output`；截图等大对象应保存证据后返回引用，不能把 Base64 或凭据塞入运行结果。

4. 定时计划使用同一个 operation.Request，保存时校验模板参数和摘要，触发时复用上述提交链路并关联批次。

现有 MCP 单工具和 `ai.task` 的同步返回协议保持原有语义。本次没有把所有浏览器 brain 直调或外部脚本的多个原始工具调用自动合并成独占任务；需要整段排队时使用这里的内置模板提交入口。

## 资源与退出

| 限制 | 当前值 |
| --- | --- |
| Node 进程 | 每实例默认最多 4 个，可配置 1～32；设备任务另受原队列全局/租户额度限制 |
| Node 堆 | 默认 128MB V8 堆限制，不等于整个进程 RSS 或系统资源配额 |
| 模板时间 | 清单设置 1～1800 秒，包含等待 Node 名额的时间；前置动作及停止收尾另有时限 |
| 工具调用 | 清单设置，最多 100 次；版本和权限每次复查 |
| 参数 | 每台任务最多 32KB，提交总输入最多 64KB |
| stdio 请求 | 单帧约 1MB，总输出最多 8MB；原工具输入另有大小限制 |
| 结果与日志 | 结果最多 16KB；脚本最多 100 条受限日志；不公开 stderr 堆栈 |

成功或彻底失败后不会保留 Node 常驻。正常返回也会结束遗留定时器、回收所属子进程并调用 Wait；取消、超时、异常退出、协议超额及服务关闭走同一清理路径。关闭后拒绝新运行，等待进程名额及临时目录清理。

结束 Node 不等于撤销手机上已发出的命令。工具返回未知、租约丢失等会终止脚本并保留原有保护；JS 不能 catch 这种错误后继续写手机，也不会自动解锁或重做整个任务。明确工具失败可以由受信脚本按业务逻辑处理。

每次运行拥有独立进程、模块状态、临时目录和最小环境，不继承服务端环境变量。Linux/macOS 管理进程组，Windows 在向脚本发送启动参数前加入 Job Object。此方案面向平台审核的模板，不是陌生用户代码沙箱：同权限文件/网络访问、恶意脱离进程组等尚未隔离，未来开放用户代码必须另加隔离层。

## 配置与部署

- `AUTOGO_V2_NODE`：运维指定的 Node 可执行路径；留空使用服务端 PATH 中的 `node`。
- `AUTOGO_V2_JS_MAX_PROCESSES`：每实例进程数，默认 4。
- `AUTOGO_V2_JS_ENABLED=false`：显式停用插件。
- 不需要启动 Docker。已有 Docker 发布文件从现有 Node 构建阶段复制运行时，供使用该部署方式的环境使用；本轮没有执行 Docker 构建或验证该镜像。
- Node 不可用时不提供 `script.dispatch` 能力，界面显示未启用；遗留未开始的脚本任务会明确失败并交接，不阻断后续设备任务。

## 本轮验证

本地执行了真实 Node 进程的完成/失败/主动退出、取消、超时、同步死循环强制停止、服务关闭、临时目录删除、遗留子进程回收、环境变量隔离、输出与调用预算、未知工具结果停止等测试。使用真实 SQLite + Queue + Operation + Node 验证身份与租约上下文、结果持久化、重复提交不重跑和跨租户拒绝。

队列额外修复并验证：在途 pending 允许继续预约但不能越过执行检查；取消 B 后 A/C 交接正常；单条取消同时同步本机等待链；未知 hold 仍阻止预约。设备参数位置改为服务端注册元数据后，用自定义插件参数名验证分组和租户限制。

本轮前端类型检查与生产构建、Linux amd64 服务端构建通过；操作服务与 MCP 包完整测试通过，上述插件、排队和权限专项回归通过。测试结束后检查到的 autogo-js 测试 Node 残留进程为 0。此前完整相关测试集仍有已记录的基线失败，本轮不宣称完整项目测试全部通过。未进行真实手机、MySQL、多实例、Linux Node 运行及容器运行验收；构建和专项回归结果以本次交付记录为准。
