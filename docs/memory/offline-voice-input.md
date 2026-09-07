---
name: offline-voice-input
description: 脱机版 APK 的离线语音输入(Vosk)已实现并在雷电验证;三个安卓坑 + 长按不能和按住说话共用按钮
metadata: 
  node_type: memory
  type: project
  originSessionId: 232be398-c773-4584-8ece-66177ce11974
  modified: 2026-09-04T13:09:17.122Z
---

locaAgent 脱机版的语音输入已实现跑通(2026-09-04):按住 → 说 → 松手开跑。
三个入口:主界面「🎤 按住说话」、悬浮条上的 🎤(**在别的 App 里也能用,这是主路径**)、
设置里「语音自检(识别内置音频)」。

选型 **Vosk(Apache-2.0)+ vosk-model-small-cn-0.22 打进 APK**:不联网、不要 Key、语音不出手机。
解包 65MB,APK 多约 70MB(arm64 单架构 ≈110MB)。错字率靠下游 LLM 兜 ——
「打开小红薯 搜索露营」它能还原意图,**识别不完美不等于任务跑错**。

**Why:** 用户会在任何 App 里对着悬浮条说话,而语音是最敏感的一类数据;云端 ASR 既要联网又要外传。

**How to apply:**
- 安卓 11+ **禁止后台录音**且不报错不崩(录出来是静音)→ 前台服务必须
  `foregroundServiceType="dataSync|microphone"` + `FOREGROUND_SERVICE_MICROPHONE`
- 录音权限只能由 Activity 要(Service 弹不了框)→ 主界面那颗麦克风兼职把权限要到
- Vosk `onFinalResult` **空结果也必须回调**(静音时给 `{"text":""}`),否则界面永远停在「识别中」;
  再加 4 秒兜底防引擎不回调
- **长按不能和「按住说话」共用一颗按钮**:`onTouch` 返回 true 已消费事件,`setOnLongClickListener`
  永远不触发 → 自检挪到设置页(也更该在那儿:分清是麦克风/权限的问题还是识别引擎的问题)
- 雷电 ROM 每次 `Toast.show()` 都打 `java.lang.Exception: Toast callstack!`,那是它自己的调试栈
- 真人说话那一下**模拟器验不了**(无麦克风输入源),需真机;两半已分别验通

细节见 locaAgent/docs/status.md 的「语音输入」一节。相关:[[local-offline-apk]]、[[local-kernel-module]]、
[[test-on-emulator-not-real-phone]]

## 补充(2026-09-05 真机)

- **"说着说着自己就结束了,字越多越容易"** —— 根因不在语音层:悬浮窗是 `WRAP_CONTENT`,
  气泡的字一多就换行 → **窗口尺寸变化 → 系统把正在进行的触摸手势判为 ACTION_CANCEL**
  → 按住说话的松手逻辑被提前执行。修法:**把气泡拆成独立窗口**(带 `FLAG_NOT_TOUCHABLE`),
  让承载麦克风的那个窗口在整段手势期间尺寸纹丝不动。
  ⚠️ 通用教训:**手势进行期间绝不能改承载它的悬浮窗尺寸**。
- Vosk 侧已确认(读源码):默认**无超时**,`onFinalResult` 只在线程被 stop/cancel 时发,
  没有静音自动停止 —— 所以"自动结束"一定是我们自己调了 stopMic。
- **中途停顿会被当成"说完"**:Vosk 靠静音切句,换气就给一次 `onResult`。
  那**不是**用户说完 —— 只有松手(`onFinalResult`)才是。中途的要累积起来接着听。
- 识别不准的根治方向(待拍板):换**系统语音识别**,A12+ 用
  `createOnDeviceSpeechRecognizer`(端上离线、系统级准确率、零体积),Vosk 降级为兜底。
  当初选离线 Vosk 是为了"语音不出手机",但这个产品本身就把整张屏幕截图发给云端模型,
  那个顾虑早就不成立了。
