# buildsh —— 一键打包 / 发布

所有打包与发布入口集中在这里。**双击对应的 `.bat` 就行**，不用记命令、不用记路径。

## 目录

```
buildsh/
│
├── 一键打包.bat                     ← 主菜单（不知道点哪个就点它）
│
│  ── 打包 ───────────────────────────────────────────
├── build-server-windows.bat         ← Windows 版服务端
├── build-server-linux.bat           ← Linux 版服务端（发 VPS 用）
├── build-agent-arm64.bat            ← 手机端内核（arm64，真机）
├── build-agent-x86.bat              ← 手机端内核（x86_64，模拟器）
├── build-console.bat                ← 控制台前端（vite）
├── build-local-kernel.bat           ← 单机版内核
├── build-all.bat                    ← 上面几个全出
├── build-magisk.bat                 ← KernelSU/Magisk 面具包
├── build-portable.bat               ← 免安装便携客户端（exe + payload）
├── build-phone-installer.bat        ← 给客户的「一键安装器」压缩包
├── install-agent.bat                ← 把当前内核推到插着的手机（adb）
│
│  ── 发布 ───────────────────────────────────────────
├── publish-apk.bat                  ← 打包 → 归档 → 上传 → 改清单 → 线上验证
├── publish-portable.bat             ← Windows 便携包(Tauri/Rust,10-20 分钟)
├── publish-server.bat               ← 编译 → 归档 → 上传 → 重启 → 健康检查
├── build-apk-archive-only.bat       ← 只打包并归档，不碰线上
│
├── lib/build.ps1                    ← 统一构建（打包类 bat 都调它）
├── lib/publish.ps1                  ← 统一发布（发布类 bat 都调它）
└── linux/build-server.sh            ← 在 Linux 机器上直接打包服务端
```

> **bat 内容为什么是英文**：Windows 的 cmd 代码页在不同机器/终端下不一样（有的 936、有的 65001），
> 中文 bat 在 UTF-8 代码页下会解析错乱（实测：整行被拆开、命令找不到）。
> 所以 bat 里只写 ASCII，**中文提示由 PowerShell 输出**——它自带正确的编码处理。

## 发版流程（推荐）

### 发 APK

双击 `发布-APK到下载中心.bat`，输入版本号（如 `0.1.2`），确认。它会依次做：

```
1. 打包        arm64-v8a + x86_64（各自出一个独立 APK）
2. 校验签名    与线上包同证书才继续（证书不同用户装不上）
3. 归档        dist-release/v<版本>/  →  APK + SHA256SUMS.txt + downloads.json
4. 上传        /exeApk/ 目录
5. 改清单      downloads.json 定点替换 url/size/ver，保持原格式
6. 线上验证    用真实域名 curl：清单 200、每个 APK 206
```

任一步失败就停下并报出具体原因，**不会带着坏清单上线**（线上旧清单会先备份）。

### 发 Windows 便携客户端（控制台）

双击 `publish-portable.bat`：

```
1. npm 构建前端 → 烧入服务器地址（默认 frpc.api-y.cn）
2. Rust 编译 Tauri 客户端（首次 10-20 分钟，之后增量很快）
3. 重编各架构 agent 内核 + 重建被控端 APK 壳
4. 组装 payload → 压成 zip（约 215 MB）
5. 归档到 dist-release/v<版本>/
6. 上传成固定文件名 AutoAgent.zip（下载中心与二维码都用这个地址）
7. 更新 downloads.json 的体积 → 线上验证 206
```

> 上传时**故意不保留带版本号的原文件名**：二维码和外部文章里贴的是 `AutoAgent.zip`，
> 文件名一变，那些链接就 404 了。

### 发服务端

双击 `发布-服务端到VPS.bat`：

```
编译 Linux 版 → 归档 → 上传到 /opt/autogo-server → systemctl restart → healthz 检查
```

重启前会把旧二进制备份到 `/opt/autogo-server/backup-<时间>/`；起不来会打印回滚命令。

### 只想看看打成什么样

双击 `归档-只打APK不发布.bat`：只打包 + 归档，不碰线上。

## 产物都在哪

| 类型 | 位置 |
|---|---|
| APK / 服务端发布归档 | `dist-release/v<版本>/`（含 `SHA256SUMS.txt`） |
| 服务端二进制 | `dist-server/windows/`、`dist-server/linux/` |
| 安卓内核 / 控制台 / 本地内核 | `v2/dist/` |
| 便携客户端 | `client-portable/dist/`（脚本自带） |
| 手机安装器 | `AutoAgent安装包/`（脚本自带） |
| Magisk 模块 | `agentRom/out/`（脚本自带） |

`dist-release/`、`dist-server/` 都不入库（已在 `.gitignore`）。

## 环境依赖

脚本会自动找，找不到才报错。也可以先设环境变量覆盖：

| 依赖 | 环境变量 | 默认探测位置 |
|---|---|---|
| Go | `GO_HOME` | `C:\Program Files\Go` |
| Android NDK | `ANDROID_NDK_HOME` | `C:\Users\Public\android-ndk-r27c` |
| OpenCV Android | `OPENCV_ANDROID_HOME` | `C:\Users\Public\OpenCV-android-sdk` |
| Android SDK | `ANDROID_SDK_ROOT` | `C:\Users\Public\android-sdk` |
| JDK 17 | `JAVA_HOME` | `C:\Users\Public\jdk17` |

**只打服务端 / 控制台不需要 NDK/OpenCV/SDK**，只有安卓相关目标才检查。

### 发布签名（打 APK 必须）

发布钥匙不在仓库里：

```
C:\Users\Public\gomaton-release.jks     别名 gomaton
配置: v2/apps/android-local/keystore.properties  （从 locaAgent/ 复制，同样不入库）
```

**丢了这把钥匙 = 以后打的包和用户手机上的签名对不上，只能让所有人卸载重装。** 请备份。

## 说明

- bat 只是壳：构建逻辑在 `v2/deploy/build/build.ps1` 等原有脚本里，发布逻辑在 `lib/publish.ps1` 里。
  **逻辑只有一份**，改规则改原脚本，不要在 bat 里写。
- 原来的脚本仍留在各自目录（`deploy-server/`、`client-portable/`、`agentRom/` …），被这里的入口调用。
  以后要收拢再一步步搬，不要一次挪动（会断相对路径）。

## adb 直连（手机用 USB，不走公网）

双击 `adb-direct.bat`：

```
1. 一次性：给所有连着的设备建隧道并验证
2. 守护模式：掉了就补（每 20 秒检查一次）
```

它做的是 `adb reverse tcp:19093 tcp:19093` —— 把手机上的 `127.0.0.1:19093` 转发到本机，
agent 连本地服务端时控制台里 `conn` 就显示 `adb`。

**为什么需要守护**：`adb reverse` 是一次性的，adb server 重启、USB 拔插、换口都会把它清掉，
而界面上只表现为"设备消失了"。`adb-direct.bat` 的守护模式就是补这个。

排查顺序（设备不显示时）：

```
1. adb devices                 → 手机在不在
2. adb -s <设备> reverse --list → 隧道在不在（空就是丢了，跑 adb-direct.bat）
3. adb -s <设备> shell "ps -A | grep agent" → agent 在不在跑
4. adb -s <设备> shell "tail -20 /data/local/tmp/agent.log" → 卡在哪一步
```