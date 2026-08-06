---
name: admin-console-plan
description: 后台管理(运营层)3期规划+多租户决策;建在现有console地基上(hub多设备注册表/DeviceGrid多选/batch路由已在)
metadata: 
  node_type: memory
  type: project
  originSessionId: 1184379b-bf61-452b-aff1-ee95bb762775
  modified: 2026-07-24T03:35:52.466Z
---

"后台管理页面"= 在现有设备控制台([[react-console]])之上加**运营层**(从"盯一台点"到"编排一批机器,系统自动干、只看结果",接 [[ui-ux-principles]] 的减少人工/多机批量)。2026-07-24 定案。

**地基已现成**:hub 有多设备注册表(`devices map[string]*Device`+设备列表API);前台 DeviceGrid 有缩略图墙+多选(`selected`);**服务端早有 `batch` 路由**(`server/router/clientcmds.go`:`{type:'batch',deviceIds,cmd}` 把任意 cmd fanout 到N台),`launch`/`findtap`/`fanout` 都吃 `deviceIds`。所以是扩现有、非重造。

**后台结构定案(2026-07-24,用户拍板)= 四块**:设备 / 脚本 / 内容 / 任务。
- **脚本管理**=flow 模板库(带**变量槽**)。关键设计:**内容必须是变量**(否则回放永远发同一条)。模板+数据分离(邮件合并式):flow.json=结构骨架+变量槽({{标题}}/{{正文}}/{{图片}}),内容=数据(每次不同,来自用户填表/素材库/文本LLM生成文案)。**输入类动作→自动参数化成变量槽;导航类(点/找字/滑)→固定**。回放(模板,一行数据)=一条;模板×N行=N条不重样。
- **flow.json 三种 authoring,殊途同归到同一份 flow.json(步骤数组)**:①**录制**(点真机自动捕获坐标,最省事/最小白)②**LLM生成**(看屏跑一次→录成草稿)③**拖拽可视编辑**(人工排/改/加,dnd-kit)。互补非竞争:录制/LLM给首稿,拖拽用来修错微调。Claude手写只是开发期/参照,非产品路径(真实用户没有Claude)。
- **LLM 选型定案(2026-07-24 探讨)**:眼睛/大脑分工——
  - **眼睛=Qwen-VL(`qwen3-vl-plus`,DashScope,OpenAI兼容)**:专为 GUI grounding 训练(看截图直接给元素坐标),中文App强,**已接过并真机验证**(见 [[llm-vision-integration]] locate-adapter)。authoring 时定位图标/图片(OCR看不见的)。
  - **大脑/嘴=DeepSeek**(`deepseek-chat`,便宜):生成文案(内容变量)、规划、判断逻辑。⚠️**DeepSeek 公开API 纯文本,没有可用视觉**(DeepSeek-VL2 仅开源权重、要自建,不在API上)→ 当不了眼睛。
  - **手=框架**:确定性回放,零token。→ "结合deepseek"= DeepSeek管内容/逻辑 + Qwen-VL管看屏,不是二选一。
- **可视编辑器方向(探讨,未建)**:flows 是线性→**线性卡片拖拽(iOS快捷指令式,dnd-kit)**优先;节点连线图(React Flow/n8n式)只在要分支/循环时。参考:iOS快捷指令、按键精灵/触动精灵。**真正的坎不是拖拽(只占10%),是:①每步配参 ②坐标怎么填——小白不能手输,得"在设备截图上点一下取归一化坐标"(按键精灵做法,最关键) ③变量绑定**。
- **回放引擎从 biz 搬到 server**(带参数替换);biz 继续当作者/SDK端。

**3 期进度:**
- **①设备总览+批量动作条 —— 已建+真机验证(2026-07-24)**:`BatchBar.tsx`(选N台→开App/亮屏/息屏/截屏刷新/重启agent)。开App走 `launch`+deviceIds;其余走现成 `batch` 路由;重启agent=`restart_agent`(RestartSelf靠看护重拉,见 [[nonroot-agent-lmk-oom]]);批量截屏=新增 agent `snap` 命令(推一张 BinThumbnail)。两台设备fanout实测通。
- **②流程库+回放 —— 核心已建+真机验证(2026-07-24)**:新包 `server/flows`(flows.go 存储 `data/flows/<名称>.json`带owner + replay.go 回放引擎带**变量替换**,经 hub SendCmd/Query;flow 开头 **亮屏+强停App 冷启到首页**,否则黑屏/旧页面上跑会崩)。`/api/flows` HTTP CRUD;`flow_run` 客户端WS路由;控制台四块导航(设备/脚本/内容/任务)+ 脚本管理页(列表/查看编辑JSON/运行弹窗填变量+选设备)。**实测:控制台 flow_run 注入自定义正文→小红书发布页显示该内容,变量槽生效。** 待办:authoring(LLM生成/录制/拖拽)接"新建脚本";发布步默认不含(防误发)。
- **③任务/作业+进度墙**:流程×设备集×排期,每台状态/重试;监控告警(离线/被LMK杀/失败)。账号/平台档案([[device-command-batch]] 呼应 biz/profiles)按需插 ②↔③。

**多租户决策(先自用、预留)**:现在**不做登录/权限**;但所有落库实体(flow/job/设备绑定)带 `owner` 字段现恒 `"default"`;批量API一律吃**显式设备id列表**(不做"对所有设备"隐式操作)→ 以后按租户圈设备。将来 = 加登录+从session填owner+按owner过滤 = **加字段和过滤,不是重写**。

**UI**:① 沿用现有手写CSS(.opbtn等)保持一致;②③独立管理区再上 **Mantine**(ui-ux-principles),别中途为一条bar引入。
