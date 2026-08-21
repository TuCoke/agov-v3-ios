---
name: agent-hot-update
description: agent.bin 热更新:2026-08-18 已实现+真机端到端验证(扁平单bin/原子替换/自动回滚/anti-rollback);只换bin不动so/bat;附版本日志接口
metadata: 
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-18T05:20:22.730Z
---

**已实现 + 真机端到端验证(2026-08-18)**。动机:公网设备没 USB 可插,改一行不可能每台接线。相关 [[apkless-mode]] [[apk-size-hotupdate]]。

**定案:只换 `agent.bin` 一个文件,.so/模型/看护脚本一律不动**(.so 稳定、永不随热更走)。放弃了原双槽设计(那是为"一次换一整组文件"设计的,单文件 rename 本身就原子,双槽多余)。

**实现(agent/selfupdate,扁平单 bin)**:
- `BinPath()`=os.Executable()(跟着"我自己这个文件"走);辅助文件 `.new/.bak/.ver/.pending` 都在 bin 旁边。
- `Apply`:下**裸 bin** → 校验 sha256 → **拒绝降级**(目标版本≤当前则跳过,anti-rollback)→ copy 旧 bin 到 `.bak` → **原子 rename 覆盖**(Linux 允许 rename 覆盖正在运行的文件,旧进程续用旧 inode)→ 写 `.ver`。
- `Restart`=`syscall.Exec` 当前 bin(不是 exit 等看护),`LD_LIBRARY_PATH`=bin 同目录(.so 在那儿)。
- 回滚:`RollbackIfPending`(启动早期,连续 maxTries=2 次没 Confirm 就 rename `.bak` 回来)+ `Confirm`(连上服务端即落定,清 pending)。删了旧的 reconcile(槽对齐,扁平用不上)。
- 服务端:`kernel` 包后缀 tar.gz→`.bin`(裸 bin);`handleKernelPush` 现成(发 self_update:url+sha256+版本);`/api/kernels/file` 下载端点现成。

**为什么免改 bat 还活过重启**:替换的就是"被看护/开机拉起的那个路径"(apkless 主力形态:看护 sh 重拉 /data/local/tmp/agent.bin;那个路径现在装着新 bin)→ 重启/被杀自动是新版。

**真机验证(63dfa249)**:下发→下裸bin→校验→.bak→原子替换→syscall.Exec重启→重连→Confirm(pending清);再推同版本被拒(anti-rollback)。全绿。坑:①本地 server 连生产库,agent 必须带设备 token 否则落错租户被"已登记在另一个账号下"踢;②设备 .so 早在,只推 bin 即可;③**agent.bin 要真编进 flat-bin 代码**(一开始设备跑的是改造前的旧 bin,拿裸 bin 去 untar 报"不是有效 gzip")。

**顺带**:agent strip(10.5→7.4MB,aa/run/build-portable/Cargo 统一开);对话「停止」不再甩 context canceled 改「已停止」;素材图严格模式 401 补 token([[xhs-image-publish-verified]] 同类);**版本更新日志**=git 跟踪 `server/CHANGELOG.md` + `go:embed` + `GET /api/changelog`(页面不加按钮,提交代码时在该文件追加一段)。

**仍待**:①**APK 路径**的 activator `cp -f agent.bin` 仍会无条件覆盖(会抹掉热更)——apkless 主力形态没这问题,APK 形态要热更得给激活脚本加版本比较;②生产 strict 下内核下载会 401(`handleKernelPush` 的下载 URL 要补 token,和素材图同类,本地非严格没暴露);③灰度/多源/CDN 清单(见探讨,未做);④"喂包"仍手动(copy bin 到 data/kernels/kernel-<时间戳>-arm64.bin + POST /api/kernels/push),没做发布脚本。
