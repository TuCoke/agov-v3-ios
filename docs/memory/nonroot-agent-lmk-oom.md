---
name: nonroot-agent-lmk-oom
description: 非root agent在重内存App前台+反复OCR时被Android低内存杀手静默杀死;设计要少OCR/走确定性回放/靠APK前台服务看护
metadata: 
  node_type: memory
  type: project
  originSessionId: 1184379b-bf61-452b-aff1-ee95bb762775
  modified: 2026-07-23T15:05:51.916Z
---

非 root(shell uid,免root激活)的 agent 优先级低,在**重内存 App 前台**(短视频如快手 com.smile.gifmaker)叠加**反复 OCR 的内存峰值**时,会被 Android 低内存杀手(LMK)**静默杀死**——agent.log 无 panic 堆栈、直接停在某次 OCR 前,dmesg 非 root 读不到。2026-07-23 A14(2206122SC/63dfa249)实测:设置页(轻)里连续 find_text 正常;快手前台连做 3 次 OCR 即被杀。

**Why:** 免root只能提高自己 oom_score_adj(更易被杀),没法降低;系统内存一紧张就先杀这种孤儿 shell 进程。这就是"免root激活重启需重激活"的同源限制。

**已修(2026-07-23,双层):**
- **预防**:识别唯一咽喉 `agent/commands/findgate.go` 的 `releaseFind` 做完就 `debug.FreeOSMemory()`(节流 1s,别拖慢高频找图),把死帧(整帧 RGB≈14MB)及时还系统、压低常驻 RSS。真机实锤:快手真前台连做 6 次 OCR,agent 全程存活、看护重启 0 次 = 预防层直接挡住击杀。
- **兜底看护**:`aa.bat`/`activate.bat` 非root启动已改成 `nohup sh -c 'while true; do agent.bin ...; sleep 2; done'` 常驻循环;agent 被杀 2s 自动拉起,sh 内存极小比 agent 难被杀。
- **彻底根治**仍是 root 的 APK 前台服务看护([[apk-shell-plan]] 壳P0-P2已做)。

**How to apply:**
- 盲操作(滑动/按键/等)**不要边做边 OCR**;只在"需要看屏做决策"时才 OCR。参见 [[llm-vision-integration]]、[[flow-record-replay]]。
- 优先**"LLM规划一次→确定性回放"**([[flow-record-replay]] 已实现):固定动作序列按脚本跑,不插视觉,既躲 OOM 又零 token、次数精确。
- **构建坑**:agent 的 ppocr 包恒用 cgo,重编 arm64 的 `CGO_LDFLAGS` 必须含 `-lppocr`(aa.bat 原来漏了,导致 OCR agent 只能手动编);x86 的 libppocr.so 还没编(aa.bat 现会自动跳过 x86)。
- 重跑前先查 `ps -A | grep agent.bin`;死了直接重跑 `activate.bat`(已带看护+推 OCR 库/模型)。手动起要带 `-id phone` 否则注册成序列号,biz 的 Connect("phone") 会"设备不在线"。
