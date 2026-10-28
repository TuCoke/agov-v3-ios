# agov-jetbrains —— AutoGov 的 GoLand/IntelliJ 插件

**零逻辑壳**:所有动作都调 `agov` CLI(编译引擎),输出打到底部 "AutoGov" 工具窗。对标 AutoGo 的 JetBrains 插件(插件只调 `ag`、内嵌 ag 启动释放)。

## 动作(Tools → AutoGov,或快捷键)
| 动作 | 快捷键 | 调用 |
|---|---|---|
| 运行 | **F7** | `agov run -t <abi> [-s serial] [-g]`(编译+部署+运行+跟日志) |
| 停止 | **F8** | 结束本地 run 进程 + `agov stop` |
| 编译 | — | `agov build -t <abi> [-g]` |
| 部署 | — | `agov deploy -t <abi>` |
| 初始化项目 | — | `agov init <name>` |
| 设备列表 | — | `agov devices` |
| 环境自检 | — | `agov doctor` |
| 检查更新 | — | 强制重抽内嵌 agov / SDK 家目录,再报版本 |

## 自包含(内嵌 agov 启动释放)
插件把各平台 `agov` 打进 `resources/bin/<os>/`(见 bundle.ps1),首次用时由 `AgovBootstrap` 释放到 `~/.autogov/bin/` 并按版本更新;**用户无需手动设 agov 路径**。
可选:若把整套 SDK 家目录(sdk/stub/libs/dex/models)也打进 `resources/home/`(`bundle.ps1 -WithHome`,约 45MB),释放后作 `AGOV_HOME`,进一步零配置。
仍需机器上有 **NDK / adb**(`agov doctor` 会检查;`AGOV_NDK/AGOV_ADB` 可覆盖)。

## agov 解析顺序
设置里的路径 → 插件内嵌释放(`~/.autogov/bin/agov`)→ PATH 里的 `agov`。
`AGOV_HOME`:设置 → 内嵌释放(`~/.autogov/home`)→ 由 agov 自行上溯搜索。

## 设置(Settings → Tools → AutoGov)
agov 路径 / AGOV_HOME / 目标 ABI / 设备序列号 / garble。均可留空走默认。

## 打包 + 构建
```
# 1) 把 agov(+可选 SDK 家目录)嵌入 resources(打包插件前必跑)
powershell -File bundle.ps1              # 只嵌 Windows agov
powershell -File bundle.ps1 -WithHome    # 额外嵌整套 SDK(~45MB)
#    mac/linux 的 agov:在对应系统 `cd agent-sdk/agov && go build -o agov` 后放 resources/bin/{mac_arm64,mac_x64,linux_x64}/

# 2) 构建插件(需 JDK17 + Gradle 8.5;gradle 会自动下载 IntelliJ 平台 SDK)
set JAVA_HOME=C:\Users\Public\jdk17
gradle wrapper            # 首次生成 gradlew(或直接用已装的 gradle)
gradle buildPlugin        # 产物:build/distributions/agov-jetbrains-0.1.0.zip
```
GoLand → Settings → Plugins → ⚙ → Install Plugin from Disk… 选该 zip。

> 注:`resources/bin/**/agov*`、`resources/home/`、`version.txt` 均 gitignored(二进制不入库,构建时嵌入)。
