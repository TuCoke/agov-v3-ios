---
name: ldlibrarypath-appprocess-trap
description: "cgo-OpenCV agent 用 LD_LIBRARY_PATH 找库,会污染 input/svc 拉起的 app_process 致其静默失败;修法=启动即 os.Unsetenv"
metadata: 
  node_type: memory
  type: project
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-07-19T10:05:08.915Z
---

**症状(2026-07-19,MI 5X,新 agent):** 网页里导航键(返回/主页/多任务 = keyevent 4/3/187)、文本输入等**全无效**,但画面点击(/dev/input)和投屏正常。`su -c 'input keyevent 3'` 直接发有效,agent 里 `motion.Key(3)`(同样 `sh -c input keyevent 3`)无效。

**根因:** agent 是 cgo+OpenCV,靠 `LD_LIBRARY_PATH=/data/local/tmp`(或 magisk $MODDIR)在 exec 时加载 `libopencv_java4.so` / `libc++_shared.so`。但 `input`/`svc`/`wm`/`am` 这些命令内部会拉起 **app_process**(系统 Java 运行时),子进程**继承了这个 LD_LIBRARY_PATH**,于是 app_process 去 /data/local/tmp 加载到我们那份**不兼容的 NDK libc++_shared.so**,加载失败 → 命令静默无效(shell.Run 忽略错误看不出来)。screencap/screenrecord 是原生二进制不走 app_process,所以不受影响——这解释了"投屏正常、点击(/dev/input)正常,但 keyevent/text 全废"。

**修法(已落地):** agent `main()` 开头 `os.Unsetenv("LD_LIBRARY_PATH")`。libopencv 在 exec 时已加载进本进程内存,清掉环境变量只影响**子进程**(input/svc 的 app_process 恢复用系统库),不影响本进程已加载的 OpenCV。run.bat / magisk service.sh 启动时**照旧设** LD_LIBRARY_PATH(agent 自己加载需要),agent 内部再清,两不冲突。

**验证:** 修复后经 WS 主页键→桌面、返回键→桌面,均生效。

**通用教训:** 任何"带 native .so 依赖(靠 LD_LIBRARY_PATH)"的 Android agent,只要还会 exec 系统的 app_process 类命令(input/svc/wm/am/pm/settings/cmd),就必须在进程内清掉 LD_LIBRARY_PATH,否则那些命令会因加载到 app 私有库而挂。相关:[[agent-framework]] [[injection-no-root-needed]]
