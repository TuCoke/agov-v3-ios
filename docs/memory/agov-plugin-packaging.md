---
name: agov-plugin-packaging
description: agov JetBrains 插件的打包流程、内嵌 SDK 同步、环境自动供给
metadata: 
  node_type: memory
  type: project
  originSessionId: 45300582-603a-4e25-b141-59d08740fe1c
  modified: 2026-09-01T10:00:18.300Z
---

**架构**:GoLand 插件(`agent-sdk/agov-jetbrains`)是零逻辑壳,Actions 只 `AgovRunner.run(project, verb)` 转调 `agov.exe`。真身在 `agent-sdk/agov`(CLI 内核)。插件用 `~/.autogov/bin/agov.exe` + `~/.autogov/home/{sdk,stub,libs,models}`,由 `AgovBootstrap` 按 version 戳解压;`~/.autogov/home` 是插件运行时展开的,**不是**仓库的 agent-sdk/sdk。

**改了 SDK/agov 后要同步三处**(否则插件用的是旧副本):①仓库 agent-sdk/sdk(真身,stubgen 从它剥 stub)②`~/.autogov`(当前 GoLand 立即生效:`robocopy agent-sdk\sdk ~\.autogov\home\sdk /MIR`、stub 同理、`copy agov.exe ~\.autogov\bin`)③插件资源 `agov-jetbrains/src/main/resources/home`(未来重装生效:跑 `bundle.ps1 -WithHome`)。`ensureHome` 按 FILES.txt 逐个解压——新增文件必须进 FILES.txt(bundle.ps1 会重算)。`ensureHome/ensureAgov` 是 overlay(不删旧文件);force 重抽(插件"检查更新")会用**已装插件里的 bundle** 覆盖 ~/.autogov,所以就地改了 ~/.autogov 后别点"检查更新",除非已重装新插件。

**打包命令**:`bundle.ps1 -WithHome`(重编 agov.exe→resources/bin/win_x64 + 拷 sdk/stub/libs/models→resources/home + 写 FILES.txt + bump version.txt 时间戳,~208MB)→ 然后 gradle `buildPlugin`。**没有 gradlew 脚本、没全局 gradle**;用缓存的 `~/.gradle/wrapper/dists/gradle-8.11.1-bin/.../bin/gradle.bat` + `JAVA_HOME=C:\Users\Public\jdk17`(wrapper 要的 8.5 没下全,8.11.1 兼容 intellij 插件 1.17.4,34 秒过)。产物 `build/distributions/agov-jetbrains-<ver>.zip`。GoLand:设置→插件→⚙→Install Plugin from Disk。

**"改了代码 run 却跑旧的,点同步才好"的偶发 bug = ETXTBSY 竞态(2026-09-01 修)**:deploy() 里 `pkill -f dev/name` 是异步的,旧脚本还在跑时没释放可执行文件,紧接着 `adb push` 覆盖就撞 ETXTBSY(Text file busy),push 静默失败→设备留旧二进制→run 跑旧代码。上次脚本已跑完时没事,故"有时候"。修法=推临时名再原子 mv:`push bin dev/name.new` + `chmod 755 && mv -f dev/name.new dev/name`(mv 覆盖正在运行的可执行文件安全,旧 inode 归运行中进程)。另注:cmdDeploy 只在二进制不存在时才编译(F10=同步已构建产物,不重编;改代码要 F7 run 才会重编)。

**菜单对标 AutoGo(0.2.1)**:顶层 12 项同序——快速调试F6/运行F7/停止F8/同步资源F10/节点助手/编译项目›/连接设备›/初始项目›/推送文件/官方文档/其他设置/检查更新。快速调试/节点助手/推送文件是占位(comingSoon 提示"开发中");编译项目›子菜单按 ABI(arm64-v8a/x86_64/x86,BuildAbiAction 显式 -t)、连接设备›归拢(列设备/选adb/准备环境/环境自检)、初始项目›(Android)。AutoGo 热更新架构=插件壳(市场,低频,要重启)+ SDK/AG二进制(服务器热更,高频,不用重启);我们的"检查更新"目前只重抽内嵌 bundle,要做真热更需加服务器 manifest+download(toolchain 的 download/unzip 现成)。

**环境自动供给(2026-09-01 加)**:`agov setup` = 检查+一键补齐 Android 工具链,进度打控制台;插件动作「准备环境」(SetupAction, AllIcons.Actions.Download)调它。**Go 只检查不下载**(GoLand 自带,用户明确要求别管 Go)。**NDK/adb 自动下载**:ndk 走 dl.google 700MB(ensureNDK 原有),**adb 新增 ensureADB** 下 platform-tools(~15MB,全平台 zip)到 `~/.autogov/platform-tools/platform-tools/adb.exe`,并把该路径加进 `adbCandidates`(否则下完 deploy/run 找不到);run/deploy 前也 `ensureADB` 自动补(doctor 只报不下)。当前版本 0.2.0。关联 [[sdk-docs-site]] [[sdk-capability-test-harness]] [[closed-sdk-stub-model]]。

**2026-09-02 "改代码run跑旧的"复发的真根因 = pkill 匹配不到**:deploy 里 `pkill -f dev/name`(绝对路径)永远匹配不到——脚本以 `./name` 相对路径跑、cmdline 里没那绝对路径,等于没杀;旧进程赖着占可执行文件,mv 覆盖 busy 目标失败→设备留旧版本。修法两处:①`pkill -f <name>`(项目名,命中 ./name);②替换用 `rm -f dev/name && mv dev/name.new dev/name`(rm 对运行中文件也能删,mv 目标不存在=不撞 busy)。真机复现验证:旧进程在跑时 deploy 也成功更新(md5 一致)。诊断技巧:比对改代码前后设备 `md5sum dev/name`;`agov deploy` 不重编(只在二进制缺失时才编),诊断要用 `agov build` 或 F7,别用 deploy。当前插件 0.3.1。
