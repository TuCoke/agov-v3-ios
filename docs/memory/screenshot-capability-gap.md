---
name: screenshot-capability-gap
description: "截图有三种(感知/回传/落盘),只做了前两种;模型动作表里没有截图动作,相册看不到是因为压根没写文件"
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-12T08:43:41.438Z
---

2026-08-12 探明,暂不实现(用户判定不重要)。「截图」在本项目里是三件不同的事:

| | 用途 | 现状 |
|---|---|---|
| 感知截图 | 喂模型看 | 已有。brain 每步 Perceive 都截(bridge.go),看完就扔 |
| 回传截图 | 控制台上给人看 | 已有。MCP `screenshot`/`screenshot_region` 工具(mcp/tools.go) |
| 落盘进相册 | 手机本地留档 | **没做** |

两个具体结论:

1. **模型发不出截图动作**。brain 的动作表只有 launch/tap/type/swipe/back/home/wait/
   takeover/interact/note(brain/actproto.go),照抄 Open-AutoGLM 的人类粒度动作 ——
   对人来说「截图」本就不是操作手机的动作。所以指令里写"完成后截图"模型只会忽略
   或用 note 敷衍。MCP 宿主(Claude/Cursor)倒是能直接调工具,不受此限。

2. **相册看不到的根因**:链路是 `screencap -p` → stdout 拿 PNG → 内存缩放成 JPEG →
   WebSocket 回传,全程没在手机上写过文件(agent/capture/capture.go:66、
   agent/commands/capture_cmds.go:30)。相册扫的是 DCIM/Pictures + MediaStore,
   既无文件也没通知 MediaScanner,自然扫不到。和系统截屏(真写 /sdcard/DCIM/Screenshots/
   并登记媒体库)是两回事。

**Why:** 用户一度以为"截图了相册里就该有",实际是三种能力被同一个词盖住了;
排查方向会跑偏到"截图失败"上,而其实截图成功了、只是从未落盘。

**How to apply:** 真要补第三种,绕不开两件事 —— 往 /sdcard/DCIM/ 写文件,以及让媒体库
知道它存在(新版 Android 上 `am broadcast MEDIA_SCANNER_SCAN_FILE` 已被限制,得走 MediaStore)。
另注意 `capture.Screenshot()` 直接调 `Thumbnail()`,所谓"高清截图"和缩略图同一条路
(720 宽/质量 75),当交付物留档前先确认画质够不够。
若要模型自己决定何时截图,则须给动作表加一条 —— 那是对 [[open-autoglm-reference]]
官方动作表的偏离,且模型可能滥用(每步都截,白烧 token),权衡后再动。

相关: [[open-autoglm-reference]] [[brain-agent-loop]] [[video-capture-todo]]
