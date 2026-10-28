---
name: pairing-input-paths-blocked
description: "HyperOS 上无线调试配对码的三条填码入口全部实测被堵死;录屏+OCR 是唯一可行路,卡在 libppocr 崩溃"
metadata:
  node_type: memory
  type: project
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-26T03:59:59.007Z
---

2026-09-26 在小米 12S Pro / A14 / HyperOS 真机上逐条量过，**免电脑配对时"填码"的三条入口全部走不通**，都是系统行为不是我们的 bug：

| 入口 | 结果 | 证据 |
|---|---|---|
| 悬浮窗(PairPad) | 死 | 配对框一开 `mForceHideNonSystemOverlayWindow=true`，我们的悬浮窗 `mPolicyVisibility=false` |
| 我们自己的 Activity 输入框 | 死 | 一打开 Settings 就 onStop → 配对会话作废；连缓存下来的配对端口 **7ms 被拒** |
| 通知栏 RemoteInput | 死 | 广播能到 receiver，但 RemoteInput 内容是**空串**（通知显示"配对码为空"）；去掉 FLAG_ONGOING 也没用，三条通知被折成一条堆叠、action 触达不到 |

死结：**不让 Settings onStop 的只有通知栏，而这个 ROM 不渲染通知栏的输入框。**

顺带量到的两件事：
- 离开配对框后**配对端口短时间内还 listen**（按 HOME 立刻测 TCP 通），但约 1 分钟后就拒连 —— 所以"蹲 mDNS 缓存端口"能消掉"没发现配对服务"这个假错误，但救不了会话。
- mDNS 只在配对框在前台时广播，离开就停。

## 唯一可行路：录屏 + OCR（已验证到一半）

`MediaProjection` **抓得到那个配对框**，码和 IP:端口都清晰（没有 FLAG_SECURE），而且录屏跑在服务里**不抢焦点、不打断配对**。用户一个字都不用打。代码已落地在 `locaAgent/.../shot/`（ShotService + Ocr + PairScan）。

卡住的地方：**`ppocr_detect` 在 APK 进程里必崩**（SIGABRT，libppocr 内固定地址，和图片大小无关）。这就是 [[sdk-capability-test-harness]] 里记的那个没修的 `ocr detect 段错误(TBB task_arena 空指针)`，同一个缺陷。

**Why:** 三条路各试一遍要几小时真机调试，结论又反直觉（"通知栏能填码"是 Shizuku 的做法，在这个 ROM 上是假的）。

**How to apply:** 要做纯手机免电脑激活，别再试悬浮窗/自建输入框/通知内联回复，直接走录屏+OCR；先修 libppocr 那个崩溃（agent 和 SDK 测试台也受益），或换一个 OCR。兜底永远是"接一次电脑"。相关：[[wireless-debug-activation-bugs]]、[[libadb-shell-stream-closed]]

## 另一个坑：libppocr 没有 SONAME

`readelf -d libppocr.so` 没有 SONAME 项。所以从 app 的 data 目录 `System.load` 进来之后，APK lib 目录里的 JNI 桥按 `DT_NEEDED` 名字找不到它（`dlopen failed: library "libppocr.so" not found ... in namespace clns-4`）。解法是 JNI 桥**不链接**它，运行时按绝对路径 `dlopen` + `dlsym`（见 `locaAgent/app/src/main/cpp/ocr_jni.cpp`）。
