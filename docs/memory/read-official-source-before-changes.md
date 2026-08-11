---
name: read-official-source-before-changes
description: "对接第三方模型/框架时,每次改动前先读官方文档 + GitHub 源码,不许凭经验猜"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-11T09:55:24.922Z
---

用户 2026-08-11:「后续我们所有的改动 都要先看一下官方文档和 github 源码。而不是在这里猜。」
此前还批评过一次:「你是不是没有阅读这个模型的文档」。

**Why:** 接 autoglm-phone 时我凭经验猜了三次,三次都错,而且错得很安静:

1. **自己改写了官方 prompt**(以为精简版等价)→ 模型不打 `<think>/<answer>` 标签了,
   靠解析器兜底才没崩。官方原文里"你必须严格按照要求输出"那句的份量,和精简版
   同样意思的一句,模型反应完全不同 —— prompt 是模型的接口,不是可调风格。
2. **归因错了**:以为"原图 7.5MB 导致空输出",于是加了缩放代码。对照实验一跑,
   原图 completion=140 正常,4000 tokens 也不报 400 —— 白写一个包还引了 x/image 依赖。
3. **没读官方的消息组装**(agent.py:149-221)→ 每步开一段全新对话、assistant 回答
   从不入列 → 真机上 launch → tap → launch → tap 无限震荡,模型看不见自己上一步。

共同点:全都能编译、能跑、日志看着正常,只有真机上才暴露,排查代价远高于读源码。

**How to apply:** 对接任何第三方模型/框架,动手前先把两样读到:
- 官方文档(要问对问题 —— 不止"怎么调 API",还要问"怎么接我们自己的能力")
- 官方 GitHub 源码,重点看 **prompt 原文、消息/上下文怎么组装、动作分发表**

`git clone` 下来 grep,别只看 README。官方 prompt 一类的资产存进 `docs/` 留档
(本项目在 `docs/autoglm/`),改动前和那份比对。

相关:[[align-before-building]] [[prefer-mature-solutions]] [[open-autoglm-reference]]
