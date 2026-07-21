---
name: repo-git-setup
description: 根项目已git化;记忆搬进docs/memory(.claude侧junction);大二进制/密钥忽略,换机恢复法
metadata:
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-21T03:45:14.598Z
---

**根项目 `e:\Code\autogov1` 已 `git init`(2026-07-21,用户要求)**,首次提交 `211fb25` on `master`(367 文件/19.6MB)。之前只有 `agent-cgo` 单独有 git+gitee,现在根也版本化了。**暂无远程**,用户没要求 push(要推再问)。

**Claude 项目记忆已搬进项目**:真身在 `e:\Code\autogov1\docs\memory\`(跟 git 走、换机不丢),`%USERPROFILE%\.claude\projects\e--Code-autogov1\memory` 改成**目录联接(junction)指过去**——所以我读写记忆还是老 `.claude` 路径、无感,但文件实际在项目里。换机后跑 `docs/memory/_restore-junction.bat` 一键重建联接(脚本自算路径编码 `e:\Code\autogov1`→`e--Code-autogov1`,幂等)。

**`.gitignore` 策略 = 只入源码/文档/笔记/模型,大二进制全忽略**(用户 2026-07-21 选"推荐"项):排除 `llm.env`(密钥)、`*.env`、`node_modules`、`*.so`/`*.a`(libopencv/libyolo/ncnn/ppocr 等,~350MB)、编译产物(`agent/agent.bin`、`agent-386.bin`、`magisk-module/agent`、`root-agent/rootagent`、`*.exe` 例外 `!/tools/adb/adb.exe`)、`/android-agent/build/`(99MB apk)、打包 zip、`/agent-cgo/`(独立仓库)。**保留**:YOLO 模型 `agent/resources/models/yolo/yolov8n.{bin,param}`、React 产物 `server/web`、内置 adb+dll。被忽略二进制的重建/下载法见 `docs/BUILD-ARTIFACTS.md`。见 [[yolo-ncnn-own-so]]、[[agent-connection-robustness]]、[[architecture-scope]]。
