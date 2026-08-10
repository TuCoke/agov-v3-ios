---
name: remote-clipboard-todo
description: "远程复制/粘贴(剪贴板)还没实现;用户要\"先记录后实现\";含中文输入需求 + 老系统shell设不了剪贴板的探测结论"
metadata:
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-08-10T11:36:00.852Z
---

**已实现(2026-07-24,中文输入这块)**:agent 有 `set_clipboard`/`get_clipboard`(走 utils.dex ClipboardManager,支持中文)+ `ui_paste`(ACTION_PASTE 到焦点框);MCP 工具 `set_clipboard`/`ui_paste` 已暴露;biz `输入中文()` = set_clipboard + ui_paste。**A14(2206122SC)真机验证:小红书发文,中文+emoji+#话题 全部正确落入焦点框**。⚠️ `input text`(motion.Text 的回退)和 utils 桥的 `ui.input` 都**打不了中文**(实测空),必须走剪贴板粘贴。用前先点一下目标输入框聚焦。(下面老 8.1 探测结论仍适用于低版本机型。)

**仍待实现**:控制台/群控的远程剪贴板 UI(PC打字→设手机剪贴板/读回);ADBKeyboard 兜底(低版本或无桥时)。

---

## 2026-08-10 进展与结论

**发现的真问题:所有中文路径共用一个单点。** `motion.Text` 走桥 `ui.input`,而 `device.SetClip` **也走桥**(`dev.clipset`)—— 桥一挂,连剪贴板方案都用不了,中文彻底没路。

**已改(代码完成,⚠️ 降级路径未真机验证)**:`motion.Text` 做成四层降级 —
① 桥 `ui.input` → ② 桥剪贴板+粘贴 → ③ **`cmd clipboard set-text` + keyevent 279(纯 shell,不依赖桥)** → ④ `input text`(仅 ASCII)。
另加 `device.SetClipShell`。照 AutoGo `ime.InputText` 补了两个细节:**粘贴后等 80ms 再清剪贴板**(立刻清会把没读到的内容清掉;正文几百字留在剪贴板既是痕迹也会干扰用户下次粘贴)。
判断条件用 `isASCII` 取反而非 AutoGo 的 `containsChinese` —— 后者只认 `一-鿿`,日文/韩文/emoji 会漏走 `input text` 然后丢字符。

**实测**:雷电模拟器是 **Android 9**,`cmd clipboard` 报 `No shell command implementation` —— 印证了 10+ 的限制,也意味着**第③层在老机型上永远走不通**。桥路径正常;杀桥降级**没验证到**(pkill 模式没匹配上,且该机型本就不支持第③层)。要验证需 Android 10+ 设备(xiaomi14)。

**ADBKeyboard 的关键代价(此前没记)**:设为默认输入法后**人工就无法在该设备打字**(它没有可见键盘)。养号机仍需人做登录/验证码,所以**不能常驻**,要用「记住当前IME → 切ADBKeyboard → 广播 → 切回」的方式,每次多约 1 秒。安装可 `pm install` 静默完成(shell 权限够),现有 `install_app`/`set_ime` 能力已足。

**建议的优先级(待用户拍板)**:先给**桥加自愈**(检测不可用就重启桥)而不是急着上第三条路 —— 桥的失效模式是已知可修的(见 [[utils-bridge-lifecycle]]),而且**所有依赖桥的能力**(控件树/滚动/剪贴板/音量/震动)都跟着受益,不只是输入。今天那次"桥不可用"最后查出是**误报**(真因是没有输入焦点),至今没见过桥真正挂掉的现场 —— 缺数据,先别按"桥经常挂"来设计。

---

## 2026-08-10 真机实测(2206122SC / Android 14 / 无 root)—— 三条硬结论

**① `cmd clipboard` 在任何版本都用不了,"Android 10+ 支持"是网上的误传。**
Android 14 和 Android 9(雷电)都实测:
`service list` 有 `74 clipboard: [android.content.IClipboard]`,`cmd -l` 里也有 `clipboard`,
但 `cmd clipboard` 任何调用都回 **`No shell command implementation`** ——
ClipboardManagerService 注册了 shell 入口却没实现 `onShellCommand`。
我照着误传写过一版 `SetClipShell`,**是死代码**;已改成如实报错并把出路写进错误信息。
真正能设系统剪贴板的只有:Java `ClipboardManager`(app 上下文 / app_process,**即我们的桥,AutoGo 也走这条**)
或 root 的 `service call`(要塞序列化 ClipData)。

**② 桥会自愈。** 杀掉后 agent 会按需重新拉起(PID 变了:19332/19334 → 19453/19454)。
所以"桥挂了中文就彻底没了"这个担心**被高估了** —— 更该做的是让自愈更快更可靠,而不是加第三条路。

**③ WebView 里的输入框,`UiAutomation` 的 ACTION_SET_TEXT 写不进去。**
网页 `<input>` 的无障碍节点和原生控件不同,桥拿不到可写焦点(报"没有输入焦点")。
**原生控件正常**:系统设置搜索框输入「蓝牙」一次成功。
→ 测中文输入别用网页做靶子;业务上小红书/闲鱼的发布框都是原生控件,不受影响。

**顺带验证到的**:回读校验(输入后重新读控件内容比对)生效了 —— 桥挂时它如实报
「输入未生效(剪贴板粘贴):焦点输入框内容仍是 "蓝牙"」,而不是假装成功。这类防假成功的校验值得推广到别的动作。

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
