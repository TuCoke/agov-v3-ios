# agov-jetbrains —— AutoGov 的 GoLand/IntelliJ 插件

**零逻辑壳**:所有动作都调 `agov` CLI(编译引擎),输出打到底部 "AutoGov" 工具窗。对标 AutoGo 的 JetBrains 插件(插件只调 `ag`)。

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

## 设置(Settings → Tools → AutoGov)
- **agov 路径**:留空则用 PATH 里的 `agov`;否则填绝对路径。
- **目标 ABI**:arm64-v8a / x86_64 / x86。
- **设备序列号**:留空=唯一设备。
- **garble**:编译时混淆(agov 支持后生效)。

## 前提
- 装好 `agov` CLI(本仓库 `agent-sdk/agov`,`go build -o agov` 后放到 PATH,或在设置里指路径)。
  `agov` 需要 Go + NDK + adb(见 `agov doctor`;可用 `AGOV_HOME/AGOV_GO/AGOV_NDK/AGOV_ADB` 覆盖路径)。

## 构建插件
```
cd agent-sdk/agov-jetbrains
gradle wrapper           # 首次:生成 gradlew(或直接用已装的 gradle 8.5+)
gradle buildPlugin       # 产物:build/distributions/agov-jetbrains-0.1.0.zip
```
GoLand → Settings → Plugins → ⚙ → Install Plugin from Disk… 选该 zip。

## 分发时(TODO)
把编好的 `agov` 可执行随插件内嵌到 `src/main/resources/bin/<平台>/`,插件启动时释放到用户目录并写入设置的 agov 路径(照 AutoGo 内嵌 ag);当前版本要求用户自备 agov(设置里指路径或加 PATH)。
