---
name: xhs-image-publish-verified
description: "小红书图文发布 = 下载MCP + /api/dispatch 派发,已真机端到端验证(停发布页);含两个操作诀窍"
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-17T09:03:57.320Z
---

小红书**图文**发布链路已真机端到端跑通(2026-08-17,A14/HyperOS 免 root,设备 63dfa249,停在发布页没真发)。

**链路**:`download_file`(MCP,图落 /sdcard/Pictures/flowImage + 入媒体库) → `POST /api/dispatch`(素材 ID + 模板名 + 设备,`?preview=1` 只展开不下发)→ dispatch.BuildPlan 用 `flows.ExpandSlots` 把素材摊成 39 步(清空目录→倒序下载→冷启 xhs→收草稿弹窗→发布→从相册选择→切 flowImage 相簿→点网格图×3→下一步×2→填标题/正文→发笔记)→ 队列 `flows.Run`。发布/回放引擎见 [[flow-record-replay]] [[flow-template-slots]] [[xhs-video-publish]]。

**诀窍1(测试绕过 /materials/img 鉴权)**:`--strict`(公网必开)下设备裸 GET `/materials/img/xxx` 会 **401**(download_file 不带 token)。测试时把素材的 `images` 直接写**公网直链**(如 picsum),`dispatch.absURL` 对 http(s):// 原样放行,就绕开了鉴权。**生产真用素材库的图必须给下载 URL 补 token**(或给设备下载开白名单)——这是单独待补的一小步,别忘。

**诀窍2(把设备从生产临时切到本地服务端调试)**:agent 由 APK(com.autoagent)前台服务按 frpc 参数看护重启,直接 pkill 会被拉回 frpc。做法:① `am force-stop com.autoagent`(停看护)② `pkill -f slot_a/agent.bin` ③ 用**同样的 env** 重启指本地:`cd /data/local/tmp/slot_a && LD_LIBRARY_PATH=/data/local/tmp/slot_a nohup ./agent.bin -server ws://127.0.0.1:9091/agent -token <tok> -id <id> -heartbeat <APK外部私有目录>/agent.alive >log 2>&1 &`(adb reverse tcp:9091 已把设备 127.0.0.1:9091 引到本机 server)。**LD_LIBRARY_PATH 必须=slot_a**(cgo 库在那)。用完 `am start com.autoagent` 恢复(会重启 agent 回 frpc、盖掉前台页)。设计内的干净做法其实是 WS `switch_conn text=adb`(保活不断),但要写 WS 客户端。

**安全**:发布类不可逆步骤只能靠步骤 `禁用:true`(replay 整步跳过),`可选` 拦不住。测试务必把「发笔记」`禁用:true`。见 [[act-dont-ask]]:对外真发这种不可逆动作要先问。
