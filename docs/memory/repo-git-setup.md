---
name: repo-git-setup
description: 根项目已git化;记忆搬进docs/memory(.claude侧junction);大二进制/密钥忽略,换机恢复法
metadata:
  node_type: memory
  type: project
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-21T16:22:48.229Z
---

**根项目 `e:\Code\autogov1` 已 `git init`(2026-07-21,用户要求)**,首次提交 `211fb25` on `master`(367 文件/19.6MB)。之前只有 `agent-cgo` 单独有 git+gitee,现在根也版本化了。

**远程(2026-07-22)**:根仓库**复用了 gitee 的 `agent-cgo` 仓库**(用户决定)——`origin = https://gitee.com/Lovely_Rabbit/agent-cgo.git`,本地 `master` 推到**独立新分支 `autogov1`**(`git push -u origin master:autogov1`,已设跟踪,以后直接 `git push`)。注意:根仓库和子目录 `agent-cgo/`(那个独立老仓库,root 里被 gitignore)历史无关,只是**共用同一个 gitee 仓库的不同分支**;根项目全在 `autogov1` 分支。凭据走 gitee 缓存(agent-cgo 之前推过),没提示输密码。查看:https://gitee.com/Lovely_Rabbit/agent-cgo/tree/autogov1

**Claude 项目记忆已搬进项目**:真身在 `e:\Code\autogov1\docs\memory\`(跟 git 走、换机不丢),`%USERPROFILE%\.claude\projects\e--Code-autogov1\memory` 改成**目录联接(junction)指过去**——所以我读写记忆还是老 `.claude` 路径、无感,但文件实际在项目里。换机后跑 `docs/memory/_restore-junction.bat` 一键重建联接(脚本自算路径编码 `e:\Code\autogov1`→`e--Code-autogov1`,幂等)。

**`.gitignore` 策略 = 只入源码/文档/笔记/模型,大二进制全忽略**(用户 2026-07-21 选"推荐"项):排除 `llm.env`(密钥)、`*.env`、`node_modules`、`*.so`/`*.a`(libopencv/libyolo/ncnn/ppocr 等,~350MB)、编译产物(`agent/agent.bin`、`agent-386.bin`、`magisk-module/agent`、`root-agent/rootagent`、`*.exe` 例外 `!/tools/adb/adb.exe`)、`/android-agent/build/`(99MB apk)、打包 zip、`/agent-cgo/`(独立仓库)。**保留**:YOLO 模型 `agent/resources/models/yolo/yolov8n.{bin,param}`、React 产物 `server/web`、内置 adb+dll。被忽略二进制的重建/下载法见 `docs/BUILD-ARTIFACTS.md`。见 [[yolo-ncnn-own-so]]、[[agent-connection-robustness]]、[[architecture-scope]]。
