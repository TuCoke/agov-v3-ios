---
name: remote-clipboard-todo
description: "远程复制/粘贴(剪贴板)还没实现;用户要\"先记录后实现\";含中文输入需求 + 老系统shell设不了剪贴板的探测结论"
metadata:
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-24T03:36:12.397Z
---

**已实现(2026-07-24,中文输入这块)**:agent 有 `set_clipboard`/`get_clipboard`(走 utils.dex ClipboardManager,支持中文)+ `ui_paste`(ACTION_PASTE 到焦点框);MCP 工具 `set_clipboard`/`ui_paste` 已暴露;biz `输入中文()` = set_clipboard + ui_paste。**A14(2206122SC)真机验证:小红书发文,中文+emoji+#话题 全部正确落入焦点框**。⚠️ `input text`(motion.Text 的回退)和 utils 桥的 `ui.input` 都**打不了中文**(实测空),必须走剪贴板粘贴。用前先点一下目标输入框聚焦。(下面老 8.1 探测结论仍适用于低版本机型。)

**仍待实现**:控制台/群控的远程剪贴板 UI(PC打字→设手机剪贴板/读回);ADBKeyboard 兜底(低版本或无桥时)。

需求:群控远程剪贴板——PC 打字 → 设手机剪贴板 / 粘贴到输入框(批量填账号/消息/中文);读手机剪贴板 → PC。**顺带解决中文输入**:现有 `text` 走 `input text` 只支持 ASCII,中文进不去(这也是"打开浏览器搜今天天气" demo 中文卡壳的原因之一,见 [[llm-vision-integration]])。

**探测结论(MI 5X = Android 8.1 / API 27)**:
- `cmd clipboard set-text/get-text` → `No shell command implementation`(**Android 10+ 才有**)。
- `service list` 有 `clipboard`(#84),但 `service call` 设剪贴板要塞 ClipData 序列化,命令行做不了 → **老机型纯 shell 设不了系统剪贴板**。
- `input keyevent 279`(PASTE)接受。

**两条实现路线**:
- A. **ADBKeyboard IME**(senzhk/ADBKeyBoard):装小开源 APK + 设默认输入法,`am broadcast -a ADB_INPUT_TEXT --es msg "中文"`。老/新机型都行、含中文;但是"输入到光标处"非真·系统剪贴板。装 APK 需用户同意(联网下载或用户提供)。
- B. **`cmd clipboard`**:免装、真双向剪贴板,仅 Android 10+(这台 8.1 用不了,得等新机型才能演示)。
- 建议 A+B 组合:新机型走 B 真剪贴板,老机型/中文输入走 A。

落点参考:agent 加命令(如 `set_clip`/`get_clip`/`paste`)、server 加 client 消息、控制台加输入框(仿已做的 [[open-app-direct]] 那套接法)。

**AutoGo 中文输入机制(2026-07-20 查明,见 [[autogo-reference]] 上游 master `ime/ime.go` + 本地 docs/API/ime.md)**:
- ASCII → `input text`;中文 → **设剪贴板 → 粘贴(keycode 279)→ 清剪贴板**。二进制模式**不装输入法**;另有 APK 模式才注册自己 IME。
- 关键:AutoGo 靠**自带原生/Rhino 桥直接调框架 `ClipboardManager.setPrimaryClip`** 设剪贴板(**非 shell**),所以绕开了 `cmd clipboard` 的版本限制。
- 对我们:采用同法(剪贴板+粘贴,不装 IME)。"设剪贴板"三条路:`cmd clipboard`(10+)/ **app_process 跑小 Java 调 setPrimaryClip(通用,AutoGo 走这条)** / root `service call`。粘贴前先点输入框聚焦。选型待用户定(剪贴板法 vs ADBKeyboard;及 agent 是 shell uid 还是 root)。
