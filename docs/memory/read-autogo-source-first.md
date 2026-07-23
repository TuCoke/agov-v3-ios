---
name: read-autogo-source-first
description: 硬性纪律——实现任何能力前,必先读 AutoGo 真源码(AutoGo-src 克隆)看它怎么做,不许凭空/凭 mock 乱实现
metadata:
  node_type: memory
  type: feedback
  originSessionId: 84a6f1e1-82bb-4cbe-b87d-89ef1cc997f3
  modified: 2026-07-23T07:51:57.855Z
---

用户(2026-07-23,反复强调)硬性要求:**每次实现某能力前,先去读 AutoGo 的 GitHub 真源码看它怎么实现,再动手;不要乱写。**

**Why(踩过的雷):** 本地 `android-agent/AutoGo/` 是**被掏空的 mock 副本**,函数名齐但函数体全空。我曾据它的"函数名"去实现 `PlayMP3/SendSMS/EnableAccessibility/DisableAccessibility` —— 结果 **AutoGo GitHub 真源码根本没有这些**(media 只有 ScanFile;app 无 Enable/DisableAccessibility)。凭 mock 的名字实现 = 乱写。

**How to apply:**
1. 真源码在 `AutoGo-src/`(= `git clone github.com/Dasongzi1366/AutoGo`,已 .gitignore)。**这才是真身**,不是 `android-agent/AutoGo`(mock 空壳)。
2. 实现前:`grep -hoE "^func [A-Z]" AutoGo-src/<包>/*.go` 看它到底有哪些函数;再读目标函数的**函数体**(shell? rhino.Eval? utils.Send? 具体命令),照它的手段来。
3. AutoGo 没有的,不要加"对标"名义;确要加(我们自己需要)必须**显式标注"我们自加,非 AutoGo"**。
4. AutoGo 有但做法过时/更差的(如 Vibrate 写 `/sys/.../timed_output`,新机没有),可用更稳的现代实现,但要**说明为何偏离**。

见 [[autogo-reference]]、[[autogo-architecture]]、[[prefer-mature-solutions]]。
