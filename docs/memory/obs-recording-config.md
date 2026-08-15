---
name: obs-recording-config
description: 录演示视频的 OBS 参数定档(CQP18/1080p60/WGC)+ 卡顿三个真因;配置在 OBS 目录不在仓库里
metadata: 
  node_type: memory
  type: project
  originSessionId: 48292399-2de6-46ac-a38b-40de4cc13bfa
  modified: 2026-08-14T15:59:09.911Z
---

2026-08-14 定档。录 Tauri 控制台演示视频时 OBS 卡顿,真因三条(按权重):

1. **码率饿死**:`recordEncoder.json` 是空的 `{}` → 走 NVENC 出厂默认 `CBR 2500kbps`,却在编 4K 画面。表现是"一动就糊成块",容易误判成掉帧。改 `CQP 18` 后静止画面几乎不占码率。
2. **画布放大**:窗口客户区只有 1280x820,却被手动放大 1.79 倍画到 3840x2160 画布上 —— 放大 + 低码率双重糊。改成画布/输出 1920x1080 + 场景项 `bounds_type=2`(适应屏幕)。
3. **WebView2 后台限帧**:窗口失焦/被遮挡时 Chromium 自己降帧,OBS 拿不到新帧。修法见 [[tauri-client]] —— `additionalBrowserArgs` 里关掉 `CalculateNativeWinOcclusion` + 三个 backgrounding 开关(已进 tauri.conf.json)。

配置文件在 `%APPDATA%\obs-studio\`(不在仓库里,换机要重配):
- `basic\profiles\未命名\basic.ini` — 画布/输出 1920x1080、60fps、`RecEncoder=jim_nvenc`、`RecFormat2=hybrid_mp4`
- `basic\profiles\未命名\recordEncoder.json` — CQP18 / p6 / hq / fullres / keyint 2s
- `basic\scenes\未命名.json` — 窗口采集显式 `method=2`(WGC)
- 改前备份在 `%APPDATA%\obs-studio\_backup-20260814\`

坑:
- **`method` 别留「自动」**:OBS 给 Tauri 窗口自动选的是 BitBlt(日志 `method chosen: BitBlt`),WebView2 窗口用 BitBlt 会卡/黑,必须手工指定 WGC。
- **`RecEncoder=none` 是陷阱**:那是"使用流编码器",录像会继承推流的 CBR。必须选独立编码器。
- **`lookahead` 设 false 无效**,OBS 实际跑成 true(疑与 B 帧有关),本地录制无害不用管。
- **改 ini 前必须先退出 OBS**,否则退出时用内存状态覆写。`ConfirmOnExit=true` 会让脚本 `CloseMainWindow()` 关不掉。
- 验证编码参数不用开 obs-websocket:`obs64.exe --multi --startrecording` 起临时实例,读日志后强杀(强杀不写配置,正好不覆盖)。
- 录像输出目录在 `D:\Program Files\obs-studio\bin\64bit\vi`(Program Files 里,受保护,脚本删不了文件)。

一键录屏:`client-portable\record-mode.bat`(gitignored 目录)= 设 `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS` 免重编 + 调用 `snap-window.ps1` 把窗口客户区掐成正好 1920x1080(1:1 无缩放,文字最锐)。
