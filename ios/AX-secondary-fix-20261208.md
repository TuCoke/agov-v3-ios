# 副屏 AX 节点修补与实测

后续进展：已定位脚本缺少 `com.apple.accessibility.api` 客户端声明，并接入 AutoGo 2.0.9 的原生句柄动作层。正式源码的主屏连续采集和数字节点点击已通过；详见 [原生 AX 验收](AX-native-acceptance-20261208.md)。以下保留此前副屏实验记录，不代表系统场景迁移已通过。

## 根因和来源

原实现以 CALayerHost 的 render contextId 调用 `uiApplicationForContext:`，返回不了目标节点快照。已对照本地 AutoGo 2.0.9 提取源码 `out/autogo209-audit/source/archive-03/AutoGo/core/uiacc_ax_snapshot.inc`，复用其按 PID 包装 AX 应用元素、读取快照和恢复服务的逻辑。保留 v3 的快照缓存串行保护和节点行格式。

AX 初始化需要 mobile 用户语义。新增自有可执行文件的 `--ag-ax-init` 分支：短生命周期子进程降为 mobile 执行 AX 服务初始化，屏蔽标准流，限制等待时间并回收子进程。渲染和输入主进程不切换 UID；不依赖 AutoGo 的 agoverlayd。

## 接口与身份校验

公开接口仍为 `uiacc.New(displayId)`。内部根据 displayId 查询当前 PID、场景、代次和尺寸，快照前后复核来源，拒绝 bundle 不匹配的节点。副屏不回退到主屏查询。PID 级 AX 查询不能据此宣称已覆盖同一 App 的多场景精确节点归属。

## 真机结果

- iPhone12,1，iOS 16.5.1，抖音冷启动副屏 displayId=1，PID=23403，contextId=3850767819。
- 编译、上传和运行成功；亮屏时公开 SDK 的 `u.Find()` 返回 196 个节点，含“抖音”和目标页面节点，节点像素坐标为 828×1792 的源副屏。
- 本次没有自动点击节点，不能标记节点点击已通过。
- 随后手机自动息屏，主屏截图全黑，后续节点查询为零。只声明亮屏状态下取节点已通过，不声明息屏/锁屏后仍可获取。
- 主屏第一次 AX 读取仍失败，需要单独验收；未将其标记通过。

## 同步

已同步到当前便携版 `platform/ios` 的 uiacc 运行源码及 runtime/app/main.m，逐文件校验哈希。用户项目的 sdk 继续为公开声明；没有增加公开 API。示例节点日志只打印有 text/desc/id 的前二十项，避免空容器淹没有效节点。
