# AutoAgent 壳(Android APK)

给 `agent.bin`(我们的 Go 引擎)套的 Android 壳:**手机上配置 + 启停 + 开机自启 + 保活 + 悬浮窗**,让设备免 PC、扛重启地跑起来。参考 AutoGo 的设计,但**引擎仍是独立的 agent.bin(root 进程)**,壳只当"管家"。

## 现在实现到哪(阶段)

**P0~P2(本次)——都在 root 机上跑通这套:**
- ✅ 配置页(服务端地址 / token / 设备名 / 保活 / 自启)
- ✅ 用 `su` **部署** agent.bin+libs+模型到 `/data/local/tmp` 并 **拉起**(传 `-server/-token/-keepalive`)
- ✅ 前台服务常驻 + **看护**(agent 死了自动重拉)
- ✅ **开机自启**(BootReceiver)
- ✅ **悬浮球 + 日志窗**(点球看 agent.log)
- ✅ root 下 **自授权**(appops 悬浮窗/后台白名单)

**还没做(后续阶段):**
- P1 免 root 自激活(无线调试拿 shell,用现成 Shizuku/privshell 库)
- P3 框架能力:壳↔bin 本地 socket + 无障碍点控件 / 中文输入(IME)/ 剪贴板

> 现阶段**依赖 root**(用 `su` 拉起 agent)。免 root 是 P1 单独攻。

## 目录结构

```
AutoAgent/
  app/src/main/
    AndroidManifest.xml
    java/com/autoagent/
      MainActivity.java      配置/启停/状态 UI
      Config.java            SharedPreferences 配置
      Shell.java             su 执行 + 自授权
      AgentDeployer.java     assets -> /data/local/tmp
      AgentLauncher.java     su 起停 agent / 状态 / tail 日志
      AgentService.java      前台服务:部署+拉起+看护
      BootReceiver.java      开机自启
      overlay/OverlayService.java  悬浮球+日志窗
    assets/                  agent.bin+libs+models(gitignore,用 sync-assets.bat 生成)
  sync-assets.bat            从 ..\agent 同步 assets
```

## 怎么编译出 APK

> **本机(win)已搭好构建环境,可直接命令行编,已验证 BUILD SUCCESSFUL。** JDK17 在 `C:\Users\Public\jdk17`,Android SDK 在 `C:\Users\Public\android-sdk`,`local.properties` 已写好 `sdk.dir`。

**命令行 gradle(本机直接可用)** —— PowerShell:
```powershell
$env:JAVA_HOME='C:\Users\Public\jdk17'
$env:ANDROID_HOME='C:\Users\Public\android-sdk'
.\sync-assets.bat            # 把 agent 二进制拷进 assets(gitignore,首次/重编 agent 后要跑)
.\gradlew.bat assembleDebug  # gradle 8.11.1 首次自下发行包,之后 ~10s
```
产物:`app/build/outputs/apk/debug/app-debug.apk`(~109MB,含 assets)。

**换一台没环境的机器**:装 JDK17(Adoptium Temurin)+ Android SDK(cmdline-tools → `sdkmanager "platform-tools" "platforms;android-34" "build-tools;34.0.0"` 并接受许可),在 `local.properties` 写 `sdk.dir=...`;或直接用 **Android Studio**(自带 JDK17+SDK)`File > Open` 打开本目录,先跑 `sync-assets.bat` 再 `Build > Build APK(s)`。

## 装 APK 到设备(命令行,雷电为例)
```powershell
$adb='E:\leidian\LDPlayer9\adb.exe'
& $adb install -r -g app\build\outputs\apk\debug\app-debug.apk
& $adb shell am start -n com.autoagent/.MainActivity   # 打开配置界面
```
然后在界面填服务端地址点启动;或 root 机可直接写好配置文件免手点:
`/data/data/com.autoagent/shared_prefs/autoagent.xml`(记得 `chown` 到 app uid),再 `am startservice -n com.autoagent/.AgentService`。

## 装 + 用

1. 目标手机(**当前需 root**)装上 `app-debug.apk`;
2. 打开 AutoAgent,填 **服务端地址**(`ws://VPS或PC的IP:9091/agent`)+ token(无鉴权可空);
3. 勾"保活/自启",点 **启动**;首次 root 会弹授权,允许(设为记住);
4. 服务端控制台就能看到这台设备;点悬浮球看日志。

## 说明

- **引擎不在壳里跑**:壳用 `su` 把 `agent.bin` 拉成**独立 root 进程**(保住 root,能 /dev/input/截屏);壳只管配置/启停/自启/悬浮窗。
- **assets 是从主工程 `..\agent` 同步来的**(gitignore,不入库)。改了 agent 重编后,跑 `sync-assets.bat` 再打 APK。
- **abi**:打包了 arm64-v8a + x86;x86_64 设备自动回退用 x86(32 位)agent。
